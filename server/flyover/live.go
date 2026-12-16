package flyover

import (
	sync "sync"
	time "time"

	geo "flyovernotifier/server/geo"
)

// LiveFor is how long a position stands after it was sent. A phone that stops
// sending pauses the zones that follow it, rather than leaving them behind.
const LiveFor = 10 * time.Minute

// Spot is where someone was at a moment.
type Spot struct {
	geo.Point
	// ElevationFt is the phone's own height, when it gave one.
	ElevationFt    float64
	HasElevation   bool
	At             time.Time
}

type person struct {
	scope   string
	user_id uint64
}

// Live is each person's latest position, in memory only: nothing is written
// down, and a restart forgets it all.
type Live struct {
	lock  sync.Mutex
	spots map[ person ]Spot
}

func NewLive() ( live *Live ) {
	live = &Live{ spots: map[ person ]Spot{} }
	return
}

func ( live *Live ) Set( scope string , user_id uint64 , spot Spot ) {
	live.lock.Lock()
	defer live.lock.Unlock()
	live.spots[ person{ scope , user_id } ] = spot
}

func ( live *Live ) Forget( scope string , user_id uint64 ) {
	live.lock.Lock()
	defer live.lock.Unlock()
	delete( live.spots , person{ scope , user_id } )
}

// Get is the person's position while it is fresh.
func ( live *Live ) Get( scope string , user_id uint64 ) ( spot Spot , ok bool ) {
	live.lock.Lock()
	defer live.lock.Unlock()
	key := person{ scope , user_id }
	spot , ok = live.spots[ key ]
	if ok && time.Since( spot.At ) > LiveFor {
		delete( live.spots , key )
		spot , ok = Spot{} , false
	}
	return
}

// People is everyone in a scope whose position is fresh.
func ( live *Live ) People( scope string ) ( user_ids []uint64 ) {
	live.lock.Lock()
	defer live.lock.Unlock()
	for key , spot := range live.spots {
		if key.scope == scope && time.Since( spot.At ) <= LiveFor { user_ids = append( user_ids , key.user_id ) }
	}
	return
}
