package adsb

import (
	strings "strings"
	testing "testing"
	time "time"

	models "flyovernotifier/server/models"
)

func TestATrackBeginsWhereTheAircraftLeftTheGround( t *testing.T ) {
	for name , each := range map[ string ]struct {
		body  string
		at    int64
		found bool
	}{
		"airborne":  { `{"path":[[100,41.9,-87.9,304,271,false],[107,41.9,-88,304,269,false]]}` , 100 , true },
		"taxiing":   { `{"path":[[100,41.9,-87.9,0,271,true],[160,41.9,-87.8,null,90,true],[200,41.9,-88,304,269,false]]}` , 160 , true },
		"empty":     { `{"path":[]}` , 0 , false },
		"malformed": { `{"path":[[100],["x",1,2,3,4,false],[9,999,0,1,2,false]]}` , 0 , false },
		"not json":  { `no` , 0 , false },
	} {
		departure , found := parseTrack( strings.NewReader( each.body ) )
		if found != each.found || ( found && departure.At.Unix() != each.at ) { t.Fatalf( "%s: %+v %v" , name , departure , found ) }
	}
}

func TestATrackIsAskedForOnceAndLeavesCredits( t *testing.T ) {
	feed , control , fake := testFeed( t )
	plane := &Aircraft{ Hex: "abc123" , Flight: "ENY3747" }
	for range 3 { feed.Departure( plane ) }
	if fake.count( "opensky:" ) != 1 { t.Fatalf( "%v" , fake.asked ) }
	feed.Departure( &Aircraft{ Hex: "~abc123" } )
	if fake.count( "opensky:" ) != 1 { t.Fatalf( "an address that is not its own was asked about: %v" , fake.asked ) }

	models.SetSourceEnabled( control , SourceOpenSky , false )
	feed.Departure( &Aircraft{ Hex: "fff456" } )
	if fake.count( "opensky:" ) != 1 { t.Fatalf( "it is switched off: %v" , fake.asked ) }
	models.SetSourceEnabled( control , SourceOpenSky , true )

	daily := FindSource( SourceOpenSky ).DailyLimit( false )
	if ok , err := models.SpendSource( control , 0 , SourceOpenSky , daily / trackShare - trackCost , daily , time.Now() ); ok == false || err != nil { t.Fatal( ok , err ) }
	feed.Departure( &Aircraft{ Hex: "def456" } )
	if fake.count( "opensky:" ) != 1 { t.Fatalf( "the half kept for positions was spent: %v" , fake.asked ) }
}
