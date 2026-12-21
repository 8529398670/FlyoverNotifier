package flyover

import (
	math "math"
	slices "slices"
	strings "strings"
	time "time"

	adsb "flyovernotifier/server/adsb"
	db "flyovernotifier/server/db"
	geo "flyovernotifier/server/geo"
	models "flyovernotifier/server/models"
)

const (
	// planeSeenBefore is how far back alerts are read after a restart, so that
	// an aircraft still there is not told about again.
	planeSeenBefore = 3 * time.Hour
	// planeComingMost is how far ahead the moment a chosen aircraft is nearest
	// is worked out.
	planeComingMost = 20 * time.Minute
	// planePathMost is how much of its expected path is kept with the alert.
	planePathMost = 10 * time.Minute
)

// matchesPattern is whether text is like a pattern in capitals, where * is any
// characters, none too, and ? any one.
func matchesPattern( text string , pattern string ) ( result bool ) {
	at , star , tried := 0 , -1 , 0
	for index := 0; index < len( text ); {
		switch {
		case at < len( pattern ) && pattern[ at ] == '*':
			star , tried = at , index
			at++
		case at < len( pattern ) && ( pattern[ at ] == '?' || pattern[ at ] == text[ index ] ):
			at++
			index++
		case star >= 0:
			// The last * takes one character more.
			tried++
			at , index = star + 1 , tried
		default:
			return
		}
	}
	result = strings.Trim( pattern[ at: ] , "*" ) == ""
	return
}

func matchesAny( text string , patterns []string ) ( result bool ) {
	text = strings.ToUpper( strings.ReplaceAll( text , " " , "" ) )
	for _ , pattern := range patterns {
		if text != "" && matchesPattern( text , pattern ) { result = true }
	}
	return
}

// matchesRegistration is whether an aircraft's registration or its address is
// like any of the patterns, with or without the dashes.
func matchesRegistration( aircraft *adsb.Aircraft , patterns []string ) ( result bool ) {
	bare := []string{}
	for _ , pattern := range patterns { bare = append( bare , strings.ReplaceAll( pattern , "-" , "" ) ) }
	result = matchesAny( strings.ReplaceAll( aircraft.Registration , "-" , "" ) , bare ) || matchesAny( aircraft.Hex , bare )
	return
}

func matchesClass( aircraft *adsb.Aircraft , classes []string ) ( result bool ) {
	result = len( classes ) > 0 && slices.Contains( classes , IconOf( aircraft ) )
	return
}

// Classes is every class a plane alert or a zone's filter can be for.
func Classes() ( classes []string ) {
	for _ , icon := range Icons {
		if icon != IconVehicle && icon != IconUnknown { classes = append( classes , icon ) }
	}
	return
}

// Chosen is whether an aircraft is one a plane alert is for.
func Chosen( settings *models.PlaneAlertSettings , aircraft *adsb.Aircraft ) ( result bool ) {
	if aircraft.OnGround || ( settings.MilitaryOnly && aircraft.Military == false ) { return }
	if len( settings.Callsigns ) > 0 && matchesAny( aircraft.Flight , settings.Callsigns ) == false { return }
	if len( settings.Types ) > 0 && matchesAny( aircraft.Type , settings.Types ) == false { return }
	if len( settings.Registrations ) > 0 && matchesRegistration( aircraft , settings.Registrations ) == false { return }
	if len( settings.Classes ) > 0 && matchesClass( aircraft , settings.Classes ) == false { return }
	result = true
	return
}

// PlanePlace is a zone a plane alert measures from.
type PlanePlace struct {
	Zone   *models.Zone
	Wanted Wanted
}

// PlacesFor is the zones a plane alert is about: the one it names, also when
// that is switched off, or every one that is on. For one about an airport it is
// a zone in the airport's place. where says where a zone that
// follows someone is.
func PlacesFor( alert *models.PlaneAlert , zones []*models.Zone , where func( zone *models.Zone ) ( Spot , bool ) ) ( places []PlanePlace ) {
	if alert.Airport != nil {
		zone := alert.Airport.Zone( alert.UserID )
		if wanted , ok := WantedFor( zone , Spot{} , false ); ok { places = append( places , PlanePlace{ zone , wanted } ) }
		return
	}
	for _ , zone := range zones {
		if zone.UserID != alert.UserID { continue }
		if ( alert.ZoneID == "" && zone.Enabled == false ) || ( alert.ZoneID != "" && alert.ZoneID != zone.ID ) { continue }
		spot , known := where( zone )
		if wanted , ok := WantedFor( zone , spot , known ); ok { places = append( places , PlanePlace{ zone , wanted } ) }
	}
	return
}

// Area is the circle to look in for aircraft that near the place.
func ( place *PlanePlace ) Area( distance_m float64 ) ( area adsb.Area ) {
	middle := place.Wanted.Shape.Plane.Origin
	area = adsb.Area{ Lat: middle.Lat , Lon: middle.Lon , RadiusNm: int( math.Min( math.Ceil( ( place.Wanted.Shape.ReachM + distance_m ) / geo.MetersPerNm ) + 1 , adsb.MaxRadiusNm ) ) }
	return
}

// NearestPlace is the place an aircraft is nearest to, and how far it is from
// that one's edge, when that is no more than most_m.
func NearestPlace( places []PlanePlace , aircraft *adsb.Aircraft , most_m float64 ) ( nearest *PlanePlace , away_m float64 ) {
	here := geo.Point{ Lat: aircraft.Lat , Lon: aircraft.Lon }
	for index := range places {
		shape := places[ index ].Wanted.Shape
		// Far apart the world is not flat: measured to the middle, less the
		// part of the zone that is on the way.
		away := geo.Distance( shape.Plane.Origin , here )
		if away < 4 * shape.ReachM + 50000 {
			away = shape.Distance( shape.Plane.Flatten( here ) )
		} else { away -= shape.ReachM }
		if away > most_m || ( nearest != nil && away >= away_m ) { continue }
		nearest , away_m = &places[ index ] , away
	}
	return
}

// comesIn is how long until an aircraft is nearest to a point if it flies
// straight on, 0 when it is going away.
func comesIn( aircraft *adsb.Aircraft , point geo.Point ) ( in time.Duration ) {
	if aircraft.HasVector == false || aircraft.SpeedKt < 1 { return }
	here := geo.Point{ Lat: aircraft.Lat , Lon: aircraft.Lon }
	ahead := geo.Distance( here , point ) * math.Cos( geo.Turn( geo.Bearing( here , point ) , aircraft.TrackDeg ) * math.Pi / 180 )
	seconds := ahead / ( aircraft.SpeedKt * geo.MetersPerNm / 3600 )
	in = time.Duration( math.Max( 0 , math.Min( seconds , planeComingMost.Seconds() ) ) * float64( time.Second ) )
	return
}

// planeAlerts checks one instance's plane alerts, and adds where each person's
// have to be looked for to watching. Those areas are wide, so like the ones
// only learned from they wait for the zones' turns. A landing or a takeoff does
// not wait, so the small areas around airports go in prompt, with the zones'.
func ( engine *Engine ) planeAlerts( scope string , store *db.Store , alerts []*models.PlaneAlert , zones []*models.Zone , active map[ uint64 ]bool , choiceOf func( uint64 ) ( adsb.Choice , error ) , aircraft func( adsb.Choice ) []adsb.Aircraft , prompt map[ uint64 ][]adsb.Area , watching map[ uint64 ][]adsb.Area , now time.Time ) ( told bool , err error ) {
	if engine.started.IsZero() { engine.started = now }
	where := func( zone *models.Zone ) ( spot Spot , known bool ) { spot , known = engine.live.For( scope , zone ); return }
	for _ , chosen := range alerts {
		if chosen.Enabled == false || active[ chosen.UserID ] == false { continue }
		places := PlacesFor( chosen , zones , where )
		if len( places ) == 0 { continue }
		if chosen.Airport != nil {
			soon , later := airportAreas( chosen , &places[ 0 ] )
			prompt[ chosen.UserID ] , watching[ chosen.UserID ] = append( prompt[ chosen.UserID ] , soon... ) , append( watching[ chosen.UserID ] , later... )
		} else {
			for index := range places { watching[ chosen.UserID ] = append( watching[ chosen.UserID ] , places[ index ].Area( chosen.DistanceM ) ) }
		}
		choice , choice_err := choiceOf( chosen.UserID )
		if choice_err != nil {
			err = choice_err
			return
		}
		tell := func( place *PlanePlace , each *adsb.Aircraft , away_m float64 , event string , lands_at time.Time ) ( tell_err error ) {
			alert , pass := newPlaneAlert( chosen , place , each , away_m , now )
			alert.Event , alert.LandsAt = event , lands_at.UTC()
			if tell_err = models.SaveFlyoverAlert( store , alert ); tell_err != nil { return }
			engine.record( scope , alert , place.Zone , each , pass , choice , now )
			told = true
			if alert.Quiet == false { engine.alert( scope , alert , chosen.Ways() ) }
			return
		}
		seen := aircraft( choice )
		for index := range seen {
			each := &seen[ index ]
			if Chosen( &chosen.PlaneAlertSettings , each ) == false { continue }
			if chosen.Airport != nil {
				for _ , happened := range engine.atAirport( chosen , &places[ 0 ] , each , choice , now ) {
					if err = tell( &places[ 0 ] , each , happened.away_m , happened.event , happened.lands_at ); err != nil { return }
				}
				continue
			}
			place , away_m := NearestPlace( places , each , chosen.DistanceM )
			if place == nil || engine.arrived( chosen , each , "" , now ) == false { continue }
			if err = tell( place , each , away_m , "" , time.Time{} ); err != nil { return }
		}
	}
	return
}

// arrived is whether an aircraft that is there now was not before. One that is
// there when the plane alert is made is only noted, and so is one there when the
// server starts: which were noted before that is not saved.
func ( engine *Engine ) arrived( chosen *models.PlaneAlert , aircraft *adsb.Aircraft , event string , now time.Time ) ( result bool ) {
	key := sightingKey{ chosen.ID , aircraft.Hex , event }
	seen := engine.sightings[ key ]
	if seen == nil || now.Sub( seen.counted ) > key.away() {
		seen = &sighting{ alerted: now }
		engine.sightings[ key ] = seen
		result = engine.settled( chosen , now )
	}
	seen.counted = now
	return
}

// settled is whether it was made and the server started long enough ago to tell
// what comes from what was there.
func ( engine *Engine ) settled( chosen *models.PlaneAlert , now time.Time ) ( result bool ) {
	result = now.Sub( chosen.ChangedAt ) > models.PlaneAlertSettle && now.Sub( engine.started ) > models.PlaneAlertSettle
	return
}

func newPlaneAlert( chosen *models.PlaneAlert , place *PlanePlace , aircraft *adsb.Aircraft , away_m float64 , now time.Time ) ( alert *models.FlyoverAlert , pass *Pass ) {
	middle , here := place.Wanted.Shape.Plane.Origin , geo.Point{ Lat: aircraft.Lat , Lon: aircraft.Lon }
	in := comesIn( aircraft , middle )
	above := math.Max( 0 , aircraft.AltitudeFt - place.Wanted.ElevationFt ) * geo.MetersPerFt
	pass = &Pass{ ClosestIn: in , DistanceM: away_m , AltitudeFt: aircraft.AltitudeFt , FromDeg: geo.Bearing( middle , here ) , LoudestDb: math.Max( 0 , Loudness( KindOf( aircraft ) , math.Hypot( away_m , above ) ) ) }
	alert = newAlert( place.Zone , aircraft , pass , now )
	alert.PlaneAlertID , alert.PlaneAlertName , alert.Recorded = chosen.ID , chosen.Name , true
	alert.Quiet = chosen.Quiet( now )
	// Where a zone that follows someone was is never kept, and the aircraft's
	// place with an exact distance and direction would say it.
	if place.Zone.Shape == models.ShapeFollow && alert.Overhead == false {
		alert.DistanceM = math.Max( 1000 , math.Round( away_m / 1000 ) * 1000 )
		alert.FromDeg = math.Round( alert.FromDeg / 45 ) * 45
	}
	// Only so much of the path ahead is worth keeping.
	pass.ClosestIn = min( in , planePathMost )
	return
}
