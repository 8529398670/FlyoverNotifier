package flyover

import (
	sync "sync"
	time "time"

	geo "flyovernotifier/server/geo"
	models "flyovernotifier/server/models"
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

// Live is the latest position of each of a person's devices, in memory only:
// nothing is written down, and a restart forgets it all. A position that came
// without a device has the device "".
type Live struct {
	lock  sync.Mutex
	spots map[ person ]map[ string ]Spot
}

func NewLive() ( live *Live ) {
	live = &Live{ spots: map[ person ]map[ string ]Spot{} }
	return
}

// devicesMost is how many of one person's devices are remembered at once.
const devicesMost = 50

func ( live *Live ) Set( scope string , user_id uint64 , device string , spot Spot ) {
	live.lock.Lock()
	defer live.lock.Unlock()
	spots := live.fresh( person{ scope , user_id } )
	if spots == nil {
		spots = map[ string ]Spot{}
		live.spots[ person{ scope , user_id } ] = spots
	}
	if _ , known := spots[ device ]; known == false && len( spots ) >= devicesMost {
		oldest , first := "" , true
		for each , other := range spots {
			if first || other.At.Before( spots[ oldest ].At ) { oldest , first = each , false }
		}
		delete( spots , oldest )
	}
	spots[ device ] = spot
}

// Forget drops one device's position.
func ( live *Live ) Forget( scope string , user_id uint64 , device string ) {
	live.lock.Lock()
	defer live.lock.Unlock()
	delete( live.spots[ person{ scope , user_id } ] , device )
}

// ForgetAll drops the positions of all the person's devices.
func ( live *Live ) ForgetAll( scope string , user_id uint64 ) {
	live.lock.Lock()
	defer live.lock.Unlock()
	delete( live.spots , person{ scope , user_id } )
}

// fresh is the person's devices without the positions that are too old. The
// lock is held.
func ( live *Live ) fresh( key person ) ( spots map[ string ]Spot ) {
	spots = live.spots[ key ]
	for device , spot := range spots {
		if time.Since( spot.At ) > LiveFor { delete( spots , device ) }
	}
	if len( spots ) == 0 {
		delete( live.spots , key )
		spots = nil
	}
	return
}

// Get is the person's position while it is fresh: the newest of their devices'.
func ( live *Live ) Get( scope string , user_id uint64 ) ( spot Spot , ok bool ) {
	live.lock.Lock()
	defer live.lock.Unlock()
	for _ , each := range live.fresh( person{ scope , user_id } ) {
		if ok == false || each.At.After( spot.At ) { spot , ok = each , true }
	}
	return
}

// For is the position a zone that follows goes around: its own device's, or
// the person's newest for a zone with no device.
func ( live *Live ) For( scope string , zone *models.Zone ) ( spot Spot , ok bool ) {
	if zone.DeviceID == "" {
		spot , ok = live.Get( scope , zone.UserID )
		return
	}
	live.lock.Lock()
	defer live.lock.Unlock()
	spot , ok = live.fresh( person{ scope , zone.UserID } )[ zone.DeviceID ]
	return
}

// People is everyone in a scope whose position is fresh.
func ( live *Live ) People( scope string ) ( user_ids []uint64 ) {
	live.lock.Lock()
	defer live.lock.Unlock()
	for key := range live.spots {
		if key.scope == scope && live.fresh( key ) != nil { user_ids = append( user_ids , key.user_id ) }
	}
	return
}
