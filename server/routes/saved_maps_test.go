package routes

import (
	http "net/http"
	testing "testing"

	fiber "github.com/gofiber/fiber/v3"

	models "flyovernotifier/server/models"
)

func mapBody( name string , changes fiber.Map ) ( body fiber.Map ) {
	body = fiber.Map{ "name": name , "center": fiber.Map{ "lat": 48.85 , "lon": 2.35 } , "zoom": 8.5 , "alerts": true , "push": true , "ipb": false }
	for field , value := range changes { body[ field ] = value }
	return
}

func zoneBody( name string , changes fiber.Map ) ( body fiber.Map ) {
	body = fiber.Map{ "name": name , "shape": "circle" , "center": fiber.Map{ "lat": 48.85 , "lon": 2.35 } , "radius_m": 1000 , "mode": "hearing" , "sensitivity": 3 , "lead_minutes": 3 , "enabled": true , "push": true , "ipb": false }
	for field , value := range changes { body[ field ] = value }
	return
}

// rowsOf is a list's rows by name.
func rowsOf( t *testing.T , client *browser , path string , list string ) ( rows map[ string ]map[ string ]any ) {
	t.Helper()
	status , reply := client.do( t , http.MethodGet , path , nil )
	if status != 200 { t.Fatalf( "GET %s: %d %v" , path , status , reply ) }
	rows = map[ string ]map[ string ]any{}
	for _ , each := range reply[ list ].( []any ) {
		row := each.( map[ string ]any )
		rows[ row[ "name" ].( string ) ] = row
	}
	return
}

func make201( t *testing.T , client *browser , path string , body fiber.Map ) ( id string ) {
	t.Helper()
	status , reply := send( t , client , path , body )
	if status != 201 { t.Fatalf( "POST %s: %d %v" , path , status , reply ) }
	id = reply[ "id" ].( string )
	return
}

func TestAMapIsSavedRenamedDeletedAndPutBack( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice := fixture.signIn( t , fixture.alice.ID )
	loose := make201( t , alice , "/api/zones" , zoneBody( "Home" , fiber.Map{ "quiet_from": "22:00" , "quiet_to": "07:00" , "time_zone": "America/New_York" } ) )
	map_id := make201( t , alice , "/api/maps" , mapBody( "Paris" , fiber.Map{ "zone_ids": []string{ loose } } ) )
	make201( t , alice , "/api/zones" , zoneBody( "Tower" , fiber.Map{ "map_id": map_id , "use_map_alerts": true } ) )
	gone := make201( t , alice , "/api/zones" , zoneBody( "Gone before" , fiber.Map{ "map_id": map_id } ) )
	if status , _ := send( t , alice , "/api/zones/" + gone + "/delete" , fiber.Map{} ); status != 200 { t.Fatal( status ) }

	zones := rowsOf( t , alice , "/api/zones" , "zones" )
	if zones[ "Home" ][ "map_id" ] != map_id || zones[ "Home" ][ "use_map_alerts" ] != false || zones[ "Home" ][ "quiet_from" ] != "22:00" { t.Fatalf( "%v" , zones[ "Home" ] ) }
	if zones[ "Tower" ][ "use_map_alerts" ] != true { t.Fatalf( "%v" , zones[ "Tower" ] ) }

	if status , reply := send( t , alice , "/api/maps/" + map_id , mapBody( "France" , fiber.Map{ "zoom": 6 , "alerts": false } ) ); status != 200 { t.Fatalf( "%d %v" , status , reply ) }
	maps := rowsOf( t , alice , "/api/maps" , "maps" )
	if len( maps ) != 1 || maps[ "France" ][ "zoom" ] != 6.0 || maps[ "France" ][ "alerts" ] != false { t.Fatalf( "%v" , maps ) }

	// A change that says nothing about the map leaves the zone in it.
	if status , _ := send( t , alice , "/api/zones/" + loose , zoneBody( "Home" , nil ) ); status != 200 { t.Fatal( status ) }
	if row := rowsOf( t , alice , "/api/zones" , "zones" )[ "Home" ]; row[ "map_id" ] != map_id { t.Fatalf( "%v" , row ) }

	if status , _ := send( t , alice , "/api/maps/" + map_id + "/delete" , fiber.Map{} ); status != 200 { t.Fatal( status ) }
	if left := rowsOf( t , alice , "/api/zones" , "zones" ); len( left ) != 0 { t.Fatalf( "%v" , left ) }
	if status , _ := send( t , alice , "/api/maps/" + map_id + "/restore" , fiber.Map{} ); status != 200 { t.Fatal( status ) }
	if back := rowsOf( t , alice , "/api/zones" , "zones" ); len( back ) != 2 || back[ "Gone before" ] != nil { t.Fatalf( "%v" , back ) }

	if status , _ := send( t , alice , "/api/maps/" + map_id + "/delete" , fiber.Map{ "keep_zones": true } ); status != 200 { t.Fatal( status ) }
	kept := rowsOf( t , alice , "/api/zones" , "zones" )
	if len( kept ) != 2 || kept[ "Tower" ][ "map_id" ] != "" || kept[ "Tower" ][ "use_map_alerts" ] != false || kept[ "Tower" ][ "enabled" ] != false { t.Fatalf( "%v" , kept ) }
}

func TestSomeoneElsesMapIsNotThere( t *testing.T ) {
	fixture := newAuthFixture( t )
	other , _ := models.CreateUser( fixture.store , "Bob" , models.RoleUser )
	alice , bob := fixture.signIn( t , fixture.alice.ID ) , fixture.signIn( t , other.ID )
	map_id := make201( t , alice , "/api/maps" , mapBody( "Paris" , nil ) )
	zone_id := make201( t , alice , "/api/zones" , zoneBody( "Home" , nil ) )
	if maps := rowsOf( t , bob , "/api/maps" , "maps" ); len( maps ) != 0 { t.Fatalf( "%v" , maps ) }
	for path , body := range map[ string ]fiber.Map{
		"/api/maps/" + map_id:              mapBody( "Mine" , nil ),
		"/api/maps/" + map_id + "/delete":  {},
		"/api/maps/" + map_id + "/restore": {},
		"/api/zones":                       zoneBody( "In hers" , fiber.Map{ "map_id": map_id } ),
		"/api/maps":                        mapBody( "With hers" , fiber.Map{ "zone_ids": []string{ zone_id } } ),
	} {
		if status , reply := send( t , bob , path , body ); status != 404 { t.Fatalf( "%s: %d %v" , path , status , reply ) }
	}
	if status , _ := send( t , alice , "/api/maps" , mapBody( "  " , nil ) ); status != 400 { t.Fatal( status ) }
}

func TestTheMapsBoxIsChecked( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice := fixture.signIn( t , fixture.alice.ID )
	for path , want := range map[ string ]int{
		"":                                         200,
		"?south=48&west=2&north=49.5&east=3.25":    200,
		"?south=-20&west=176&north=-14&east=-176":  200,
		"?south=48&west=2&north=49":                400,
		"?south=49&west=2&north=48&east=3":         400,
		"?south=48&west=2&north=49&east=999":       400,
		"?south=NaN&west=2&north=49&east=3":        400,
		"?south=48&west=here&north=49&east=3":      400,
	} {
		if status , reply := alice.do( t , http.MethodGet , "/api/aircraft" + path , nil ); status != want { t.Fatalf( "%s: %d %v" , path , status , reply ) }
	}
	if views := fixture.handlers.Views.Of( fixture.store.Scope() )[ fixture.alice.ID ]; len( views ) != 1 { t.Fatalf( "%v" , views ) }
}

func TestAMapIsWatchedForAWhile( t *testing.T ) {
	fixture := newAuthFixture( t )
	other , _ := models.CreateUser( fixture.store , "Bob" , models.RoleUser )
	alice , bob := fixture.signIn( t , fixture.alice.ID ) , fixture.signIn( t , other.ID )
	windows := []fiber.Map{ { "days": []int{ 1 , 2 } , "from": "07:00" , "to": "09:00" } }
	map_id := make201( t , alice , "/api/maps" , mapBody( "Drive" , fiber.Map{ "alerts": false , "windows": windows , "time_zone": "America/New_York" } ) )
	watch := "/api/maps/" + map_id + "/watch"
	if status , reply := send( t , alice , watch , fiber.Map{ "minutes": 60 } ); status != 200 || reply[ "watch_until" ] == nil { t.Fatalf( "%d %v" , status , reply ) }
	// Changing the map leaves the watch running.
	if status , reply := send( t , alice , "/api/maps/" + map_id , mapBody( "Drive home" , nil ) ); status != 200 || reply[ "watch_until" ] == nil || len( reply[ "windows" ].( []any ) ) != 0 { t.Fatalf( "%d %v" , status , reply ) }
	if status , reply := send( t , alice , watch , fiber.Map{ "minutes": 0 } ); status != 200 || reply[ "watch_until" ] != nil { t.Fatalf( "%d %v" , status , reply ) }
	if status , _ := send( t , alice , watch , fiber.Map{ "minutes": 1441 } ); status != 400 { t.Fatal( status ) }
	if status , _ := send( t , bob , watch , fiber.Map{ "minutes": 60 } ); status != 404 { t.Fatal( status ) }
	if status , _ := send( t , alice , "/api/maps" , mapBody( "No zone" , fiber.Map{ "windows": windows } ) ); status != 400 { t.Fatal( status ) }
}

func TestEveryDeviceOfAnAccountShowsTheSameMap( t *testing.T ) {
	fixture := newAuthFixture( t )
	desktop , phone := fixture.signIn( t , fixture.alice.ID ) , fixture.signIn( t , fixture.alice.ID )
	chosen := func( client *browser ) ( id string ) {
		t.Helper()
		status , reply := client.do( t , http.MethodGet , "/api/maps" , nil )
		if status != 200 { t.Fatalf( "%d %v" , status , reply ) }
		id = reply[ "chosen_map_id" ].( string )
		return
	}
	if chosen( phone ) != "" { t.Fatal( "nothing was chosen yet" ) }
	map_id := make201( t , desktop , "/api/maps" , mapBody( "Paris" , nil ) )
	if status , reply := send( t , desktop , "/api/chosen-map" , fiber.Map{ "map_id": map_id } ); status != 200 { t.Fatalf( "%d %v" , status , reply ) }
	if chosen( phone ) != map_id { t.Fatal( "the phone was not told of the desktop's map" ) }

	// Someone else neither sees the choice nor can make it.
	other := fixture.signIn( t , fixture.owner.ID )
	if chosen( other ) != "" { t.Fatal( "the choice leaked to another account" ) }
	if status , _ := send( t , other , "/api/chosen-map" , fiber.Map{ "map_id": map_id } ); status != 404 { t.Fatal( status ) }

	// Deleted, it is nobody's choice; put back, it is again.
	if status , _ := send( t , phone , "/api/maps/" + map_id + "/delete" , fiber.Map{} ); status != 200 { t.Fatal( status ) }
	if chosen( desktop ) != "" { t.Fatal( "a deleted map is still chosen" ) }
	if status , _ := send( t , phone , "/api/maps/" + map_id + "/restore" , fiber.Map{} ); status != 200 { t.Fatal( status ) }
	if chosen( desktop ) != map_id { t.Fatal( "the map put back is not chosen again" ) }
	if status , _ := send( t , phone , "/api/chosen-map" , fiber.Map{ "map_id": "" } ); status != 200 { t.Fatal( status ) }
	if chosen( desktop ) != "" { t.Fatal( "the choice was not cleared" ) }
}

func TestAZoneHasItsOwnTimesAndWatch( t *testing.T ) {
	fixture := newAuthFixture( t )
	other , _ := models.CreateUser( fixture.store , "Bob" , models.RoleUser )
	alice , bob := fixture.signIn( t , fixture.alice.ID ) , fixture.signIn( t , other.ID )
	windows := []fiber.Map{ { "days": []int{ 1 , 2 } , "from": "07:00" , "to": "09:00" } }
	zone := "/api/zones/" + make201( t , alice , "/api/zones" , zoneBody( "Home" , fiber.Map{ "alert_when": "times" , "windows": windows , "time_zone": "America/New_York" } ) )

	// A change that says nothing about when leaves it, with its time zone.
	if status , reply := send( t , alice , zone , zoneBody( "House" , nil ) ); status != 200 || reply[ "alert_when" ] != "times" || len( reply[ "windows" ].( []any ) ) != 1 || reply[ "time_zone" ] != "America/New_York" { t.Fatalf( "%d %v" , status , reply ) }

	if status , reply := send( t , alice , zone , zoneBody( "House" , fiber.Map{ "alert_when": "started" , "watch_minutes": 90 } ) ); status != 200 || reply[ "watch_minutes" ] != 90.0 || reply[ "watch_until" ] != nil || len( reply[ "windows" ].( []any ) ) != 0 { t.Fatalf( "%d %v" , status , reply ) }
	if status , reply := send( t , alice , zone + "/watch" , fiber.Map{ "minutes": 90 } ); status != 200 || reply[ "watch_until" ] == nil { t.Fatalf( "%d %v" , status , reply ) }
	// Renamed, it is still watched. Told to alert at other times, it is not.
	if status , reply := send( t , alice , zone , zoneBody( "Home" , fiber.Map{ "alert_when": "started" } ) ); status != 200 || reply[ "watch_until" ] == nil { t.Fatalf( "%d %v" , status , reply ) }
	if status , reply := send( t , alice , zone , zoneBody( "Home" , fiber.Map{ "alert_when": "any" } ) ); status != 200 || reply[ "watch_until" ] != nil { t.Fatalf( "%d %v" , status , reply ) }
	if status , reply := send( t , alice , zone + "/watch" , fiber.Map{ "minutes": 5 } ); status != 200 || reply[ "watch_until" ] == nil { t.Fatalf( "%d %v" , status , reply ) }
	if status , reply := send( t , alice , zone + "/watch" , fiber.Map{ "minutes": 0 } ); status != 200 || reply[ "watch_until" ] != nil { t.Fatalf( "%d %v" , status , reply ) }

	if status , _ := send( t , bob , zone + "/watch" , fiber.Map{ "minutes": 5 } ); status != 404 { t.Fatal( status ) }
	if status , _ := send( t , alice , zone + "/watch" , fiber.Map{ "minutes": 1441 } ); status != 400 { t.Fatal( status ) }
	for _ , wrong := range []fiber.Map{ { "alert_when": "never" } , { "alert_when": "times" , "time_zone": "UTC" } , { "alert_when": "times" , "windows": windows } , { "alert_when": "started" , "watch_minutes": 1441 } } {
		if status , reply := send( t , alice , zone , zoneBody( "Home" , wrong ) ); status != 400 { t.Fatalf( "%v: %d %v" , wrong , status , reply ) }
	}
}
