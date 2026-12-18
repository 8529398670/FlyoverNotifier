package routes

import (
	http "net/http"
	httptest "net/http/httptest"
	strings "strings"
	testing "testing"

	fiber "github.com/gofiber/fiber/v3"

	models "flyovernotifier/server/models"
)

// Pushover is asked about a key before it is saved, and neither it nor a
// token ever comes back.
func TestSettingUpPushover( t *testing.T ) {
	fixture := newAuthFixture( t )
	answer := http.StatusOK
	server := httptest.NewServer( http.HandlerFunc( func( writer http.ResponseWriter , request *http.Request ) {
		writer.WriteHeader( answer )
		if answer >= 400 { writer.Write( []byte( `{"status":0,"errors":["user key is invalid"]}` ) ) }
	} ) )
	defer server.Close()
	fixture.cfg.Flyover.PushoverURL = server.URL
	alice := fixture.signIn( t , fixture.alice.ID )
	set := func( body fiber.Map , want int ) ( reply map[ string ]any ) {
		t.Helper()
		status , reply := send( t , alice , "/api/notifications/pushover" , body )
		if status != want { t.Fatalf( "%d %v" , status , reply ) }
		return
	}
	state := func() ( reply map[ string ]any ) {
		t.Helper()
		_ , reply = alice.do( t , http.MethodGet , "/api/notifications" , nil )
		return
	}

	set( fiber.Map{ "key": "alicekey" } , 400 )
	if state()[ "pushover_key_set" ] != false { t.Fatal( "saved with no token to use it with" ) }
	set( fiber.Map{ "key": "not a key" , "token": "mine" } , 400 )
	if reply := set( fiber.Map{ "key": "alicekey" , "token": "mine" } , 200 ); reply[ "checked" ] != true { t.Fatalf( "%v" , reply ) }
	if now := state(); now[ "pushover_ready" ] != true || now[ "pushover_token_set" ] != true || now[ "pushover_server_token" ] != false { t.Fatalf( "%v" , now ) }

	if err := models.SetPushoverToken( fixture.handlers.Instances.Control() , "servers" ); err != nil { t.Fatal( err ) }
	set( fiber.Map{ "token": "" } , 200 )
	if now := state(); now[ "pushover_ready" ] != true || now[ "pushover_token_set" ] != false { t.Fatalf( "%v" , now ) }

	answer = http.StatusBadRequest
	if reply := set( fiber.Map{ "key": "wrongkey" } , 400 ); strings.Contains( reply[ "error" ].( string ) , "user key is invalid" ) == false { t.Fatalf( "%v" , reply ) }
	prefs , _ := models.GetFlyoverPrefs( fixture.store , fixture.alice.ID )
	if key , _ , _ := prefs.OpenPushover( fixture.store ); key != "alicekey" { t.Fatalf( "a refused key replaced the saved one: %q" , key ) }
	answer = http.StatusBadGateway
	if reply := set( fiber.Map{ "key": "another" } , 200 ); reply[ "checked" ] != false { t.Fatalf( "%v" , reply ) }

	set( fiber.Map{ "key": "" , "token": "" } , 200 )
	if now := state(); now[ "pushover_ready" ] != false || now[ "pushover_key_set" ] != false { t.Fatalf( "%v" , now ) }
}

func TestAChangeThatDoesNotMentionPushoverLeavesIt( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice := fixture.signIn( t , fixture.alice.ID )
	chosen := fiber.Map{ "pushover": true , "urgency": "emergency" }
	zone := make201( t , alice , "/api/zones" , zoneBody( "Home" , chosen ) )
	saved := make201( t , alice , "/api/maps" , mapBody( "Paris" , chosen ) )
	if status , reply := send( t , alice , "/api/zones/" + zone , zoneBody( "Home" , nil ) ); status != 200 || reply[ "pushover" ] != true || reply[ "urgency" ] != "emergency" { t.Fatalf( "%d %v" , status , reply ) }
	if status , reply := send( t , alice , "/api/maps/" + saved , mapBody( "Paris" , nil ) ); status != 200 || reply[ "pushover" ] != true || reply[ "urgency" ] != "emergency" { t.Fatalf( "%d %v" , status , reply ) }
	if status , reply := send( t , alice , "/api/zones/" + zone , zoneBody( "Home" , fiber.Map{ "pushover": false , "urgency": "quiet" } ) ); status != 200 || reply[ "pushover" ] != false || reply[ "urgency" ] != "quiet" { t.Fatalf( "%d %v" , status , reply ) }
	if status , _ := send( t , alice , "/api/zones/" + zone , zoneBody( "Home" , fiber.Map{ "urgency": "loud" } ) ); status != 400 { t.Fatal( status ) }
	make201( t , alice , "/api/zones" , zoneBody( "Plain" , nil ) )
	if row := rowsOf( t , alice , "/api/zones" , "zones" )[ "Plain" ]; row[ "pushover" ] != false || row[ "urgency" ] != "high" { t.Fatalf( "%v" , row ) }
}

func TestAWayIsSwitchedOnForEveryZoneAndUndone( t *testing.T ) {
	fixture := newAuthFixture( t )
	bob , _ := models.CreateUser( fixture.store , "Bob" , models.RoleUser )
	alice , other := fixture.signIn( t , fixture.alice.ID ) , fixture.signIn( t , bob.ID )
	make201( t , alice , "/api/zones" , zoneBody( "Already" , fiber.Map{ "pushover": true } ) )
	make201( t , alice , "/api/zones" , zoneBody( "Home" , nil ) )
	make201( t , alice , "/api/maps" , mapBody( "Paris" , nil ) )
	make201( t , other , "/api/zones" , zoneBody( "Bobs" , nil ) )
	status , changed := send( t , alice , "/api/notifications/use-everywhere" , fiber.Map{ "channel": "pushover" , "on": true } )
	if status != 200 || len( changed[ "zone_ids" ].( []any ) ) != 1 || len( changed[ "map_ids" ].( []any ) ) != 1 { t.Fatalf( "%d %v" , status , changed ) }
	if rowsOf( t , alice , "/api/zones" , "zones" )[ "Home" ][ "pushover" ] != true || rowsOf( t , alice , "/api/maps" , "maps" )[ "Paris" ][ "pushover" ] != true { t.Fatal( "not switched on" ) }
	if rowsOf( t , other , "/api/zones" , "zones" )[ "Bobs" ][ "pushover" ] != false { t.Fatal( "someone else's zone was changed" ) }
	if status , _ = send( t , alice , "/api/notifications/use-everywhere" , fiber.Map{ "channel": "pushover" , "on": false , "zone_ids": changed[ "zone_ids" ] , "map_ids": changed[ "map_ids" ] } ); status != 200 { t.Fatal( status ) }
	zones := rowsOf( t , alice , "/api/zones" , "zones" )
	if zones[ "Home" ][ "pushover" ] != false || zones[ "Already" ][ "pushover" ] != true { t.Fatalf( "%v" , zones ) }
}

func TestEachZoneAndMapHasItsOwnSound( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice := fixture.signIn( t , fixture.alice.ID )
	for path , body := range map[ string ]func( string , fiber.Map ) fiber.Map{ "/api/zones" : zoneBody , "/api/maps": mapBody } {
		id := make201( t , alice , path , body( "Home" , fiber.Map{ "sound": "siren" } ) )
		// Left out, it stays. Empty, it goes back to the usual one.
		if status , reply := send( t , alice , path + "/" + id , body( "Home" , nil ) ); status != 200 || reply[ "sound" ] != "siren" { t.Fatalf( "%s: %d %v" , path , status , reply ) }
		if status , reply := send( t , alice , path + "/" + id , body( "Home" , fiber.Map{ "sound": "" } ) ); status != 200 || reply[ "sound" ] != "" { t.Fatalf( "%s: %d %v" , path , status , reply ) }
		if status , _ := send( t , alice , path + "/" + id , body( "Home" , fiber.Map{ "sound": "not a sound" } ) ); status != 400 { t.Fatalf( "%s: %d" , path , status ) }
	}
}

// The owner sets these once for the whole server, from inside an instance as
// well as from control. Nobody else learns they are there.
func TestTheOwnerSetsNotificationsForEveryInstance( t *testing.T ) {
	fixture := newAuthFixture( t )
	fixture.cfg.Flyover.PushoverURL = "http://127.0.0.1:1"
	owner , alice := fixture.signIn( t , fixture.owner.ID ) , fixture.signIn( t , fixture.alice.ID )
	if status , reply := send( t , owner , "/api/owner/pushover" , fiber.Map{ "token": "servers" } ); status != 200 { t.Fatalf( "%d %v" , status , reply ) }
	if status , reply := send( t , owner , "/api/owner/ipb" , fiber.Map{ "url": "https://ipb.example" , "token": "ipbs" } ); status != 200 { t.Fatalf( "%d %v" , status , reply ) }
	status , reply := owner.do( t , http.MethodGet , "/api/owner/notifications" , nil )
	if status != 200 || reply[ "pushover_token_set" ] != true || reply[ "ipb_url" ] != "https://ipb.example" || reply[ "ipb_token_set" ] != true { t.Fatalf( "%d %v" , status , reply ) }
	if _ , mine := alice.do( t , http.MethodGet , "/api/notifications" , nil ); mine[ "pushover_server_token" ] != true || mine[ "ipb_ready" ] != true { t.Fatalf( "%v" , mine ) }
	if status , _ = alice.do( t , http.MethodGet , "/api/owner/notifications" , nil ); status != 404 { t.Fatal( status ) }
	if status , _ = send( t , alice , "/api/owner/pushover" , fiber.Map{ "token": "hers" } ); status != 404 { t.Fatal( status ) }
}
