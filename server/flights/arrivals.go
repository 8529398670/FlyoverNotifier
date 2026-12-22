package flights

import (
	math "math"
	sync "sync"
	time "time"

	adsb "flyovernotifier/server/adsb"
	config "flyovernotifier/server/config"
	geo "flyovernotifier/server/geo"
)

const (
	// ApproachWithinM is how far from an airport a landing there is looked for.
	ApproachWithinM = 10 * geo.MetersPerNm
	// A landing comes down at least this fast, and is no higher than
	// approachStartFt above the field with approachFtPerNm more for every mile
	// left. A usual approach is about 320 feet a mile. Heights are by the
	// standard pressure, so they can be some hundred feet off.
	approachFpm      = 150
	approachStartFt  = 800
	approachFtPerNm  = 420
	approachUnderFt  = 900
	approachLeastPer = 120
	// Beside the field and this low, it is landing whichever way it points.
	besideM  = 2500
	besideFt = 800
	// How far to the side of an airport's middle its runways can be aimed at.
	asideM       = 1200
	asideMediumM = 2200
	asideLargeM  = 3500
	// departedWithin is how long after it was first heard a takeoff is news.
	departedWithin = 6 * time.Minute
	// How long a looked up route is used, and how long none is, which may be
	// for want of an answer.
	routeKept   = 6 * time.Hour
	routeMissed = 30 * time.Minute
	routesMost  = 10000
)

type knownRoute struct {
	airports []Airport
	until    time.Time
}

// Arrivals says which airport an aircraft is landing at, took off from or is
// on its way to. It never waits for the network: what is not known yet is
// looked up meanwhile.
type Arrivals struct {
	routes   *Routes
	airports *Airports
	settings *config.Holder
	lock     sync.Mutex
	known    map[ string ]knownRoute
	// waiting is the callsigns to look up, in order, and queued the same ones.
	waiting []string
	queued  map[ string ]bool
	working bool
}

func NewArrivals( routes *Routes , airports *Airports , settings *config.Holder ) ( arrivals *Arrivals ) {
	arrivals = &Arrivals{ routes: routes , airports: airports , settings: settings , known: map[ string ]knownRoute{} , queued: map[ string ]bool{} }
	return
}

// LandingAt is the airport an aircraft is coming in to land at, nil for none.
func ( arrivals *Arrivals ) LandingAt( aircraft *adsb.Aircraft ) ( airport *Airport ) {
	airport = landingAt( arrivals.airports.Held( arrivals.settings.Get().Flyover.AirportsURL ) , aircraft )
	return
}

func landingAt( places []place , aircraft *adsb.Aircraft ) ( airport *Airport ) {
	airport = landingAmong( places , aircraft , false )
	return
}

// landingAmong is landingAt, with ticketed for only the airports that have an
// IATA code.
func landingAmong( places []place , aircraft *adsb.Aircraft , ticketed bool ) ( airport *Airport ) {
	if aircraft.OnGround || aircraft.HasAltitude == false || aircraft.HasVector == false || aircraft.RateFpm > -approachFpm { return }
	here := geo.Point{ Lat: aircraft.Lat , Lon: aircraft.Lon }
	best := math.Inf( 1 )
	for index := range places {
		each := &places[ index ]
		// Cheap, and leaves out nearly all of them.
		if each.pad || ( ticketed && each.IATA == "" ) || math.Abs( each.Lat - here.Lat ) > 0.2 { continue }
		away := geo.Distance( here , each.Point )
		if away > ApproachWithinM || approaches( aircraft , each , away ) == false { continue }
		// Several can lie on one line. It is the one nearest to where it will
		// be down, coming down as it does now.
		height := math.Max( 0 , aircraft.AltitudeFt - each.ElevationFt )
		down := geo.Move( here , aircraft.TrackDeg , math.Min( height / -aircraft.RateFpm * aircraft.SpeedKt * geo.MetersPerNm / 60 , ApproachWithinM ) )
		off := geo.Distance( down , each.Point ) - each.closer
		if off < best { best , airport = off , &each.Airport }
	}
	return
}

// approaches is whether an aircraft coming down could be landing at the place.
func approaches( aircraft *adsb.Aircraft , to *place , away_m float64 ) ( result bool ) {
	height := aircraft.AltitudeFt - to.ElevationFt
	if away_m <= besideM && height <= besideFt {
		result = true
		return
	}
	aside_most := float64( asideM )
	switch to.closer {
	case largerM:
		aside_most = asideLargeM
	case mediumM:
		aside_most = asideMediumM
	}
	turn := geo.Turn( aircraft.TrackDeg , geo.Bearing( geo.Point{ Lat: aircraft.Lat , Lon: aircraft.Lon } , to.Point ) ) * math.Pi / 180
	ahead , aside := away_m * math.Cos( turn ) , math.Abs( away_m * math.Sin( turn ) )
	if ahead <= 0 || aside > aside_most { return }
	miles := ahead / geo.MetersPerNm
	result = height <= approachStartFt + approachFtPerNm * miles && height >= approachLeastPer * miles - approachUnderFt
	return
}

// TookOffFrom is the airport an aircraft was just seen to take off from, nil
// for none. heard is where it has been, oldest first.
func ( arrivals *Arrivals ) TookOffFrom( aircraft *adsb.Aircraft , heard []adsb.Heard , helicopter bool , now time.Time ) ( airport *Airport ) {
	if aircraft.OnGround || aircraft.HasAltitude == false || len( heard ) == 0 || now.Sub( heard[ 0 ].At ) > departedWithin { return }
	path := append( heard[ :len( heard ):len( heard ) ] , adsb.Heard{ Fix: adsb.Fix{ Point: geo.Point{ Lat: aircraft.Lat , Lon: aircraft.Lon } , At: aircraft.SeenAt } , AltitudeFt: aircraft.AltitudeFt , HasAltitude: true } )
	if adsb.ClimbedAway( path ) == false { return }
	airport = nearestOf( arrivals.airports.Held( arrivals.settings.Get().Flyover.AirportsURL ) , path[ 0 ].Point , path[ 0 ].AltitudeFt , helicopter )
	return
}

// BoundFor is the flight an aircraft is making by its published route. known is
// false while that is still being looked up. The flight has no Destination
// when there is no route, or it is plainly not flying it.
func ( arrivals *Arrivals ) BoundFor( aircraft *adsb.Aircraft , now time.Time ) ( flight Flight , known bool ) {
	base := arrivals.settings.Get().Flyover.RoutesURL
	if base == "" || aircraft.OnGround || airlineFlight.MatchString( aircraft.Flight ) == false {
		known = true
		return
	}
	route , known := arrivals.route( base , aircraft.Flight , now )
	if len( route ) == 0 { return }
	flight = Work( aircraft , route , adsb.Departure{} , false , now )
	// Climbing out beside it, it is leaving on the next leg of its route.
	if flight.Destination != nil && aircraft.RateFpm > climbingFpm && geo.Distance( geo.Point{ Lat: aircraft.Lat , Lon: aircraft.Lon } , flight.Destination.Point ) < turningM { flight = Flight{} }
	return
}

func ( arrivals *Arrivals ) route( base string , callsign string , now time.Time ) ( airports []Airport , known bool ) {
	arrivals.lock.Lock()
	defer arrivals.lock.Unlock()
	held , known := arrivals.known[ callsign ]
	airports = held.airports
	if ( known && now.Before( held.until ) ) || arrivals.queued[ callsign ] || len( arrivals.waiting ) >= routesMost { return }
	arrivals.waiting = append( arrivals.waiting , callsign )
	arrivals.queued[ callsign ] = true
	if arrivals.working == false {
		arrivals.working = true
		go arrivals.work( base )
	}
	return
}

// work looks up what is waiting, one after another, and ends with the last.
func ( arrivals *Arrivals ) work( base string ) {
	for {
		arrivals.lock.Lock()
		if len( arrivals.waiting ) == 0 {
			arrivals.working = false
			arrivals.lock.Unlock()
			return
		}
		callsign := arrivals.waiting[ 0 ]
		arrivals.waiting = arrivals.waiting[ 1: ]
		arrivals.lock.Unlock()

		found := arrivals.routes.Find( base , callsign )
		now := time.Now()
		kept := routeKept
		if len( found ) == 0 { kept = routeMissed }

		arrivals.lock.Lock()
		if len( arrivals.known ) >= routesMost {
			for each , route := range arrivals.known {
				if now.After( route.until ) || len( arrivals.known ) >= routesMost { delete( arrivals.known , each ) }
			}
		}
		arrivals.known[ callsign ] = knownRoute{ found , now.Add( kept ) }
		delete( arrivals.queued , callsign )
		arrivals.lock.Unlock()
	}
}
