package routes

import (
	http "net/http"
	testing "testing"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	adsb "flyovernotifier/server/adsb"
	models "flyovernotifier/server/models"
)

// keyFrom is whose key FlyItaly uses, as the caller's own list says.
func keyFrom( t *testing.T , client *browser ) ( from string , key_set bool ) {
	t.Helper()
	status , reply := client.do( t , http.MethodGet , "/api/sources" , nil )
	if status != 200 { t.Fatalf( "GET /api/sources: %d %v" , status , reply ) }
	for _ , each := range reply[ "sources" ].( []any ) {
		row := each.( map[ string ]any )
		if row[ "name" ] == adsb.SourceFlyItaly { from , key_set = row[ "key_from" ].( string ) , row[ "key_set" ].( bool ) }
	}
	return
}

func TestTheNearestSourceKeyIsUsed( t *testing.T ) {
	fixture := newAuthFixture( t )
	bob , _ := models.CreateUser( fixture.store , "Bob" , models.RoleUser )
	alice , other , admin := fixture.signIn( t , fixture.alice.ID ) , fixture.signIn( t , bob.ID ) , fixture.signIn( t , fixture.owner.ID )
	expect := func( client *browser , want string ) {
		t.Helper()
		if got , _ := keyFrom( t , client ); got != want { t.Fatalf( "key from %q, want %q" , got , want ) }
	}
	mine , shared := "/api/sources/" + adsb.SourceFlyItaly + "/key" , "/api/admin/sources/" + adsb.SourceFlyItaly + "/key"

	expect( alice , "none" )
	if err := models.SetSourceKey( fixture.handlers.Instances.Control() , 0 , adsb.SourceFlyItaly , "servers" ); err != nil { t.Fatal( err ) }
	expect( alice , "server" )
	if status , reply := send( t , admin , shared , fiber.Map{ "key": "instances" } ); status != 200 { t.Fatalf( "%d %v" , status , reply ) }
	expect( alice , "instance" )
	if status , reply := send( t , alice , mine , fiber.Map{ "key": "alices" } ); status != 200 { t.Fatalf( "%d %v" , status , reply ) }
	expect( alice , "you" )
	expect( other , "instance" )
	if _ , key_set := keyFrom( t , other ); key_set { t.Fatal( "Bob's list says Alice's key is his" ) }
	if status , _ := send( t , alice , mine , fiber.Map{ "key": "" } ); status != 200 { t.Fatal( status ) }
	expect( alice , "instance" )

	if status , _ := send( t , alice , shared , fiber.Map{ "key": "x" } ); status != 403 { t.Fatalf( "a user set the instance's key: %d" , status ) }
	if status , _ := send( t , alice , mine , fiber.Map{ "key": "two words" } ); status != 400 { t.Fatalf( "%d" , status ) }
	if status , _ := send( t , alice , "/api/sources/" + adsb.SourceOpenSky + "/key" , fiber.Map{ "key": "only-the-id" } ); status != 400 { t.Fatalf( "half a key: %d" , status ) }
	if status , _ := send( t , alice , "/api/sources/" + adsb.SourceOpenSky + "/key" , fiber.Map{ "key": "id:secret" } ); status != 200 { t.Fatalf( "%d" , status ) }
	if status , _ := send( t , alice , "/api/sources/" + adsb.SourceADSBFi + "/key" , fiber.Map{ "key": "x" } ); status != 404 { t.Fatalf( "%d" , status ) }
}

func TestAPersonsSourceKeyIsSealedCountedAndPurged( t *testing.T ) {
	fixture := newAuthFixture( t )
	store , name := fixture.store , adsb.SourceADSBExchange
	if err := models.SetSourceKey( store , 0 , name , "instances" ); err != nil { t.Fatal( err ) }
	if err := models.SetSourceKey( store , fixture.alice.ID , name , "alices" ); err != nil { t.Fatal( err ) }
	record , _ := models.GetSource( store , fixture.alice.ID , name )
	if record.Key == "alices" { t.Fatal( "the key is stored as typed" ) }
	if key , err := record.OpenKey( store ); err != nil || key != "alices" { t.Fatalf( "%q %v" , key , err ) }

	now := time.Now()
	if ok , _ := models.SpendSource( store , fixture.alice.ID , name , 1 , 1 , now ); ok == false { t.Fatal( "the first request was refused" ) }
	if ok , _ := models.SpendSource( store , fixture.alice.ID , name , 1 , 1 , now ); ok { t.Fatal( "past her limit" ) }
	if ok , _ := models.SpendSource( store , 0 , name , 1 , 1 , now ); ok == false { t.Fatal( "her requests were counted on the instance's key" ) }

	// Someone who is gone takes their key with them; the instance's stays.
	if err := models.SetSourceKey( store , 9999 , name , "gone" ); err != nil { t.Fatal( err ) }
	if _ , err := models.PurgeFlyover( store , time.Hour ); err != nil { t.Fatal( err ) }
	records , err := models.SourcesWithKeys( store )
	if err != nil { t.Fatal( err ) }
	if records[ 9999 ] != nil || records[ 0 ][ name ] == nil || records[ fixture.alice.ID ][ name ] == nil { t.Fatalf( "%v" , records ) }
}

// chosenSources is the names the caller's own list has ticked.
func chosenSources( t *testing.T , client *browser ) ( chosen map[ string ]bool , shared bool ) {
	t.Helper()
	status , reply := client.do( t , http.MethodGet , "/api/sources" , nil )
	if status != 200 { t.Fatalf( "GET /api/sources: %d %v" , status , reply ) }
	chosen = map[ string ]bool{}
	for _ , each := range reply[ "sources" ].( []any ) {
		row := each.( map[ string ]any )
		if row[ "chosen" ].( bool ) { chosen[ row[ "name" ].( string ) ] = true }
	}
	shared = reply[ "shared" ].( bool )
	return
}

func TestEachPersonChoosesTheirOwnSources( t *testing.T ) {
	fixture := newAuthFixture( t )
	bob , _ := models.CreateUser( fixture.store , "Bob" , models.RoleUser )
	alice , other := fixture.signIn( t , fixture.alice.ID ) , fixture.signIn( t , bob.ID )
	set := func( what string , enabled bool , want int ) {
		t.Helper()
		if status , reply := send( t , alice , "/api/sources/" + what , fiber.Map{ "enabled": enabled } ); status != want { t.Fatalf( "%s: %d %v" , what , status , reply ) }
	}
	if chosen , shared := chosenSources( t , alice ); len( chosen ) != len( adsb.Sources ) || shared == false { t.Fatalf( "at first: %v %v" , chosen , shared ) }
	for _ , source := range adsb.Sources { set( source.Name + "/enabled" , false , 200 ) }
	set( "shared" , false , 400 )
	set( adsb.SourceADSBFi + "/enabled" , true , 200 )
	set( adsb.SourceOpenSky + "/enabled" , true , 200 )
	set( "shared" , false , 200 )
	set( adsb.SourceOpenSky + "/enabled" , false , 200 )
	set( adsb.SourceADSBFi + "/enabled" , false , 400 )
	set( "nothing/enabled" , true , 404 )
	if chosen , shared := chosenSources( t , alice ); len( chosen ) != 1 || chosen[ adsb.SourceADSBFi ] == false || shared { t.Fatalf( "%v %v" , chosen , shared ) }
	if chosen , shared := chosenSources( t , other ); len( chosen ) != len( adsb.Sources ) || shared == false { t.Fatalf( "Bob's changed too: %v %v" , chosen , shared ) }
}
