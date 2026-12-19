package adsb

import (
	testing "testing"
	time "time"
)

var paris = Area{ Lat: 48.85 , Lon: 2.35 , RadiusNm: 100 }

// turns runs a main source's turns for that long and counts them by area.
func turns( feed *Feed , length time.Duration ) ( count map[ Area ]int ) {
	count = map[ Area ]int{}
	source := FindSource( SourceADSBFi )
	state := feed.lanes[ laneID{ SourceADSBFi , ServerHolder } ]
	start := time.Now()
	for at := time.Duration( 0 ); at < length; at += tick {
		area , due := feed.next( source , state , start.Add( at ) )
		if due == false { continue }
		feed.begin( source , state , area , start.Add( at ) )
		state.busy = false
		count[ area ]++
	}
	return
}

func TestWhatAMapShowsIsAskedAbout( t *testing.T ) {
	feed , _ , fake := testFeed( t )
	feed.Watch( []Asker{ { Views: [][]Area{ { paris } } } } )
	if feed.Waiting( []Area{ paris } , Choice{} ) == false { t.Fatal( "answered before it was asked" ) }
	feed.step( time.Now() )
	feed.done.Wait()
	if fake.count( "fi:" ) != 1 { t.Fatalf( "%v" , fake.asked ) }
	if feed.Waiting( []Area{ paris } , Choice{} ) { t.Fatal( "still waiting after an answer" ) }
	feed.Watch( nil )
	feed.step( time.Now().Add( time.Minute ) )
	feed.done.Wait()
	if fake.count( "fi:" ) != 1 { t.Fatal( "asked about a closed map" ) }
}

// A wide map has many areas, and a zone is still asked about as often as ever.
func TestAWideMapDoesNotHoldUpAZone( t *testing.T ) {
	feed , _ , _ := testFeed( t )
	wide := []Area{}
	for column := 0; column < 9; column++ { wide = append( wide , Area{ Lat: 0 , Lon: float64( column * 8 ) , RadiusNm: 240 } ) }
	feed.Watch( []Asker{ { Areas: []Area{ boston } , Views: [][]Area{ wide } } } )
	count := turns( feed , 10 * time.Minute )
	if len( count ) != 10 { t.Fatalf( "%d areas were asked about" , len( count ) ) }
	for area , times := range count {
		if area == coarse( boston ) && times < 50 { t.Fatalf( "the zone was asked about %d times in 10 minutes" , times ) }
		if times < 10 { t.Fatalf( "%v was asked about %d times" , area , times ) }
	}
}

// More zones than there are turns for, and a map still gets some.
func TestManyZonesLeaveAMapATurn( t *testing.T ) {
	feed , _ , _ := testFeed( t )
	zones := []Area{}
	for column := 0; column < 12; column++ { zones = append( zones , Area{ Lat: 0 , Lon: float64( column * 8 ) , RadiusNm: 200 } ) }
	feed.Watch( []Asker{ { Areas: zones , Views: [][]Area{ { paris } } } } )
	count := turns( feed , 10 * time.Minute )
	if count[ coarse( paris ) ] < 60 { t.Fatalf( "%d turns" , count[ coarse( paris ) ] ) }
	for _ , zone := range zones {
		if count[ coarse( zone ) ] < 15 { t.Fatalf( "a zone had %d turns" , count[ coarse( zone ) ] ) }
	}
}

func TestAReserveSourceIsAskedOnlyAboutTheMiddleOfAMap( t *testing.T ) {
	feed , _ , _ := testFeed( t )
	feed.Watch( []Asker{ { Views: [][]Area{ { paris , denver } } } } )
	if state := feed.lanes[ laneID{ SourceADSBLol , ServerHolder } ]; len( state.views ) != 1 || state.views[ 0 ] != coarse( paris ) { t.Fatalf( "%v" , state.views ) }
	if state := feed.lanes[ laneID{ SourceADSBFi , ServerHolder } ]; len( state.views ) != 2 { t.Fatalf( "%v" , state.views ) }
}

// Someone who scrolls elsewhere is not kept waiting for the next round.
func TestSomewhereNewIsAskedAboutFirst( t *testing.T ) {
	feed , _ , _ := testFeed( t )
	source , state := FindSource( SourceADSBFi ) , feed.lanes[ laneID{ SourceADSBFi , ServerHolder } ]
	now := time.Now()
	look := func( view Area ) { feed.Watch( []Asker{ { Views: [][]Area{ { view } } } } ) }
	look( paris )
	area , due := feed.next( source , state , now )
	if due == false { t.Fatal( "not asked at all" ) }
	feed.begin( source , state , area , now )
	state.busy = false
	if _ , due = feed.next( source , state , now.Add( source.Gap ) ); due { t.Fatal( "asked about the same place again too soon" ) }
	look( denver )
	if _ , due = feed.next( source , state , now.Add( source.Gap - time.Millisecond ) ); due { t.Fatal( "faster than the source allows" ) }
	if area , due = feed.next( source , state , now.Add( source.Gap ) ); due == false || area != coarse( denver ) { t.Fatalf( "%v %v" , area , due ) }
}

func TestLearningTakesTurnsLeftOverAndNoReserveSource( t *testing.T ) {
	feed , _ , fake := testFeed( t )
	feed.Watch( []Asker{ { Learning: []Area{ paris } } } )
	for _ , source := range Sources {
		state := feed.lanes[ laneID{ source.Name , ServerHolder } ]
		if source.Reserve && len( state.areas ) + len( state.views ) + len( state.places ) != 0 { t.Fatalf( "%s is to be asked" , source.Name ) }
	}
	if feed.Waiting( []Area{ paris } , Choice{} ) == false { t.Fatal( "answered before it was asked" ) }
	feed.step( time.Now() )
	feed.done.Wait()
	if fake.count( "fi:" ) != 1 || feed.Waiting( []Area{ paris } , Choice{} ) { t.Fatalf( "%v" , fake.asked ) }

	feed , _ , _ = testFeed( t )
	learning := []Area{}
	for column := 0; column < 9; column++ { learning = append( learning , Area{ Lat: 0 , Lon: float64( column * 8 ) , RadiusNm: 240 } ) }
	feed.Watch( []Asker{ { Areas: []Area{ boston } , Learning: learning } } )
	if count := turns( feed , 10 * time.Minute ); len( count ) != 10 || count[ coarse( boston ) ] < 50 { t.Fatalf( "%v" , count ) }
}
