package flyover

import (
	time "time"

	adsb "flyovernotifier/server/adsb"
	flights "flyovernotifier/server/flights"
	geo "flyovernotifier/server/geo"
	models "flyovernotifier/server/models"
)

const (
	// airportWatchM is how far around an airport is looked at for landings and
	// takeoffs, and for how long one aircraft is still on the same visit.
	airportWatchM = 15 * geo.MetersPerNm
	// inboundAway is how long an aircraft on its way must have stopped counting
	// before it is told about again: it can be out of reach for long.
	inboundAway = 3 * time.Hour
	// finalM is how near the airport a landing needs only agreeingLate reports.
	finalM = 3 * geo.MetersPerNm
)

// away is how long an aircraft must have stopped counting before it is told
// about again.
func ( key sightingKey ) away() ( length time.Duration ) {
	length = cooldown
	if key.event == models.EventInbound { length = inboundAway }
	return
}

// airportAreas is where aircraft have to be looked for: soon at the pace of the
// zones, and later as wide places are.
func airportAreas( chosen *models.PlaneAlert , place *PlanePlace ) ( soon []adsb.Area , later []adsb.Area ) {
	if chosen.Tells( models.EventLanding ) || chosen.Tells( models.EventTakeoff ) { soon = append( soon , place.Area( airportWatchM ) ) }
	if chosen.Tells( models.EventNear ) { later = append( later , place.Area( chosen.DistanceM ) ) }
	if chosen.Tells( models.EventInbound ) { later = append( later , place.Area( models.PlaneAlertFarM * 2 ) ) }
	return
}

// AirportReachM is how far from its airport a plane alert's aircraft count as
// near enough now.
func AirportReachM( settings *models.PlaneAlertSettings ) ( most_m float64 ) {
	most_m = airportWatchM
	if settings.Tells( models.EventNear ) { most_m = settings.DistanceM }
	return
}

// airportEvent is something to tell about at an airport.
type airportEvent struct {
	event    string
	away_m   float64
	lands_at time.Time
}

// atAirport is what a chosen aircraft did at the alert's airport that has not
// been told yet.
func ( engine *Engine ) atAirport( chosen *models.PlaneAlert , place *PlanePlace , aircraft *adsb.Aircraft , choice adsb.Choice , now time.Time ) ( happened []airportEvent ) {
	// The middle is what an airport's place in the lists is.
	here := geo.Point{ Lat: aircraft.Lat , Lon: aircraft.Lon }
	middle_m := geo.Distance( here , place.Zone.Center )
	away_m := max( 0 , middle_m - place.Zone.RadiusM )
	add := func( event string , lands_at time.Time ) { happened = append( happened , airportEvent{ event , away_m , lands_at } ) }
	if chosen.Tells( models.EventNear ) && away_m <= chosen.DistanceM && engine.arrived( chosen , aircraft , models.EventNear , now ) { add( models.EventNear , time.Time{} ) }
	if engine.Arrivals == nil { return }
	if chosen.Tells( models.EventLanding ) && middle_m <= airportWatchM {
		landing := false
		if middle_m <= flights.ApproachWithinM {
			at := engine.Arrivals.LandingAt( aircraft )
			landing = at != nil && at.Ident == chosen.Airport.ID
		}
		if engine.landing( chosen , aircraft , landing , middle_m , now ) {
			lands_at := time.Time{}
			if aircraft.SpeedKt >= 1 { lands_at = now.Add( time.Duration( middle_m / geo.MetersPerNm / aircraft.SpeedKt * float64( time.Hour ) ) ) }
			add( models.EventLanding , lands_at )
		}
	}
	if chosen.Tells( models.EventTakeoff ) && middle_m <= airportWatchM {
		from := engine.Arrivals.TookOffFrom( aircraft , engine.feed.Heard( aircraft.Hex , choice , time.Time{} ) , KindOf( aircraft ) == KindHelicopter , now )
		if from != nil && from.Ident == chosen.Airport.ID && engine.arrived( chosen , aircraft , models.EventTakeoff , now ) { add( models.EventTakeoff , time.Time{} ) }
	}
	if chosen.Tells( models.EventInbound ) {
		flight , known := engine.Arrivals.BoundFor( aircraft , now )
		switch {
		case known == false && engine.settled( chosen , now ) == false:
			// It was there already. Its route may come later than that.
			engine.arrived( chosen , aircraft , models.EventInbound , now )
		case flight.Destination != nil && goesTo( flight.Destination , chosen.Airport ) && engine.arrived( chosen , aircraft , models.EventInbound , now ):
			add( models.EventInbound , flight.LandsAt )
		}
	}
	return
}

// goesTo is whether the airport of a published route is the one chosen.
func goesTo( destination *flights.Airport , airport *models.AlertAirport ) ( result bool ) {
	result = destination.Code != "" && ( destination.Code == airport.ICAO || destination.Code == airport.ID )
	return
}

// landing is whether to tell now about an aircraft near the airport, landing
// there by its latest report or not. Several in a row have to say so. While it
// stays near, practicing one landing after another, it is told about once.
func ( engine *Engine ) landing( chosen *models.PlaneAlert , aircraft *adsb.Aircraft , landing bool , away_m float64 , now time.Time ) ( result bool ) {
	key := sightingKey{ chosen.ID , aircraft.Hex , models.EventLanding }
	seen := engine.sightings[ key ]
	if seen != nil && now.Sub( seen.counted ) > key.away() { seen = nil }
	if seen == nil {
		if landing == false { return }
		seen = &sighting{}
		engine.sightings[ key ] = seen
	}
	seen.counted = now
	if seen.alerted.IsZero() == false { return }
	if landing == false {
		seen.reports = 0
		return
	}
	if aircraft.SeenAt.After( seen.lastFix ) {
		if seen.reports == 0 { seen.firstFix = aircraft.SeenAt }
		seen.lastFix = aircraft.SeenAt
		seen.reports++
	}
	sure := seen.reports >= agreeing && seen.lastFix.Sub( seen.firstFix ) >= confirmFor
	if away_m <= finalM && seen.reports >= agreeingLate { sure = true }
	if sure == false { return }
	seen.alerted = now
	result = engine.settled( chosen , now )
	return
}
