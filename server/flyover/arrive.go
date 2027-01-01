package flyover

import (
	math "math"
	sync "sync"
	time "time"

	geo "flyovernotifier/server/geo"
	models "flyovernotifier/server/models"
)

const (
	// roughM is how unsure a position can be and still say where someone is.
	roughM = 200
	// leftM is how far outside a zone someone has left it, at the least, so
	// that a position that wanders does not end it.
	leftM = 50
)

// stay is what is remembered of one device's way around the zones that wait
// for someone to get there. Zones are told apart by stayKey.
type stay struct {
	at time.Time
	// since is when it came near the middle of each zone it is near now.
	since map[ string ]time.Time
	// known is the zones it reached and has not left. One of those does not
	// switch over again by itself.
	known map[ string ]bool
}

// stayKey is a zone, until what counts as being there changes.
func stayKey( zone *models.Zone ) ( key string ) {
	key = zone.ID + " " + zone.ThereSetAt.Format( time.RFC3339Nano )
	return
}

// Arrivals works out when a device gets to a zone and when it leaves. What it
// remembers is in memory only, for as long as a position is (LiveFor). It
// holds no positions.
type Arrivals struct {
	lock  sync.Mutex
	stays map[ person ]map[ string ]*stay
}

func NewArrivals() ( arrivals *Arrivals ) {
	arrivals = &Arrivals{ stays: map[ person ]map[ string ]*stay{} }
	return
}

// Move is what a position changes about where a device is.
type Move struct {
	// At is the zone it is at now, nil for none, and Arrived whether it only
	// just got there.
	At      *models.Zone
	Arrived bool
	// Changed is whether anything has to be written down.
	Changed bool
	// silent is the other devices that have not been heard from lately.
	silent func( device string ) bool
}

// Silent is whether another device has said nothing lately. Someone who is
// seen elsewhere has taken it with them, or lost it.
func ( move *Move ) Silent( device string ) ( result bool ) {
	result = move.silent != nil && move.silent( device )
	return
}

// Look takes a device's position. zones is all of the person's own, and
// accuracy_m how far off the position may be, 0 when that is not known.
func ( arrivals *Arrivals ) Look( scope string , user_id uint64 , device string , spot geo.Point , accuracy_m float64 , zones []*models.Zone , now time.Time ) ( move Move ) {
	if accuracy_m > roughM {
		// It says nothing, so they are where they were.
		for _ , zone := range zones {
			if zone.WhenOr() == models.WhenThere && zone.HasArrived( device ) { move.At = zone }
		}
		return
	}
	arrivals.lock.Lock()
	defer arrivals.lock.Unlock()
	key := person{ scope , user_id }
	arrivals.forget( now )
	devices := arrivals.stays[ key ]
	if devices == nil {
		devices = map[ string ]*stay{}
		arrivals.stays[ key ] = devices
	}
	mine := devices[ device ]
	fresh := mine == nil
	if fresh {
		if len( devices ) >= devicesMost { clear( devices ) }
		mine = &stay{ since: map[ string ]time.Time{} , known: map[ string ]bool{} }
		devices[ device ] = mine
	}
	mine.at = now
	heard := map[ string ]bool{}
	for each := range devices { heard[ each ] = true }
	move.silent = func( device string ) bool { return heard[ device ] == false }

	margin := math.Max( leftM , accuracy_m )
	reached := []*models.Zone{}
	away := map[ string ]float64{}
	waiting := map[ string ]bool{}
	for _ , zone := range zones {
		if zone.WhenOr() != models.WhenThere { continue }
		wanted , ok := WantedFor( zone , Spot{} , false )
		if ok == false { continue }
		id := stayKey( zone )
		waiting[ id ] = true
		flat := wanted.Shape.Plane.Flatten( spot )
		outside , middle := wanted.Shape.Distance( flat ) , math.Hypot( flat.X , flat.Y )
		arrive := zone.ThereOn == models.ThereArrive
		near := outside == 0
		if arrive { near = middle <= zone.ThereDistanceOr() }
		if near == false { delete( mine.since , id ) }
		if outside > margin && ( arrive == false || middle > zone.ThereDistanceOr() + margin ) {
			delete( mine.known , id )
			for _ , each := range zone.Arrivals {
				if each.DeviceID == device || move.Silent( each.DeviceID ) { move.Changed = true }
			}
			continue
		}
		if zone.HasArrived( device ) {
			mine.known[ id ] = true
			// Two at once is never written, but the nearer would be the one.
			if move.At == nil || middle < away[ move.At.ID ] { move.At = zone }
			away[ zone.ID ] = middle
		}
		if near == false || zone.Enabled == false { continue }
		if _ , has := mine.since[ id ]; has == false { mine.since[ id ] = now }
		if arrive && now.Sub( mine.since[ id ] ) < time.Duration( zone.ThereSeconds ) * time.Second { continue }
		if mine.known[ id ] { continue }
		mine.known[ id ] = true
		away[ zone.ID ] = middle
		reached = append( reached , zone )
	}
	for id := range mine.known {
		if waiting[ id ] == false { delete( mine.known , id ) }
	}
	for id := range mine.since {
		if waiting[ id ] == false { delete( mine.since , id ) }
	}
	// Already somewhere when the page was opened: the zones around it were
	// reached before, not now.
	if fresh && move.At != nil {
		for id := range mine.since { mine.known[ id ] = true }
		return
	}
	if len( reached ) == 0 { return }
	nearest := reached[ 0 ]
	for _ , zone := range reached {
		if away[ zone.ID ] < away[ nearest.ID ] { nearest = zone }
	}
	move.At , move.Arrived , move.Changed = nearest , true , true
	return
}

// forget drops the devices that have been silent. The lock is held.
func ( arrivals *Arrivals ) forget( now time.Time ) {
	for key , devices := range arrivals.stays {
		for device , each := range devices {
			if now.Sub( each.at ) > LiveFor { delete( devices , device ) }
		}
		if len( devices ) == 0 { delete( arrivals.stays , key ) }
	}
}
