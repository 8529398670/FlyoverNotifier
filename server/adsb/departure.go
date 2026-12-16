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
	// and departureMissed how long until one that failed is tried again.
	departureKept   = 2 * time.Hour
	departureMissed = 10 * time.Minute
)

// Departure is where an aircraft was first seen on the flight it is making.
// That is a takeoff only when it was low then, near an airport: the
// receivers may have first heard it in the middle of the flight.
type Departure struct {
	geo.Point
	At         time.Time
	AltitudeFt float64
}

type departureID struct {
	hex    string
	flight string
}

type departureAnswer struct {
	departure Departure
	found     bool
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
// off, or has too little left of its day.
func ( feed *Feed ) Departure( aircraft *Aircraft ) ( departure Departure , found bool ) {
	id := departureID{ aircraft.Hex , aircraft.Flight }
	// A ~ marks an address that is not the aircraft's own.
	if strings.HasPrefix( id.hex , "~" ) { return }
	feed.tracks.lock.Lock()
	defer feed.tracks.lock.Unlock()
	now := time.Now()
	if answer , known := feed.tracks.known[ id ]; known && now.Before( answer.until ) {
		departure , found = answer.departure , answer.found
		return
	}
	if now.Before( feed.tracks.nextAt ) { return }
	departure , found , asked := feed.askTrack( id.hex , now )
	if asked == false { return }
	for each , answer := range feed.tracks.known {
		if now.After( answer.until ) { delete( feed.tracks.known , each ) }
	}
	kept := departureMissed
	if found { kept = departureKept }
	feed.tracks.known[ id ] = departureAnswer{ departure , found , now.Add( kept ) }
	return
}

// askTrack makes the request. asked is false when none was sent.
func ( feed *Feed ) askTrack( hex string , now time.Time ) ( departure Departure , found bool , asked bool ) {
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
		departure , found = parseTrack( response.Body )
	case http.StatusNotFound:
	default:
		if response.StatusCode == http.StatusUnauthorized { feed.tracks.token = "" }
		wait := min( max( retryAfter( response.Header ) , departureMissed ) , waitMax )
		feed.tracks.nextAt = now.Add( wait )
		log.Printf( "[adsb] %s: a track was answered %d" , source.Name , response.StatusCode )
	}
	return
}

// parseTrack reads the first place in a track: a list of time, latitude,
// longitude, height in meters, heading, and whether it was on the ground.
// Taxiing counts for nothing: the last place on the ground before it flew is
// where it left from.
func parseTrack( body io.Reader ) ( departure Departure , found bool ) {
	answer := struct {
		Path [][]any `json:"path"`
	}{}
	if json.NewDecoder( io.LimitReader( body , maxAnswerBytes ) ).Decode( &answer ) != nil { return }
	for _ , place := range answer.Path {
		if len( place ) < 6 { continue }
		at , at_ok := place[ 0 ].( float64 )
		lat , lat_ok := place[ 1 ].( float64 )
		lon , lon_ok := place[ 2 ].( float64 )
		if at_ok == false || lat_ok == false || lon_ok == false { continue }
		point := geo.Point{ Lat: lat , Lon: lon }
		if point.Valid() == false { continue }
		height , height_ok := place[ 3 ].( float64 )
		ground , _ := place[ 5 ].( bool )
		if ground == false && found { break }
		if ground == false && height_ok == false { continue }
		departure , found = Departure{ Point: point , At: time.Unix( int64( at ) , 0 ) , AltitudeFt: height * feetPerMeter } , true
		if ground == false { break }
	}
	return
}
