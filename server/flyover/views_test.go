package flyover

import (
	math "math"
	rand "math/rand"
	testing "testing"

	adsb "flyovernotifier/server/adsb"
	geo "flyovernotifier/server/geo"
)

// Anywhere on a map that is wholly asked about is inside one of its circles.
func TestEveryPartOfAMapIsAskedAbout( t *testing.T ) {
	for name , box := range map[ string ]Box{
		"a town":       { South: 42.3 , West: -71.2 , North: 42.4 , East: -71.0 },
		"a state":      { South: 40 , West: -75 , North: 44 , East: -69 },
		"a country":    { South: 43 , West: -4 , North: 50 , East: 8 },
		"the equator":  { South: -5 , West: 30 , North: 6 , East: 42 },
		"the far side": { South: -20 , West: 176 , North: -14 , East: -176 },
		"a tall strip": { South: 50 , West: 0 , North: 70 , East: 1 },
	} {
		areas , whole := box.Areas()
		if whole == false { t.Fatalf( "%s: %d areas are not the whole" , name , len( areas ) ) }
		for range 2000 {
			spot := geo.Point{ Lat: box.South + rand.Float64() * ( box.North - box.South ) , Lon: geo.Normalize( box.West + rand.Float64() * box.width() + 180 ) - 180 }
			if box.Holds( spot ) == false { t.Fatalf( "%s: %v is not in its own box" , name , spot ) }
			least := math.Inf( 1 )
			for _ , area := range areas {
				if area.RadiusNm > adsb.MaxRadiusNm { t.Fatalf( "%s: %v is too large" , name , area ) }
				least = math.Min( least , geo.Distance( spot , geo.Point{ Lat: area.Lat , Lon: area.Lon } ) / geo.MetersPerNm - float64( area.RadiusNm ) )
			}
			if least > 0 { t.Fatalf( "%s: %v is %.0f NM outside every circle of %v" , name , spot , least , areas ) }
		}
	}
	if areas , _ := ( Box{ South: 42.3 , West: -71.2 , North: 42.4 , East: -71.0 } ).Areas(); len( areas ) != 1 { t.Fatalf( "%v" , areas ) }
}

func TestAMapOfTheWorldAsksOnlyAboutItsMiddle( t *testing.T ) {
	areas , whole := Box{ South: -80 , West: -180 , North: 80 , East: 180 }.Areas()
	if whole || len( areas ) != viewAreasMost { t.Fatalf( "%v %d" , whole , len( areas ) ) }
	if away := geo.Distance( geo.Point{} , geo.Point{ Lat: areas[ 0 ].Lat , Lon: areas[ 0 ].Lon } ); away > 400 * geo.MetersPerNm { t.Fatalf( "the first is %.0f km from the middle" , away / 1000 ) }
}

func TestAPersonsLatestMapsAreKept( t *testing.T ) {
	views := NewViews()
	area := func( lat float64 ) []adsb.Area { return []adsb.Area{ { Lat: lat , RadiusNm: 10 } } }
	for index , id := range []string{ "a" , "b" , "c" , "d" , "d" } { views.Look( "one" , 1 , id , area( float64( index ) ) ) }
	open := views.Of( "one" )[ 1 ]
	if len( open ) != viewsEach || open[ 2 ][ 0 ].Lat != 4 || open[ 0 ][ 0 ].Lat != 1 { t.Fatalf( "%v" , open ) }
	if len( views.Of( "two" ) ) != 0 { t.Fatal( "another instance sees them" ) }
	select {
	case <-views.wake:
	default:
		t.Fatal( "nobody was told" )
	}
	views.Look( "one" , 1 , "d" , area( 4 ) )
	select {
	case <-views.wake:
		t.Fatal( "told about a map that did not move" )
	default:
	}
}
