package flyover

import (
	math "math"
	slices "slices"
	sort "sort"
	sync "sync"
	time "time"

	adsb "flyovernotifier/server/adsb"
	geo "flyovernotifier/server/geo"
)

const (
	// viewFor is how long after its last question a map still counts as
	// being looked at. An open one asks every few seconds.
	viewFor = 20 * time.Second
	// viewsEach is how many maps one person can have open and all fed. The
	// one that asked longest ago gives way.
	viewsEach = 3
	// sharedEach is the same for the maps of one person that others watch.
	sharedEach = 5
	// viewAreasMost bounds what one map costs. Further out than that covers,
	// only the middle is asked about.
	viewAreasMost = 9
	// viewReachNm is the largest circle asked about for a map, leaving room
	// for adsb's rounding.
	viewReachNm = adsb.MaxRadiusNm - 10
)

// Box is the part of the world a map shows. West is more than East when it
// crosses the 180th meridian.
type Box struct {
	South float64
	West  float64
	North float64
	East  float64
}

func ( box Box ) Valid() ( ok bool ) {
	ok = geo.Point{ Lat: box.South , Lon: box.West }.Valid() && geo.Point{ Lat: box.North , Lon: box.East }.Valid() && box.South < box.North && box.West != box.East
	return
}

// width is the degrees of longitude across.
func ( box Box ) width() ( degrees float64 ) {
	degrees = box.East - box.West
	if degrees < 0 { degrees += 360 }
	return
}

func ( box Box ) Middle() ( point geo.Point ) {
	point = geo.Point{ Lat: ( box.South + box.North ) / 2 , Lon: geo.Normalize( box.West + box.width() / 2 + 180 ) - 180 }
	return
}

// Holds is whether a point is in the box.
func ( box Box ) Holds( point geo.Point ) ( result bool ) {
	result = point.Lat >= box.South && point.Lat <= box.North && geo.Normalize( point.Lon - box.West ) <= box.width()
	return
}

// Areas covers the box with circles, the one nearest the middle first. whole
// is false when it would take too many, and only the middle ones are given.
func ( box Box ) Areas() ( areas []adsb.Area , whole bool ) {
	// The widest the box gets on the ground is at its edge nearest the equator.
	widest := 0.0
	if box.South > 0 { widest = box.South }
	if box.North < 0 { widest = box.North }
	tall := ( box.North - box.South ) * 60
	wide := box.width() * 60 * math.Cos( widest * math.Pi / 180 )
	rows , columns := 1 , 1
	for math.Hypot( tall / float64( rows ) , wide / float64( columns ) ) / 2 > viewReachNm {
		if tall / float64( rows ) > wide / float64( columns ) { rows++ } else { columns++ }
	}
	high , across := ( box.North - box.South ) / float64( rows ) , box.width() / float64( columns )
	for row := 0; row < rows; row++ {
		for column := 0; column < columns; column++ {
			cell := Box{ South: box.South + high * float64( row ) , North: box.South + high * float64( row + 1 ) }
			cell.West = geo.Normalize( box.West + across * float64( column ) + 180 ) - 180
			cell.East = geo.Normalize( cell.West + across + 180 ) - 180
			middle := cell.Middle()
			if columns == 1 { middle.Lon = box.Middle().Lon }
			reach := 0.0
			for _ , lat := range []float64{ cell.South , cell.North } {
				// Measured to the side, so a cell wider than half the world
				// is not measured the short way round.
				side := across / 2 * 60 * math.Cos( lat * math.Pi / 180 )
				reach = math.Max( reach , math.Hypot( high / 2 * 60 , side ) )
			}
			areas = append( areas , adsb.Area{ Lat: middle.Lat , Lon: middle.Lon , RadiusNm: int( math.Min( math.Ceil( reach ) + 1 , viewReachNm + 2 ) ) } )
		}
	}
	middle := box.Middle()
	away := func( area adsb.Area ) ( meters float64 ) { meters = geo.Distance( middle , geo.Point{ Lat: area.Lat , Lon: area.Lon } ); return }
	sort.SliceStable( areas , func( i int , j int ) bool { return away( areas[ i ] ) < away( areas[ j ] ) } )
	whole = len( areas ) <= viewAreasMost
	if whole == false { areas = areas[ :viewAreasMost ] }
	return
}

type view struct {
	id    string
	areas []adsb.Area
	at    time.Time
}

// Views is the maps people have open now, in memory only, like Live.
type Views struct {
	lock  sync.Mutex
	views map[ person ][]view
	// shared is the maps of each person that others are watching. They count
	// apart, so that no visitor takes the place of a map the person has open.
	shared map[ person ][]view
	// wake is told when someone looks somewhere new.
	wake chan struct{}
}

func NewViews() ( views *Views ) {
	views = &Views{ views: map[ person ][]view{} , shared: map[ person ][]view{} , wake: make( chan struct{} , 1 ) }
	return
}

// Look notes that a person has a map open on these areas. id tells their open
// maps apart.
func ( views *Views ) Look( scope string , user_id uint64 , id string , areas []adsb.Area ) {
	views.look( views.views , viewsEach , person{ scope , user_id } , id , areas )
}

// LookShared notes that someone has a map open that this person shared.
func ( views *Views ) LookShared( scope string , user_id uint64 , map_id string , areas []adsb.Area ) {
	views.look( views.shared , sharedEach , person{ scope , user_id } , map_id , areas )
}

func ( views *Views ) look( open map[ person ][]view , most int , key person , id string , areas []adsb.Area ) {
	views.lock.Lock()
	defer views.lock.Unlock()
	moved , kept := true , []view{}
	for _ , each := range open[ key ] {
		if each.id == id {
			moved = slices.Equal( each.areas , areas ) == false
			continue
		}
		if time.Since( each.at ) <= viewFor { kept = append( kept , each ) }
	}
	kept = append( kept , view{ id , areas , time.Now() } )
	if len( kept ) > most { kept = kept[ len( kept ) - most: ] }
	open[ key ] = kept
	if moved == false { return }
	select {
	case views.wake <- struct{}{}:
	default:
	}
}

// Of is each person in a scope with a map open, and what their maps show, one
// list a map.
func ( views *Views ) Of( scope string ) ( result map[ uint64 ][][]adsb.Area ) {
	views.lock.Lock()
	defer views.lock.Unlock()
	result = map[ uint64 ][][]adsb.Area{}
	for _ , pool := range []map[ person ][]view{ views.views , views.shared } {
		for key , open := range pool {
			if key.scope != scope { continue }
			open = slices.DeleteFunc( open , func( each view ) bool { return time.Since( each.at ) > viewFor } )
			if len( open ) == 0 {
				delete( pool , key )
				continue
			}
			pool[ key ] = open
			for _ , each := range open { result[ key.user_id ] = append( result[ key.user_id ] , each.areas ) }
		}
	}
	return
}
