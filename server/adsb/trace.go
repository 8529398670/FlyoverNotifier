package adsb

import (
	context "context"
	json "encoding/json"
	io "io"
	log "log"
	math "math"
	http "net/http"
	strings "strings"
	time "time"

	geo "flyovernotifier/server/geo"
	models "flyovernotifier/server/models"
)

const (
	// traceCost is what adsb.lol counts one trace as. Like OpenSky's tracks,
	// they stop at trackShare of the day.
	traceCost = 1
	// traceGap is how long ago a trace may have ended and still be of the
	// flight the aircraft is making.
	traceGap = 30 * time.Minute
	// traceLag is about how far behind they are.
	traceLag = 15 * time.Minute
	// newLeg is the flag of a place where readsb says another flight begins.
	// Without a gap of legGap that is only a guess from the heights, and wrong
	// for one that flies low.
	newLeg = 2
	legGap = 5 * time.Minute
	// One not heard for landedGap that got no further than it would have at
	// landedKt had landed meanwhile, whatever the flags say.
	landedGap = 15 * time.Minute
	landedKt  = 25
	// maxTraceBytes bounds one trace. A full day in the air is about 3 MB.
	maxTraceBytes = 32 * 1024 * 1024
)

// UnknownHeight is the height of a Departure that was first seen without one.
// It is higher than anything, so it never passes for low.
var UnknownHeight = math.Inf( 1 )

// Traced asks adsb.lol for the aircraft's last day, and answers what Departure
// does from the flight it is making. adsb.lol also places military aircraft
// that do not report where they are, and hears many that OpenSky does not. It
// is asked again when the feed only began to hear the aircraft since: by then
// it may be on another flight.
func ( feed *Feed ) Traced( aircraft *Aircraft , since time.Time ) ( departure Departure , path []Fix , found bool ) {
	if ownAddress.MatchString( aircraft.Hex ) == false { return }
	id := departureID{ aircraft.Hex , aircraft.Flight }
	feed.traces.lock.Lock()
	defer feed.traces.lock.Unlock()
	now := time.Now()
	if old , known := feed.traces.known[ id ]; known && now.Before( old.until ) {
		departure , path , found = old.departure , old.path , old.found
		if found == false || since.After( old.asked ) == false || now.Sub( old.asked ) < trackStale { return }
	}
	if now.Before( feed.traces.nextAt ) { return }
	answer , asked := feed.askTrace( aircraft , now )
	if asked == false { return }
	departure , path , found = answer.departure , answer.path , answer.found
	for each , old := range feed.traces.known {
		if now.After( old.until ) { delete( feed.traces.known , each ) }
	}
	answer.asked , answer.until = now , now.Add( departureMissed )
	if found { answer.until = now.Add( departureKept ) }
	if found && departure.Climbed == false && now.Sub( departure.At ) < ClimbWithin + traceLag { answer.until = now.Add( departureYoung ) }
	feed.traces.known[ id ] = answer
	return
}

// askTrace makes the request. asked is false when none was sent.
func ( feed *Feed ) askTrace( aircraft *Aircraft , now time.Time ) ( answer departureAnswer , asked bool ) {
	settings := feed.settings.Get().Flyover
	source := FindSource( SourceADSBLol )
	if settings.Enabled == false || settings.ADSBLolTraceURL == "" { return }
	record , err := models.GetSource( feed.control , 0 , source.Name )
	if err != nil || record.Off { return }
	key , err := feed.serverKey( record )
	if err != nil { return }
	allowed , err := key.Spend( source.Name , traceCost , source.DailyLimit( key.Secret != "" ) / trackShare , now )
	if err != nil || allowed == false { return }
	asked = true
	ctx , cancel := context.WithTimeout( feed.context , trackTimeout )
	defer cancel()
	request , err := http.NewRequestWithContext( ctx , http.MethodGet , strings.TrimRight( settings.ADSBLolTraceURL , "/" ) + "/" + aircraft.Hex , nil )
	if err != nil { return }
	request.Header.Set( "Accept" , "application/json" )
	request.Header.Set( "User-Agent" , "flyover-notifier" )
	if key.Secret != "" { source.apply( request.Header , request.URL , key.Secret ) }
	response , err := feed.client.Do( request )
	if err != nil {
		feed.traces.nextAt = now.Add( time.Minute )
		return
	}
	defer response.Body.Close()
	switch response.StatusCode {
	case http.StatusOK:
		answer.departure , answer.path , answer.found = parseTrace( response.Body , aircraft.SeenAt )
	case http.StatusNotFound:
	default:
		wait := min( max( retryAfter( response.Header ) , departureMissed ) , waitMax )
		feed.traces.nextAt = now.Add( wait )
		log.Printf( "[adsb] %s: a trace was answered %d" , source.Name , response.StatusCode )
	}
	return
}

// parseTrace reads the last flight in a readsb trace, and where it was first
// seen: the last place on the ground before it flew, else the first in the
// air. Each place is a list of seconds after the trace's own time, latitude,
// longitude, height in feet or "ground" or null, speed, heading, flags and
// feet a minute up.
// found is false when that flight had ended before seen_at.
func parseTrace( body io.Reader , seen_at time.Time ) ( departure Departure , path []Fix , found bool ) {
	answer := struct {
		Timestamp float64 `json:"timestamp"`
		Trace     [][]any `json:"trace"`
	}{}
	if json.NewDecoder( io.LimitReader( body , maxTraceBytes ) ).Decode( &answer ) != nil { return }
	flying , track := false , 0.0
	last , heights := Fix{} , []Heard{}
	for _ , place := range answer.Trace {
		if len( place ) < 7 { continue }
		after , after_ok := place[ 0 ].( float64 )
		lat , lat_ok := place[ 1 ].( float64 )
		lon , lon_ok := place[ 2 ].( float64 )
		if after_ok == false || lat_ok == false || lon_ok == false { continue }
		point := geo.Point{ Lat: lat , Lon: lon }
		if point.Valid() == false { continue }
		before := last
		last = Fix{ point , time.UnixMilli( int64( ( answer.Timestamp + after ) * 1000 ) ) }
		flags , _ := place[ 6 ].( float64 )
		gap := last.At.Sub( before.At )
		landed := gap >= landedGap && geo.Distance( before.Point , point ) < landedKt * geo.MetersPerNm * gap.Hours()
		if landed || ( int( flags ) & newLeg != 0 && gap >= legGap ) { flying , path = false , nil }
		if text , _ := place[ 3 ].( string ); text == "ground" {
			flying , path = false , []Fix{ last }
			departure , heights = Departure{ Point: point , At: last.At , Climbed: true } , nil
			continue
		}
		heading , has_heading := place[ 5 ].( float64 )
		height , height_ok := place[ 3 ].( float64 )
		if height_ok == false { height = UnknownHeight }
		if len( path ) == 0 {
			departure , heights = Departure{ Point: point , At: last.At , AltitudeFt: height } , nil
			if len( place ) > 7 {
				rate , _ := place[ 7 ].( float64 )
				departure.Climbed = rate >= ClimbingFpm
			}
		}
		if last.At.Sub( departure.At ) <= ClimbWithin { heights = append( heights , Heard{ last , height , height_ok } ) }
		// The same turns are kept as of what the feed hears itself.
		turned := has_heading && math.Abs( geo.Turn( track , heading ) ) >= trailTurnDeg
		if flying == false || turned || last.At.Sub( path[ len( path ) - 1 ].At ) >= trailEvery {
			path = append( path , last )
			if has_heading { track = heading }
		}
		flying = true
	}
	found = flying && seen_at.Sub( last.At ) <= traceGap
	if found == false {
		departure , path = Departure{} , nil
		return
	}
	if ClimbedAway( heights ) { departure.Climbed = true }
	if path[ len( path ) - 1 ].At.Before( last.At ) { path = append( path , last ) }
	return
}
