package flyover

import (
	testing "testing"

	adsb "flyovernotifier/server/adsb"
)

// The maps others watch count apart from the ones a person has open: a visitor
// never takes the place of one of the owner's own.
func TestSharedMapsCountApartFromOpenOnes( t *testing.T ) {
	views := NewViews()
	area := func( lat float64 ) []adsb.Area { return []adsb.Area{ { Lat: lat , RadiusNm: 10 } } }
	// lats is the first latitude of each map one person has open, as a set.
	lats := func( scope string , user_id uint64 ) ( found map[ float64 ]bool , count int ) {
		found = map[ float64 ]bool{}
		for _ , open := range views.Of( scope )[ user_id ] {
			found[ open[ 0 ].Lat ] = true
			count++
		}
		return
	}

	for index , id := range []string{ "a" , "b" , "c" } { views.Look( "one" , 1 , id , area( float64( index + 1 ) ) ) }
	// Many visitors of one shared map are one look.
	for range 50 { views.LookShared( "one" , 1 , "m1" , area( 100 ) ) }
	if found , count := lats( "one" , 1 ); count != viewsEach + 1 || found[ 100 ] == false { t.Fatalf( "%v %d" , found , count ) }
	// Not one of the three the owner has open was pushed out.
	if found , _ := lats( "one" , 1 ); found[ 1 ] == false || found[ 2 ] == false || found[ 3 ] == false { t.Fatalf( "%v" , found ) }

	// A shared map that moved is still one look, at its new place.
	views.LookShared( "one" , 1 , "m1" , area( 101 ) )
	if found , count := lats( "one" , 1 ); count != viewsEach + 1 || found[ 101 ] == false || found[ 100 ] { t.Fatalf( "%v %d" , found , count ) }

	// More than sharedEach of them keeps the latest, and still none of the owner's.
	for index := 2; index <= 8; index++ { views.LookShared( "one" , 1 , "m" + string( rune( '0' + index ) ) , area( float64( 100 + index ) ) ) }
	found , count := lats( "one" , 1 )
	if count != viewsEach + sharedEach { t.Fatalf( "%v %d" , found , count ) }
	for _ , lat := range []float64{ 1 , 2 , 3 , 104 , 105 , 106 , 107 , 108 } {
		if found[ lat ] == false { t.Errorf( "%v is gone from %v" , lat , found ) }
	}
	if found[ 101 ] || found[ 102 ] || found[ 103 ] { t.Errorf( "an older shared map is kept: %v" , found ) }

	// Opening more of their own pushes out their own, and not the shared ones.
	views.Look( "one" , 1 , "d" , area( 4 ) )
	found , count = lats( "one" , 1 )
	if count != viewsEach + sharedEach || found[ 1 ] || found[ 4 ] == false || found[ 108 ] == false { t.Fatalf( "%v %d" , found , count ) }

	// Of merges both, per person and per instance.
	views.LookShared( "one" , 2 , "x" , area( 200 ) )
	views.LookShared( "two" , 1 , "y" , area( 300 ) )
	if mine := views.Of( "one" ); len( mine ) != 2 || len( mine[ 2 ] ) != 1 || mine[ 2 ][ 0 ][ 0 ].Lat != 200 { t.Fatalf( "%v" , mine ) }
	if other := views.Of( "two" ); len( other ) != 1 || len( other[ 1 ] ) != 1 || other[ 1 ][ 0 ][ 0 ].Lat != 300 { t.Fatalf( "%v" , other ) }
	if len( views.Of( "three" ) ) != 0 { t.Fatal( "another instance sees them" ) }

	// A look at a shared map that did not move wakes nobody, one at a new place does.
	for len( views.wake ) > 0 { <-views.wake }
	views.LookShared( "one" , 2 , "x" , area( 200 ) )
	select {
	case <-views.wake:
		t.Fatal( "told about a shared map that did not move" )
	default:
	}
	views.LookShared( "one" , 2 , "z" , area( 201 ) )
	select {
	case <-views.wake:
	default:
		t.Fatal( "nobody was told of a new shared map" )
	}
}
