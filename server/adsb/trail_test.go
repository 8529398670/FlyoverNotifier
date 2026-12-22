package adsb

import (
	testing "testing"
	time "time"
)

func never( Departure ) ( result bool ) { return }

func TestATrailKeepsTheTurnsAndEndsOnTheGround( t *testing.T ) {
	feed , _ , _ := testFeed( t )
	start := time.Now().Add( -time.Minute )
	choice := Choice{}
	source := ""
	for _ , each := range Sources {
		if each.Name != SourceOpenSky && choice.Admits( each.Name ) { source = each.Name }
	}
	report := func( seconds int , track float64 , ground bool ) ( aircraft *Aircraft ) {
		aircraft = &Aircraft{ Hex: "~abc123" , Source: source , Lat: 41 , Lon: -96 + float64( seconds ) / 100 , TrackDeg: track , HasVector: true , OnGround: ground , SeenAt: start.Add( time.Duration( seconds ) * time.Second ) }
		feed.lock.Lock()
		feed.keepTrail( aircraft )
		feed.lock.Unlock()
		return
	}
	report( 0 , 90 , false )
	report( 5 , 90 , false )
	report( 10 , 100 , false )
	last := report( 15 , 101 , false )
	_ , _ , trail := feed.Flown( last , choice , never )
	if len( trail ) != 2 || trail[ 1 ].At != start.Add( 10 * time.Second ) { t.Fatalf( "%+v" , trail ) }

	report( 20 , 101 , true )
	next := report( 25 , 101 , false )
	if _ , _ , trail = feed.Flown( next , choice , never ); len( trail ) != 0 { t.Fatalf( "the last flight is still there: %+v" , trail ) }
}

func TestATrailGoesOnWhereTheTrackEnds( t *testing.T ) {
	at := func( seconds int64 ) ( fix Fix ) { fix.At = time.Unix( seconds , 0 ); return }
	track := []Fix{ at( 100 ) , at( 200 ) }
	own := []heard{ { Fix: at( 150 ) , source: "a" } , { Fix: at( 205 ) , source: "a" } , { Fix: at( 215 ) , source: "a" } , { Fix: at( 218 ) , source: "b" } , { Fix: at( 220 ) , source: "a" } }
	seconds := []int64{}
	for _ , fix := range joined( track , SourceOpenSky , own ) { seconds = append( seconds , fix.At.Unix() ) }
	want := []int64{ 100 , 200 , 215 , 220 }
	if len( seconds ) != len( want ) { t.Fatalf( "%v" , seconds ) }
	for index := range want {
		if seconds[ index ] != want[ index ] { t.Fatalf( "%v" , seconds ) }
	}
}

func TestAnOldTrackIsAskedForAgainOnlyAfterAGap( t *testing.T ) {
	feed , _ , fake := testFeed( t )
	plane := &Aircraft{ Hex: "abc123" , Flight: "ENY3747" }
	now := time.Now()
	asked := now.Add( -2 * trackStale )
	feed.tracks.known[ departureID{ plane.Hex , plane.Flight } ] = departureAnswer{ path: []Fix{ { At: asked } } , found: true , asked: asked , until: now.Add( time.Hour ) }
	feed.Departure( plane , asked.Add( -time.Minute ) )
	if fake.count( "opensky:" ) != 0 { t.Fatalf( "the feed heard the rest itself: %v" , fake.asked ) }
	_ , path , found := feed.Departure( plane , now )
	if fake.count( "opensky:" ) != 1 { t.Fatalf( "%v" , fake.asked ) }
	if found == false || len( path ) != 1 { t.Fatal( "an answer with nothing in it replaced the track" ) }
}
