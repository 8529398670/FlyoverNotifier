package adsb

import (
	context "context"
	json "encoding/json"
	io "io"
	log "log"
	http "net/http"
	url "net/url"
	strings "strings"
	sync "sync"
	time "time"

	geo "flyovernotifier/server/geo"
	models "flyovernotifier/server/models"
)

const (
	// trackCost is what OpenSky charges for one aircraft's track, in credits.
	trackCost = 4
	// trackShare is the part of OpenSky's day that tracks stop at, so there
	// are always credits left for positions: 1 in this many.
	trackShare = 2
	// trackTimeout is short because someone is waiting for the answer.
	trackTimeout = 6 * time.Second
	// departureKept is how long a track is believed for the same callsign,
	// departureMissed how long until one that failed is tried again, and
	// departureYoung the same for one of a flight that has only begun.
	departureKept   = 2 * time.Hour
	departureMissed = 10 * time.Minute
	departureYoung  = 2 * time.Minute
	// trackStale is how old a track has to be to be asked for again, when the
	// feed did not hear the aircraft from then on.
	trackStale = 10 * time.Minute
)

// Departure is where an aircraft was first seen on the flight it is making.
// That is a takeoff only when it was low then, near an airport: the
// receivers may have first heard it in the middle of the flight.
type Departure struct {
	geo.Point
	At         time.Time
	AltitudeFt float64
	// Climbed is whether it was on the ground there, or went up from there as
	// one does that is taking off.
	Climbed bool
}

type departureID struct {
	hex    string
	flight string
}

type departureAnswer struct {
	departure Departure
	path      []Fix
	found     bool
	asked     time.Time
	until     time.Time
}

// tracks is what the lookups of one Feed remember. The lock is held while one
// is out, so two people opening the same aircraft spend one request.
type tracks struct {
	lock       sync.Mutex
	known      map[ departureID ]departureAnswer
	nextAt     time.Time
	token      string
	tokenFor   string
	tokenUntil time.Time
}

// Departure asks OpenSky where the aircraft's present flight was first seen,
// with the server's key. found is false when it does not know, is switched
// off, or has too little left of its day. path is where it has been since,
// oldest first, up to when that was asked. since is how far back the feed has
// heard the aircraft itself: a track that ended long before then is asked for
// again. The path is shared: copy it before changing it.
func ( feed *Feed ) Departure( aircraft *Aircraft , since time.Time ) ( departure Departure , path []Fix , found bool ) {
	id := departureID{ aircraft.Hex , aircraft.Flight }
	// A ~ marks an address that is not the aircraft's own.
	if strings.HasPrefix( id.hex , "~" ) { return }
	feed.tracks.lock.Lock()
	defer feed.tracks.lock.Unlock()
	now := time.Now()
	old , known := feed.tracks.known[ id ]
	if known && now.Before( old.until ) {
		departure , path , found = old.departure , old.path , old.found
		if found == false || since.Before( old.asked ) || now.Sub( old.asked ) < trackStale { return }
	}
	if now.Before( feed.tracks.nextAt ) { return }
	fresh , asked := feed.askTrack( id.hex , now )
	if asked == false { return }
	// An older track is better than none.
	if fresh.found == false && found { fresh = old }
	departure , path , found = fresh.departure , fresh.path , fresh.found
	for each , answer := range feed.tracks.known {
		if now.After( answer.until ) { delete( feed.tracks.known , each ) }
	}
	kept := departureMissed
	if found { kept = departureKept }
	// Too soon to tell whether it is climbing.
	if found && departure.Climbed == false && now.Sub( departure.At ) < ClimbWithin { kept = departureYoung }
	feed.tracks.known[ id ] = departureAnswer{ departure , path , found , now , now.Add( kept ) }
	return
}

// askTrack makes the request. asked is false when none was sent.
func ( feed *Feed ) askTrack( hex string , now time.Time ) ( answer departureAnswer , asked bool ) {
	settings := feed.settings.Get().Flyover
	source := FindSource( SourceOpenSky )
	if settings.Enabled == false { return }
	record , err := models.GetSource( feed.control , 0 , source.Name )
	if err != nil || record.Off { return }
	key , err := feed.serverKey( record )
	if err != nil { return }
	allowed , err := key.Spend( source.Name , trackCost , source.DailyLimit( key.Secret != "" ) / trackShare , now )
	if err != nil || allowed == false { return }
	asked = true
	ctx , cancel := context.WithTimeout( feed.context , trackTimeout )
	defer cancel()
	request , err := http.NewRequestWithContext( ctx , http.MethodGet , strings.TrimRight( settings.OpenSkyURL , "/" ) + "/tracks/all?time=0&icao24=" + url.QueryEscape( hex ) , nil )
	if err != nil { return }
	request.Header.Set( "Accept" , "application/json" )
	request.Header.Set( "User-Agent" , "flyover-notifier" )
	if key.Secret != "" {
		if feed.tracks.token == "" || feed.tracks.tokenFor != key.Secret || now.After( feed.tracks.tokenUntil ) {
			token , lasts , token_err := fetchToken( ctx , feed.client , source.token( settings ) , key.Secret )
			if token_err != nil {
				feed.tracks.nextAt = now.Add( departureMissed )
				log.Printf( "[adsb] %s: no track: %s" , source.Name , plain( token_err ) )
				return
			}
			feed.tracks.token , feed.tracks.tokenFor , feed.tracks.tokenUntil = token , key.Secret , now.Add( lasts )
		}
		source.apply( request.Header , request.URL , feed.tracks.token )
	}
	response , err := feed.client.Do( request )
	if err != nil {
		feed.tracks.nextAt = now.Add( time.Minute )
		return
	}
	defer response.Body.Close()
	switch response.StatusCode {
	case http.StatusOK:
		answer.departure , answer.path , answer.found = parseTrack( response.Body )
	case http.StatusNotFound:
	default:
		if response.StatusCode == http.StatusUnauthorized { feed.tracks.token = "" }
		wait := min( max( retryAfter( response.Header ) , departureMissed ) , waitMax )
		feed.tracks.nextAt = now.Add( wait )
		log.Printf( "[adsb] %s: a track was answered %d" , source.Name , response.StatusCode )
	}
	return
}

// parseTrack reads a track and the first place in it: a list of time, latitude,
// longitude, height in meters, heading, and whether it was on the ground.
// Taxiing counts for nothing: the last place on the ground before it flew is
// where it left from, and the path begins there.
func parseTrack( body io.Reader ) ( departure Departure , path []Fix , found bool ) {
	answer := struct {
		Path [][]any `json:"path"`
	}{}
	if json.NewDecoder( io.LimitReader( body , maxAnswerBytes ) ).Decode( &answer ) != nil { return }
	flying := false
	heights := []Heard{}
	for _ , place := range answer.Path {
		if len( place ) < 6 { continue }
		at , at_ok := place[ 0 ].( float64 )
		lat , lat_ok := place[ 1 ].( float64 )
		lon , lon_ok := place[ 2 ].( float64 )
		if at_ok == false || lat_ok == false || lon_ok == false { continue }
		point := geo.Point{ Lat: lat , Lon: lon }
		if point.Valid() == false { continue }
		fix := Fix{ point , time.Unix( int64( at ) , 0 ) }
		height , height_ok := place[ 3 ].( float64 )
		ground , _ := place[ 5 ].( bool )
		if ground == false { heights = append( heights , Heard{ fix , height * feetPerMeter , height_ok } ) }
		if flying {
			path = append( path , fix )
			continue
		}
		flying = ground == false && ( found || height_ok )
		if flying && found {
			path = append( path , fix )
			continue
		}
		if ground == false && flying == false { continue }
		departure , path , found = Departure{ Point: point , At: fix.At , AltitudeFt: height * feetPerMeter , Climbed: ground } , []Fix{ fix } , true
	}
	if ClimbedAway( heights ) { departure.Climbed = true }
	return
}
