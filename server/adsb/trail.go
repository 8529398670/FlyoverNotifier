package adsb

import (
	math "math"
	slices "slices"
	time "time"

	geo "flyovernotifier/server/geo"
)

const (
	// A heard position is kept once the aircraft has turned this far since the
	// last one kept, or this long after it: a straight stretch needs no more.
	trailTurnDeg = 3
	trailEvery   = time.Minute
	// trailMost bounds what one aircraft takes. The oldest go first.
	trailMost = 360
	// trailApart is how far apart in time the positions of two sources have to
	// be to go in one line: their clocks differ a little, and closer ones
	// could run backward.
	trailApart = 10 * time.Second
)

// Fix is where an aircraft was at a moment.
type Fix struct {
	geo.Point
	At time.Time
}

// Heard is a Fix with the height there.
type Heard struct {
	Fix
	AltitudeFt  float64
	HasAltitude bool
}

// heard is a position kept from a source's reports, with the heading there.
type heard struct {
	Fix
	track        float64
	source       string
	altitude_ft  float64
	has_altitude bool
}

// Flown is where an aircraft has been on its present flight, oldest first and
// without where it is now, and where that flight was first seen. It is
// OpenSky's track, when there is one and the person wants that source, and
// after it what the feed has heard itself from the sources they admit. The
// second part is all there is when nothing else is known. tookOff is whether
// something first seen there was taking off: when OpenSky's was not, adsb.lol
// is asked too, and its trace is used if it goes back further.
func ( feed *Feed ) Flown( aircraft *Aircraft , choice Choice , tookOff func( Departure ) bool ) ( first Departure , seen bool , trail []Fix ) {
	if aircraft.OnGround { return }
	own := feed.heardOf( aircraft.Hex , choice )
	since := aircraft.SeenAt
	if len( own ) > 0 { since = own[ 0 ].At }
	if choice.Admits( SourceOpenSky ) {
		var path []Fix
		first , path , seen = feed.Departure( aircraft , since )
		trail = slices.Clone( path )
	}
	source := SourceOpenSky
	if choice.Admits( SourceADSBLol ) && ( seen == false || tookOff( first ) == false ) {
		if earlier , path , traced := feed.Traced( aircraft , since ); traced && ( seen == false || earlier.At.Before( first.At ) ) {
			first , seen , source , trail = earlier , true , SourceADSBLol , slices.Clone( path )
		}
	}
	trail = joined( trail , source , own )
	trail = slices.DeleteFunc( trail , func( each Fix ) bool { return each.At.Before( aircraft.SeenAt ) == false } )
	return
}

// joined is a source's track followed by what was heard after it ended.
func joined( track []Fix , source string , own []heard ) ( trail []Fix ) {
	trail = track
	for _ , each := range own {
		if len( trail ) > 0 {
			gap := each.At.Sub( trail[ len( trail ) - 1 ].At )
			if gap <= 0 || ( each.source != source && gap < trailApart ) { continue }
		}
		trail , source = append( trail , each.Fix ) , each.source
	}
	return
}

// heardOf is what is kept about one aircraft, from the admitted sources.
func ( feed *Feed ) heardOf( hex string , choice Choice ) ( result []heard ) {
	feed.lock.Lock()
	defer feed.lock.Unlock()
	for _ , source := range Sources {
		if choice.Admits( source.Name ) { result = append( result , feed.trails[ fixID{ hex , source.Name } ]... ) }
	}
	slices.SortStableFunc( result , func( a heard , b heard ) int { return a.At.Compare( b.At ) } )
	return
}

// Heard is the positions kept of one aircraft since a moment, from the admitted
// sources, oldest first.
func ( feed *Feed ) Heard( hex string , choice Choice , since time.Time ) ( result []Heard ) {
	for _ , each := range feed.heardOf( hex , choice ) {
		if each.At.Before( since ) == false { result = append( result , Heard{ each.Fix , each.altitude_ft , each.has_altitude } ) }
	}
	return
}

// keepTrail adds a fresh report to what is kept. feed.lock is held.
func ( feed *Feed ) keepTrail( fresh *Aircraft ) {
	id := fixID{ fresh.Hex , fresh.Source }
	if fresh.OnGround {
		delete( feed.trails , id )
		return
	}
	kept := feed.trails[ id ]
	if len( kept ) > 0 {
		last := kept[ len( kept ) - 1 ]
		turned := fresh.HasVector && math.Abs( geo.Turn( last.track , fresh.TrackDeg ) ) >= trailTurnDeg
		if turned == false && fresh.SeenAt.Sub( last.At ) < trailEvery { return }
	}
	if len( kept ) >= trailMost { kept = slices.Delete( kept , 0 , 1 ) }
	feed.trails[ id ] = append( kept , heard{ Fix{ geo.Point{ Lat: fresh.Lat , Lon: fresh.Lon } , fresh.SeenAt } , fresh.TrackDeg , fresh.Source , fresh.AltitudeFt , fresh.HasAltitude } )
}
