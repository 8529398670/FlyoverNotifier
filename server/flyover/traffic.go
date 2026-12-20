package flyover

import (
	log "log"
	math "math"
	sync "sync"
	time "time"

	adsb "flyovernotifier/server/adsb"
	db "flyovernotifier/server/db"
	geo "flyovernotifier/server/geo"
	models "flyovernotifier/server/models"
)

const (
	// leftAfter is how long an aircraft must be away from a zone for its visit
	// to be over, so one circling nearby is one visit.
	leftAfter = 10 * time.Minute
	// joinWithin is how far apart two reports may be for the line between them
	// to be where it flew.
	joinWithin = 2 * time.Minute
	// joinEveryM is how finely that line is measured.
	joinEveryM = 100
	// lookMost is the most one look counts as watching, after a pause.
	lookMost = 30 * time.Second
	// trafficEvery is how often what was learned is written down.
	trafficEvery = time.Minute
)

type trafficZone struct {
	scope string
	zone  string
	place string
}

type trafficVisit struct {
	trafficZone
	hex string
}

// passing is a visit that is not over.
type passing struct {
	visit   models.Visit
	spot    geo.XY
	lastFix time.Time
	// near is when it was last close enough to keep.
	near time.Time
}

type trafficHour struct {
	trafficZone
	hour time.Time
}

// traffic notes what flies near each zone. Only the engine's goroutine changes
// it; lock is for those who ask about visits that are not written down yet.
type traffic struct {
	lock    sync.Mutex
	passing map[ trafficVisit ]*passing
	// looked is when each zone was last watched with a source answering.
	looked map[ trafficZone ]time.Time
	// unsaved is by scope, then by hour.
	unsaved map[ string ]map[ trafficHour ]*models.TrafficHour
	saved   map[ string ]time.Time
}

func newTraffic() ( learned *traffic ) {
	learned = &traffic{ passing: map[ trafficVisit ]*passing{} , looked: map[ trafficZone ]time.Time{} , unsaved: map[ string ]map[ trafficHour ]*models.TrafficHour{} , saved: map[ string ]time.Time{} }
	return
}

// trafficShape measures to the middle of a circle: see models.Visit.AwayM.
func trafficShape( zone *models.Zone ) ( shape *Shape , reach_m float64 ) {
	if zone.Shape == models.ShapePolygon {
		shape , reach_m = NewPolygon( zone.Points ) , models.TrafficNearM
		return
	}
	shape , reach_m = NewCircle( zone.Center , 0 ) , zone.RadiusM + models.TrafficNearM
	return
}

// observe takes one look at one zone. watching is whether a source has
// answered about it lately: without one, seeing nothing means nothing.
func ( learned *traffic ) observe( scope string , zone *models.Zone , seen []adsb.Aircraft , watching bool , now time.Time ) {
	learned.lock.Lock()
	defer learned.lock.Unlock()
	at := trafficZone{ scope , zone.ID , zone.TrafficPlace() }
	if at.place == "" { return }
	if watching {
		if before , known := learned.looked[ at ]; known { learned.hour( at , now ).WatchedSeconds += math.Min( now.Sub( before ).Seconds() , lookMost.Seconds() ) }
		learned.looked[ at ] = now
	} else {
		delete( learned.looked , at )
	}
	shape , reach_m := trafficShape( zone )
	// Cheap enough to ask of every aircraft there is, unlike the distance.
	most_lat := ( shape.ReachM + reach_m ) / 110000
	for index := range seen {
		aircraft := &seen[ index ]
		if aircraft.OnGround || aircraft.HasAltitude == false { continue }
		key := trafficVisit{ at , aircraft.Hex }
		current := learned.passing[ key ]
		if current == nil && math.Abs( aircraft.Lat - shape.Plane.Origin.Lat ) > most_lat { continue }
		if current != nil && aircraft.SeenAt.After( current.lastFix ) == false { continue }
		spot := shape.Plane.Flatten( geo.Point{ Lat: aircraft.Lat , Lon: aircraft.Lon } )
		away := shape.Distance( spot )
		if current == nil {
			if away > reach_m { continue }
			current = &passing{ visit: models.Visit{ Hex: aircraft.Hex , AwayM: math.Inf( 1 ) } , spot: spot , lastFix: aircraft.SeenAt }
			learned.passing[ key ] = current
		}
		current.take( aircraft , shape , spot )
		if away <= reach_m { current.near = aircraft.SeenAt }
	}
}

// take follows an aircraft to its next report, and keeps the closest point of
// the way there.
func ( current *passing ) take( aircraft *adsb.Aircraft , shape *Shape , spot geo.XY ) {
	visit := &current.visit
	for _ , each := range []struct{ kept *string; fresh string }{
		{ &visit.Flight , aircraft.Flight } , { &visit.Registration , aircraft.Registration } , { &visit.Type , aircraft.Type },
		{ &visit.Description , aircraft.Description } , { &visit.Category , aircraft.Category },
	} {
		if each.fresh != "" { *each.kept = each.fresh }
	}
	visit.Military = visit.Military || aircraft.Military
	from , since := current.spot , aircraft.SeenAt.Sub( current.lastFix )
	if since > joinWithin { from , since = spot , 0 }
	way := geo.XY{ X: spot.X - from.X , Y: spot.Y - from.Y }
	pieces := math.Ceil( math.Hypot( way.X , way.Y ) / joinEveryM ) + 1
	for piece := 1.0; piece <= pieces; piece++ {
		part := piece / pieces
		away := math.Round( shape.Distance( geo.XY{ X: from.X + part * way.X , Y: from.Y + part * way.Y } ) )
		if away >= visit.AwayM { continue }
		visit.AwayM = away
		visit.At = aircraft.SeenAt.Add( -time.Duration( ( 1 - part ) * float64( since ) ) ).UTC().Truncate( time.Second )
		visit.AltitudeFt , visit.TrackDeg = math.Round( aircraft.AltitudeFt ) , math.Round( aircraft.TrackDeg )
	}
	current.spot , current.lastFix = spot , aircraft.SeenAt
}

// hour is the unsaved record for a zone at a moment.
func ( learned *traffic ) hour( at trafficZone , when time.Time ) ( record *models.TrafficHour ) {
	key := trafficHour{ at , when.UTC().Truncate( time.Hour ) }
	hours := learned.unsaved[ at.scope ]
	if hours == nil {
		hours = map[ trafficHour ]*models.TrafficHour{}
		learned.unsaved[ at.scope ] = hours
	}
	record = hours[ key ]
	if record == nil {
		record = &models.TrafficHour{ ZoneID: at.zone , Place: at.place , Hour: key.hour }
		hours[ key ] = record
	}
	return
}

// end closes the visits of aircraft that have been away long enough, or with
// all, every one.
func ( learned *traffic ) end( scope string , all bool , now time.Time ) ( ended int ) {
	learned.lock.Lock()
	defer learned.lock.Unlock()
	for key , current := range learned.passing {
		if key.scope != scope || ( all == false && now.Sub( current.near ) <= leftAfter ) { continue }
		record := learned.hour( key.trafficZone , current.visit.At )
		record.Visits = append( record.Visits , current.visit )
		delete( learned.passing , key )
		ended++
	}
	return
}

// passed is the visits at a place that are not written down yet, without those
// still coming closer.
func ( learned *traffic ) passed( at trafficZone ) ( visits []models.Visit ) {
	learned.lock.Lock()
	defer learned.lock.Unlock()
	for key , current := range learned.passing {
		if key.trafficZone == at && current.visit.At.Before( current.lastFix.Truncate( time.Second ) ) { visits = append( visits , current.visit ) }
	}
	for key , record := range learned.unsaved[ at.scope ] {
		if key.trafficZone == at { visits = append( visits , record.Visits... ) }
	}
	return
}

func ( learned *traffic ) due( scope string , now time.Time ) ( result bool ) {
	result = now.Sub( learned.saved[ scope ] ) >= trafficEvery
	return
}

// taken is what there is to write for a scope, which is then forgotten here.
func ( learned *traffic ) taken( scope string , now time.Time ) ( hours []*models.TrafficHour ) {
	learned.lock.Lock()
	defer learned.lock.Unlock()
	learned.saved[ scope ] = now
	for _ , record := range learned.unsaved[ scope ] { hours = append( hours , record ) }
	delete( learned.unsaved , scope )
	for at , when := range learned.looked {
		if now.Sub( when ) > leftAfter { delete( learned.looked , at ) }
	}
	return
}

func ( engine *Engine ) saveTraffic( scope string , store *db.Store , now time.Time ) ( err error ) {
	ended := engine.traffic.end( scope , false , now )
	if err = models.SaveTraffic( store , engine.traffic.taken( scope , now ) ); err != nil { return }
	if ended > 0 && engine.Tell != nil { engine.Tell( scope , "zone_traffic" ) }
	return
}

// keepTraffic writes everything down as the server stops, visits that are not
// over included.
func ( engine *Engine ) keepTraffic( now time.Time ) {
	scopes := map[ string ]bool{}
	for key := range engine.traffic.passing { scopes[ key.scope ] = true }
	for scope := range engine.traffic.unsaved { scopes[ scope ] = true }
	for scope := range scopes {
		store , release , err := engine.manager.Acquire( scope )
		if err == nil {
			engine.traffic.end( scope , true , now )
			err = models.SaveTraffic( store , engine.traffic.taken( scope , now ) )
			release()
		}
		if err != nil { log.Printf( "[flyover] %s: what flew near was not kept: %v" , scope , err ) }
	}
}
