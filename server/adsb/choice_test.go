package adsb

import (
	testing "testing"
	time "time"

	models "flyovernotifier/server/models"
)

// allBut is every source's name except these.
func allBut( names ...string ) ( off []string ) {
	for _ , source := range Sources {
		keep := false
		for _ , name := range names { keep = keep || name == source.Name }
		if keep == false { off = append( off , source.Name ) }
	}
	return
}

func TestASourceIsOnlyAskedForThoseWhoChoseIt( t *testing.T ) {
	feed , control , fake := testFeed( t )
	models.SetSourceKey( control , 0 , SourceFlyItaly , "servers" )
	without := Asker{ Areas: []Area{ boston } , Choice: NewChoice( []string{ SourceFlyItaly } , false ) }
	feed.Watch( []Asker{ without } )
	feed.step( time.Now() )
	feed.done.Wait()
	if fake.count( "italy:servers" ) != 0 || fake.count( "fi:" ) != 1 { t.Fatalf( "%v" , fake.asked ) }
	feed.Watch( []Asker{ without , { Areas: []Area{ denver } } } )
	feed.step( time.Now() )
	feed.done.Wait()
	if fake.count( "italy:servers" ) != 1 { t.Fatalf( "someone else still wants it: %v" , fake.asked ) }
}

func TestPositionsAreSharedUnlessSomeoneWantsOnlyTheirOwn( t *testing.T ) {
	feed , _ , _ := testFeed( t )
	now := time.Now()
	report := func( name string , hex string , lat float64 , age time.Duration , registration string ) {
		feed.take( FindSource( name ) , &lane{} , boston , []*Aircraft{ { Hex: hex , Lat: lat , Registration: registration , SeenAt: now.Add( -age ) , Source: name } } , now , 0 )
	}
	report( SourceADSBFi , "both" , 1 , 20 * time.Second , "N1" )
	report( SourceADSBLol , "both" , 2 , 5 * time.Second , "" )
	report( SourceADSBLol , "lol" , 3 , 0 , "" )
	see := func( choice Choice ) ( seen map[ string ]Aircraft ) {
		seen = map[ string ]Aircraft{}
		for _ , each := range feed.Aircraft( choice ) { seen[ each.Hex ] = each }
		return
	}
	shared := see( NewChoice( []string{ SourceADSBLol } , false ) )
	if len( shared ) != 2 || shared[ "both" ].Lat != 2 || shared[ "both" ].Registration != "N1" { t.Fatalf( "the freshest, filled in from the other: %v" , shared ) }
	if own := see( NewChoice( []string{ SourceADSBLol } , true ) ); len( own ) != 1 || own[ "both" ].Lat != 1 { t.Fatalf( "only adsb.fi: %v" , own ) }
	if own := see( NewChoice( []string{ SourceADSBFi } , true ) ); len( own ) != 2 || own[ "both" ].Registration != "" { t.Fatalf( "what adsb.fi knows got through: %v" , own ) }
}

func TestAChosenReserveSourceIsAskedWhenOthersDoNotCount( t *testing.T ) {
	feed , _ , fake := testFeed( t )
	now := time.Now()
	strict := Asker{ Areas: []Area{ boston } , Choice: NewChoice( allBut( SourceADSBLol ) , true ) }
	shares := Asker{ Areas: []Area{ boston } , Choice: NewChoice( allBut( SourceADSBLol ) , false ) }
	everything := Asker{ Areas: []Area{ boston } }
	run := func( askers ...Asker ) {
		feed.Watch( askers )
		// Answers are dated by the real clock, so the place is made to look
		// answered at the time of this step by adsb.fi alone.
		later := now.Add( reserveAfter + time.Second )
		feed.lock.Lock()
		for wanted := range feed.answered {
			if wanted.seen.Admits( SourceADSBFi ) { feed.answered[ wanted ] = later }
		}
		feed.lock.Unlock()
		feed.step( later )
		feed.done.Wait()
	}
	run( everything , shares )
	if fake.count( "lol:" ) != 0 { t.Fatalf( "adsb.fi had answered for both: %v" , fake.asked ) }
	run( everything , strict , strict )
	if fake.count( "lol:" ) != 1 { t.Fatalf( "one request, for those who want nothing else: %v" , fake.asked ) }
}
