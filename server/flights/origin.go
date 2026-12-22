package flights

import (
	context "context"
	json "encoding/json"
	io "io"
	http "net/http"
	strings "strings"
	sync "sync"
	time "time"

	adsb "flyovernotifier/server/adsb"
	config "flyovernotifier/server/config"
	geo "flyovernotifier/server/geo"
)

// originTimeout is the longest an alert waits to say where its aircraft took
// off.
const originTimeout = 8 * time.Second

// sameBeginning is how far apart two first sightings of one takeoff can be.
const sameBeginning = 2 * time.Minute

// Origins finds where one aircraft took off, and the whole flight it is making.
// It is asked only about aircraft someone is being alerted to or has opened.
type Origins struct {
	feed     *adsb.Feed
	routes   *Routes
	airports *Airports
	settings *config.Holder
	client   *http.Client
	lock     sync.Mutex
	// backups is what the second source answered, by callsign: an open
	// aircraft is asked about every minute.
	backups map[ string ]knownRoute
}

func NewOrigins( feed *adsb.Feed , routes *Routes , airports *Airports , settings *config.Holder ) ( origins *Origins ) {
	origins = &Origins{ feed: feed , routes: routes , airports: airports , settings: settings , client: &http.Client{ Timeout: lookTimeout } , backups: map[ string ]knownRoute{} }
	return
}

// Warm reads the list of airports, so the first alert does not wait for it.
func ( origins *Origins ) Warm() {
	flyover := origins.settings.Get().Flyover
	if flyover.Enabled { origins.airports.Load( flyover.AirportsURL ) }
}

// Takeoff is where and when an aircraft took off. Airport is nil and At zero
// when not known, each on its own.
type Takeoff struct {
	Airport *Airport
	At      time.Time
	// Estimated is an At worked back from the distance flown, not seen.
	Estimated bool
}

// Find is where and when the aircraft took off, as far as anything says so in
// time.
func ( origins *Origins ) Find( hex string , choice adsb.Choice , helicopter bool ) ( takeoff Takeoff ) {
	answer := make( chan Takeoff , 1 )
	go func() { answer <- origins.find( hex , choice , helicopter ) }()
	select {
	case takeoff = <-answer:
	case <-time.After( originTimeout ):
	}
	return
}

// find asks the surest first: where the flight was first seen, by OpenSky,
// adsb.lol and then any other source, and then the published routes.
func ( origins *Origins ) find( hex string , choice adsb.Choice , helicopter bool ) ( takeoff Takeoff ) {
	var aircraft *adsb.Aircraft
	for _ , each := range origins.feed.Aircraft( choice ) {
		if each.Hex == hex { aircraft = &each }
	}
	if aircraft == nil { return }
	settings := origins.settings.Get().Flyover
	places := origins.airports.Load( settings.AirportsURL )
	first , seen , _ := origins.began( aircraft , choice , places , helicopter )
	if seen {
		if airport := leftFrom( places , first , helicopter ); airport != nil {
			takeoff = Takeoff{ Airport: airport , At: first.At }
			return
		}
	}
	flight := Work( aircraft , origins.routes.Find( settings.RoutesURL , aircraft.Flight ) , first , seen , time.Now() )
	if flight.Origin == nil { flight = Work( aircraft , origins.second( settings.RoutesBackupURL , aircraft.Flight ) , first , seen , time.Now() ) }
	takeoff = Takeoff{ flight.Origin , flight.DepartedAt , flight.DepartedEstimated }
	return
}

// Flight is everything that could be found out about the flight an aircraft is
// making, and where it has been on it. Either airport may be missing. The
// published routes come first, and what the aircraft itself did fills in what
// they do not know: the airport it was seen to leave, and the one it is coming
// in to land at.
func ( origins *Origins ) Flight( aircraft *adsb.Aircraft , choice adsb.Choice , helicopter bool ) ( flight Flight , trail []adsb.Fix ) {
	settings := origins.settings.Get().Flyover
	places := origins.airports.Held( settings.AirportsURL )
	first , seen , trail := origins.began( aircraft , choice , places , helicopter )
	defer func() {
		if seen == false || flight.Origin != nil || flight.DepartedAt.IsZero() == false { return }
		flight.HeardAt , flight.HeardNear = first.At , around( places , first.Point )
	}()
	now := time.Now()
	by := func( route []Airport ) ( result Flight ) {
		result = observed( Work( aircraft , route , first , seen , now ) , places , aircraft , first , seen , helicopter , now )
		return
	}
	flight = by( origins.routes.Find( settings.RoutesURL , aircraft.Flight ) )
	if flight.Origin != nil && flight.Destination != nil { return }
	// The second one is worth having only when it knows the whole route.
	if other := by( origins.second( settings.RoutesBackupURL , aircraft.Flight ) ); other.Origin != nil && other.Destination != nil { flight = other }
	return
}

// began is where the aircraft's flight was first seen by anyone, and its trail.
func ( origins *Origins ) began( aircraft *adsb.Aircraft , choice adsb.Choice , places []place , helicopter bool ) ( first adsb.Departure , seen bool , trail []adsb.Fix ) {
	if aircraft.OnGround { return }
	first , seen , trail = origins.feed.Flown( aircraft , choice , func( found adsb.Departure ) ( tookOff bool ) {
		// Without any airports there is nothing to find out.
		tookOff = len( places ) == 0 || leftFrom( places , withNow( found , aircraft ) , helicopter ) != nil
		return
	} )
	first , seen = withHeard( first , seen , origins.feed.Heard( aircraft.Hex , choice , time.Time{} ) )
	if seen { first = withNow( first , aircraft ) }
	return
}

// withHeard is the earlier of what others and this server first saw of a
// flight. When both saw its beginning, either can tell that it was climbing.
func withHeard( first adsb.Departure , seen bool , heard []adsb.Heard ) ( result adsb.Departure , ok bool ) {
	result , ok = first , seen
	if len( heard ) == 0 { return }
	own := heard[ 0 ]
	climbed := adsb.ClimbedAway( heard )
	switch {
	case seen == false || own.At.Before( first.At ):
		result , ok = adsb.Departure{ Point: own.Point , At: own.At , AltitudeFt: own.AltitudeFt , Climbed: climbed } , true
		if own.HasAltitude == false { result.AltitudeFt = adsb.UnknownHeight }
	case climbed && own.At.Sub( first.At ) <= sameBeginning:
		result.Climbed = true
	}
	return
}

// withNow is a beginning with what the aircraft does now, which is all that
// shows it is climbing when it has only just begun.
func withNow( first adsb.Departure , aircraft *adsb.Aircraft ) ( result adsb.Departure ) {
	result = first
	if aircraft.SeenAt.Sub( first.At ) > sameBeginning { return }
	if aircraft.HasVector && aircraft.RateFpm >= adsb.ClimbingFpm { result.Climbed = true }
	return
}

// leftFrom is the airport a flight that was first seen there took off from, or
// nil. One that was not climbing may only have come back into hearing beside
// an airport, on its way past.
func leftFrom( places []place , first adsb.Departure , helicopter bool ) ( airport *Airport ) {
	if first.Climbed { airport = nearestOf( places , first.Point , first.AltitudeFt , helicopter ) }
	return
}

// observed adds what the aircraft was seen to do to a flight. A route that
// begins somewhere else than it took off is dropped.
func observed( flight Flight , places []place , aircraft *adsb.Aircraft , first adsb.Departure , seen bool , helicopter bool , now time.Time ) ( result Flight ) {
	result = flight
	if seen {
		if from := leftFrom( places , first , helicopter ); from != nil {
			if result.Origin == nil || geo.Distance( result.Origin.Point , from.Point ) > takeoffWithinM { result = Flight{ Origin: from } }
			result.DepartedAt , result.DepartedEstimated = first.At , false
		}
	}
	if result.Destination != nil { return }
	// An airliner coming down over a private strip is on its way to somewhere
	// tickets are sold to.
	to := landingAmong( places , aircraft , airlineFlight.MatchString( aircraft.Flight ) )
	if to == nil { return }
	result.Destination = to
	if left := flyingTime( aircraft , geo.Distance( geo.Point{ Lat: aircraft.Lat , Lon: aircraft.Lon } , to.Point ) , 0 , 0 ); left > 0 { result.LandsAt = now.Add( left ).Round( time.Second ) }
	return
}

type backupAirport struct {
	ICAO      string  `json:"icao_code"`
	IATA      string  `json:"iata_code"`
	Name      string  `json:"name"`
	City      string  `json:"municipality"`
	Elevation float64 `json:"elevation"`
	Lat       float64 `json:"latitude"`
	Lon       float64 `json:"longitude"`
}

func ( from *backupAirport ) airport() ( airport Airport ) {
	airport = Airport{ Point: geo.Point{ Lat: from.Lat , Lon: from.Lon } , Code: from.ICAO , IATA: from.IATA , Name: from.Name , City: from.City , ElevationFt: from.Elevation }
	return
}

// second is the route of a callsign from adsbdb, asked for again only once the
// last answer is old.
func ( origins *Origins ) second( base string , callsign string ) ( airports []Airport ) {
	if base == "" || airlineFlight.MatchString( callsign ) == false { return }
	now := time.Now()
	origins.lock.Lock()
	held , known := origins.backups[ callsign ]
	origins.lock.Unlock()
	if known && now.Before( held.until ) {
		airports = held.airports
		return
	}
	airports = origins.askSecond( base , callsign )
	kept := routeKept
	if len( airports ) == 0 { kept = routeMissed }
	origins.lock.Lock()
	defer origins.lock.Unlock()
	if len( origins.backups ) >= routesMost {
		for each , route := range origins.backups {
			if now.After( route.until ) || len( origins.backups ) >= routesMost { delete( origins.backups , each ) }
		}
	}
	origins.backups[ callsign ] = knownRoute{ airports , now.Add( kept ) }
	return
}

// askSecond makes the request. Only the callsign is sent.
func ( origins *Origins ) askSecond( base string , callsign string ) ( airports []Airport ) {
	ctx , cancel := context.WithTimeout( context.Background() , lookTimeout )
	defer cancel()
	request , err := http.NewRequestWithContext( ctx , http.MethodGet , strings.TrimRight( base , "/" ) + "/callsign/" + callsign , nil )
	if err != nil { return }
	request.Header.Set( "User-Agent" , "flyover-notifier" )
	response , err := origins.client.Do( request )
	if err != nil { return }
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK { return }
	answer := struct {
		Response struct {
			Route struct {
				Origin      backupAirport `json:"origin"`
				Destination backupAirport `json:"destination"`
			} `json:"flightroute"`
		} `json:"response"`
	}{}
	if json.NewDecoder( io.LimitReader( response.Body , maxFileBytes ) ).Decode( &answer ) != nil { return }
	from , to := answer.Response.Route.Origin.airport() , answer.Response.Route.Destination.airport()
	if from.Code == "" || to.Code == "" || from.Point.Valid() == false || to.Point.Valid() == false { return }
	airports = []Airport{ from , to }
	return
}
