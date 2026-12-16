package routes

import (
	fmt "fmt"
	http "net/http"
	strings "strings"
	testing "testing"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	models "flyovernotifier/server/models"
)

// elsewhere is someone signed in to another instance of the same server.
func elsewhere( t *testing.T , fixture *authFixture ) ( client *browser ) {
	t.Helper()
	instance , err := fixture.handlers.Instances.Create( "Elsewhere" )
	if err != nil { t.Fatal( err ) }
	store , release , err := fixture.handlers.Instances.Acquire( instance.IID )
	if err != nil { t.Fatal( err ) }
	t.Cleanup( release )
	carol , err := models.CreateUser( store , "Carol" , models.RoleUser )
	if err != nil { t.Fatal( err ) }
	client = fixture.browser()
	client.cookie = sessionCookie( t , store , fixture.cfg , carol.ID )
	if client.signedIn( t ) == false { t.Fatal( "Carol is not signed in" ) }
	return
}

func TestASharedMapOpensInAnotherInstance( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice , carol := fixture.signIn( t , fixture.alice.ID ) , elsewhere( t , fixture )
	map_id := make201( t , alice , "/api/maps" , mapBody( "Paris" , fiber.Map{ "quiet_from": "22:00" , "quiet_to": "07:00" , "time_zone": "Europe/Paris" } ) )
	circle := zoneBody( "Roof" , fiber.Map{ "map_id": map_id , "enabled": false } )
	make201( t , alice , "/api/zones" , circle )
	make201( t , alice , "/api/zones" , zoneBody( "Around me" , fiber.Map{ "map_id": map_id , "shape": "follow" , "center": nil } ) )
	make201( t , alice , "/api/zones" , zoneBody( "Secret" , nil ) )
	if status , _ := send( t , alice , "/api/location" , fiber.Map{ "lat": 12.345 , "lon": 67.891 } ); status != 200 { t.Fatal( status ) }

	address := rowsOf( t , alice , "/api/maps" , "maps" )[ "Paris" ][ "address" ].( string )
	path := "/api/shared-maps/" + address
	open := func() ( status int , reply map[ string ]any ) {
		status , reply = carol.do( t , http.MethodGet , path , nil )
		return
	}
	share := func( shared bool ) {
		t.Helper()
		if status , reply := send( t , alice , "/api/maps/" + map_id + "/share" , fiber.Map{ "shared": shared } ); status != 200 || reply[ "shared" ] != shared { t.Fatalf( "%d %v" , status , reply ) }
	}
	_ , unshared := open()
	if status , _ := open(); status != 404 { t.Fatalf( "opened before it was shared: %d" , status ) }
	if _ , unknown := carol.do( t , http.MethodGet , path + "x" , nil ); fmt.Sprint( unknown[ "error" ] ) != fmt.Sprint( unshared[ "error" ] ) { t.Fatal( "an unshared map answers differently from no map" ) }
	if status , _ := send( t , carol , path + "/import" , fiber.Map{} ); status != 404 { t.Fatalf( "imported before it was shared: %d" , status ) }

	share( true )
	// Saving the map's form does not stop it.
	send( t , alice , "/api/maps/" + map_id , mapBody( "France" , nil ) )
	status , reply := open()
	if status != 200 || reply[ "name" ] != "France" || len( reply[ "zones" ].( []any ) ) != 2 { t.Fatalf( "%d %v" , status , reply ) }
	if status , _ := fixture.browser().do( t , http.MethodGet , path , nil ); status != 401 { t.Fatalf( "signed out: %d" , status ) }
	text := fmt.Sprint( reply )
	for _ , private := range []string{ "Alice" , "Secret" , "12.345" , "22:00" , "enabled" , "push" , "user_id" , map_id } {
		if strings.Contains( text , private ) { t.Fatalf( "%q is in %s" , private , text ) }
	}

	status , imported := send( t , carol , path + "/import" , fiber.Map{} )
	if status != 201 || imported[ "name" ] != "France" || imported[ "shared" ] != false || imported[ "quiet_from" ] != "" { t.Fatalf( "%d %v" , status , imported ) }
	zones := rowsOf( t , carol , "/api/zones" , "zones" )
	if len( zones ) != 2 || zones[ "Roof" ][ "map_id" ] != imported[ "id" ] || zones[ "Roof" ][ "enabled" ] != true || zones[ "Around me" ][ "shape" ] != "follow" { t.Fatalf( "%v" , zones ) }

	share( false )
	if status , _ := open(); status != 404 { t.Fatalf( "still open: %d" , status ) }
	send( t , alice , "/api/maps/" + map_id , mapBody( "Changed" , nil ) )
	if maps := rowsOf( t , carol , "/api/maps" , "maps" ); len( maps ) != 1 || maps[ "France" ] == nil { t.Fatalf( "%v" , maps ) }

	share( true )
	send( t , alice , "/api/maps/" + map_id + "/delete" , fiber.Map{} )
	if status , _ := open(); status != 404 { t.Fatalf( "a deleted map opened: %d" , status ) }
	if status , _ := send( t , carol , "/api/maps/" + map_id + "/share" , fiber.Map{ "shared": true } ); status != 404 { t.Fatalf( "Carol shared Alice's map: %d" , status ) }
}

func TestACopyOfASharedMapIsNotShared( t *testing.T ) {
	fixture := newAuthFixture( t )
	bob , _ := models.CreateUser( fixture.store , "Bob" , models.RoleUser )
	alice := fixture.signIn( t , fixture.alice.ID )
	map_id := make201( t , alice , "/api/maps" , mapBody( "Paris" , nil ) )
	send( t , alice , "/api/maps/" + map_id + "/share" , fiber.Map{ "shared": true } )
	if _ , err := models.CopyUserData( fixture.store , bob.ID , fixture.alice.ID , 0 , models.CopyOptions{} ); err != nil { t.Fatal( err ) }
	if maps := rowsOf( t , fixture.signIn( t , bob.ID ) , "/api/maps" , "maps" ); len( maps ) != 1 || maps[ "Paris" ][ "shared" ] != false { t.Fatalf( "%v" , maps ) }
	// The share goes when its map does.
	models.SetMapShared( fixture.store , fixture.alice.ID , map_id , true )
	fixture.store.Delete( "maps" , []byte( map_id ) )
	models.PurgeFlyover( fixture.store , time.Hour )
	if shared , _ := models.SharedMaps( fixture.store , fixture.alice.ID ); len( shared ) != 0 { t.Fatalf( "%v" , shared ) }
}

func TestAnImportThatDoesNotFitLeavesNothing( t *testing.T ) {
	fixture := newAuthFixture( t )
	zones := make( []models.ZoneSettings , models.MaxZonesPerUser )
	if _ , err := models.ImportMap( fixture.store , fixture.alice.ID , models.MapSettings{ Name: "a" } , zones ); err != nil { t.Fatal( err ) }
	if _ , err := models.ImportMap( fixture.store , fixture.alice.ID , models.MapSettings{ Name: "b" } , zones[ :1 ] ); err != models.ErrZoneLimit { t.Fatal( err ) }
	if maps , _ := models.ListMaps( fixture.store , fixture.alice.ID ); len( maps ) != 1 { t.Fatalf( "%d maps" , len( maps ) ) }
}
