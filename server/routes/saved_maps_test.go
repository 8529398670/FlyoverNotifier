package routes

import (
	json "encoding/json"
	io "io"
	http "net/http"
	slices "slices"
	sort "sort"
	strings "strings"
	testing "testing"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	db "flyovernotifier/server/db"
	models "flyovernotifier/server/models"
)

// The box a test map opens on.
func mapView() ( view fiber.Map ) {
	view = fiber.Map{ "south": 41.5 , "west": -71.6 , "north": 42.6 , "east": -70.4 }
	return
}

func mapBody( name string , zone_ids []string , alert_ids []string ) ( body fiber.Map ) {
	// A list that is null is not a list: nothing picked is an empty one.
	if zone_ids == nil { zone_ids = []string{} }
	if alert_ids == nil { alert_ids = []string{} }
	body = fiber.Map{ "name": name , "view": mapView() , "zone_ids": zone_ids , "plane_alert_ids": alert_ids }
	return
}

// rawGet is a GET that keeps the reply as the browser would get it.
func rawGet( t *testing.T , client *browser , path string ) ( status int , text []byte ) {
	t.Helper()
	request , _ := http.NewRequest( http.MethodGet , path , nil )
	if client.cookie != "" { request.Header.Set( "Cookie" , client.cookie ) }
	response , err := client.fixture.app.Test( request , fiber.TestConfig{ Timeout: 10 * time.Second } )
	if err != nil { t.Fatal( err ) }
	text , _ = io.ReadAll( response.Body )
	status = response.StatusCode
	return
}

// idsOf is a list of ids in a reply, in order.
func idsOf( t *testing.T , value any ) ( ids []string ) {
	t.Helper()
	list , ok := value.( []any )
	if ok == false { t.Fatalf( "not a list: %v" , value ) }
	ids = []string{}
	for _ , each := range list { ids = append( ids , each.( string ) ) }
	return
}

// same is whether two lists have the same ids, in any order.
func same( one []string , other []string ) ( result bool ) {
	one , other = slices.Clone( one ) , slices.Clone( other )
	sort.Strings( one )
	sort.Strings( other )
	result = slices.Equal( one , other )
	return
}

// mapRows is one person's maps by name.
func mapRows( t *testing.T , client *browser ) ( rows map[ string ]map[ string ]any ) {
	t.Helper()
	rows = rowsOf( t , client , "/api/saved-maps" , "maps" )
	return
}

// signInTo is a browser signed in to an account of another instance, which it
// makes, with one person in it.
func ( fixture *authFixture ) signInTo( t *testing.T , instance_name string , person string ) ( client *browser , user *models.User , store *db.Store ) {
	t.Helper()
	manager := fixture.handlers.Instances
	instance , err := manager.Create( instance_name )
	if err != nil { t.Fatal( err ) }
	store , release , err := manager.Acquire( instance.IID )
	if err != nil { t.Fatal( err ) }
	t.Cleanup( release )
	if user , err = models.CreateUser( store , person , models.RoleUser ); err != nil { t.Fatal( err ) }
	login , err := models.IssueLoginToken( store , user.ID , time.Hour )
	if err != nil { t.Fatal( err ) }
	client = fixture.browser()
	if status , reply := client.post( t , "/api/login" , fiber.Map{ "credential": login } ); status != 200 { t.Fatalf( "login in %s: %d %v" , instance_name , status , reply ) }
	return
}

func TestSavedMapsPickZonesAndPlaneAlerts( t *testing.T ) {
	fixture := newAuthFixture( t )
	other , _ := models.CreateUser( fixture.store , "Bob" , models.RoleUser )
	alice , bob := fixture.signIn( t , fixture.alice.ID ) , fixture.signIn( t , other.ID )
	const list = "/api/saved-maps"
	home := make201( t , alice , "/api/zones" , zoneBody( "Home" , nil ) )
	work := make201( t , alice , "/api/zones" , zoneBody( "Work" , fiber.Map{ "center": fiber.Map{ "lat": 48.9 , "lon": 2.4 } , "quiet_from": "22:00" , "quiet_to": "07:00" , "time_zone": "Europe/Paris" , "sound": "cosmic" } ) )
	spotter := make201( t , alice , "/api/plane-alerts" , planeBody( fiber.Map{ "callsigns": []string{ "JIA*" } } ) )
	their_zone := make201( t , bob , "/api/zones" , zoneBody( "Theirs" , nil ) )
	their_alert := make201( t , bob , "/api/plane-alerts" , planeBody( fiber.Map{ "types": []string{ "C17" } } ) )
	zones_now := func() ( text string ) {
		all , err := models.ListZones( fixture.store , fixture.alice.ID )
		if err != nil { t.Fatal( err ) }
		raw , _ := json.Marshal( all )
		text = string( raw )
		return
	}
	// row is a map as the list shows it.
	row := func( name string ) ( found map[ string ]any ) { return mapRows( t , alice )[ name ] }

	// A new map is private, at an address that is its id.
	status , both := send( t , alice , list , mapBody( " Both " , []string{ home , work } , []string{ spotter } ) )
	if status != 201 || both[ "name" ] != "Both" || both[ "access" ] != "private" || both[ "ending" ] != both[ "id" ] || both[ "path" ] != "/m/" + both[ "id" ].( string ) { t.Fatalf( "%d %v" , status , both ) }
	if both[ "view" ].( map[ string ]any )[ "west" ] != -71.6 || same( idsOf( t , both[ "zone_ids" ] ) , []string{ home , work } ) == false || same( idsOf( t , both[ "plane_alert_ids" ] ) , []string{ spotter } ) == false { t.Fatalf( "%v" , both )  }
	both_id := both[ "id" ].( string )
	// One zone can be on two maps. With nothing picked, a map has empty lists, not none.
	status , only := send( t , alice , list , mapBody( "Home only" , []string{ home , home } , nil ) )
	if status != 201 || same( idsOf( t , only[ "zone_ids" ] ) , []string{ home } ) == false || len( only[ "plane_alert_ids" ].( []any ) ) != 0 { t.Fatalf( "%d %v" , status , only ) }
	only_id := only[ "id" ].( string )
	status , listed := alice.do( t , http.MethodGet , list , nil )
	if rows := listed[ "maps" ].( []any ); status != 200 || len( rows ) != 2 || rows[ 0 ].( map[ string ]any )[ "name" ] != "Both" || listed[ "max" ] != float64( models.MaxSavedMapsPerUser ) { t.Fatalf( "%d %v" , status , listed ) }
	if theirs := mapRows( t , bob ); len( theirs ) != 0 { t.Fatalf( "someone else's maps: %v" , theirs ) }

	// A change replaces the name, the view and both lists.
	moved := mapBody( "Renamed" , []string{ work } , []string{} )
	moved[ "view" ] = fiber.Map{ "south": 10.0 , "west": 170.0 , "north": 20.0 , "east": -170.0 }
	status , changed := send( t , alice , list + "/" + both_id , moved )
	if status != 200 || changed[ "name" ] != "Renamed" || changed[ "view" ].( map[ string ]any )[ "east" ] != -170.0 || same( idsOf( t , changed[ "zone_ids" ] ) , []string{ work } ) == false || len( changed[ "plane_alert_ids" ].( []any ) ) != 0 { t.Fatalf( "%d %v" , status , changed ) }
	if status , _ = send( t , alice , list + "/" + both_id , mapBody( "Both" , []string{ home , work } , []string{ spotter } ) ); status != 200 { t.Fatal( status ) }

	// One zone or plane alert at a time.
	item := func( id string , body fiber.Map ) ( int , map[ string ]any ) { return send( t , alice , list + "/" + id + "/items" , body ) }
	if status , reply := item( both_id , fiber.Map{ "zone_id": home , "on": false } ); status != 200 || same( idsOf( t , reply[ "zone_ids" ] ) , []string{ work } ) == false || len( reply[ "plane_alert_ids" ].( []any ) ) != 1 { t.Fatalf( "%d %v" , status , reply ) }
	if status , reply := item( both_id , fiber.Map{ "plane_alert_id": spotter , "on": false } ); status != 200 || len( reply[ "plane_alert_ids" ].( []any ) ) != 0 { t.Fatalf( "%d %v" , status , reply ) }
	if status , reply := item( both_id , fiber.Map{ "zone_id": home , "on": true } ); status != 200 || same( idsOf( t , reply[ "zone_ids" ] ) , []string{ home , work } ) == false { t.Fatalf( "%d %v" , status , reply ) }
	// On twice is on once.
	if status , reply := item( both_id , fiber.Map{ "zone_id": home , "on": true } ); status != 200 || len( reply[ "zone_ids" ].( []any ) ) != 2 { t.Fatalf( "%d %v" , status , reply ) }
	if status , reply := item( both_id , fiber.Map{ "plane_alert_id": spotter , "on": true } ); status != 200 || same( idsOf( t , reply[ "plane_alert_ids" ] ) , []string{ spotter } ) == false { t.Fatalf( "%d %v" , status , reply ) }

	// What is wrong with a map is 400, and with what it is about 404.
	for name , wrong := range map[ string ]fiber.Map{
		"no name": mapBody( "" , nil , nil ) , "a blank name": mapBody( "   " , nil , nil ) , "a name too long": mapBody( strings.Repeat( "n" , 81 ) , nil , nil ),
		"south above north": { "name": "X" , "view": fiber.Map{ "south": 43.0 , "west": -71.0 , "north": 42.0 , "east": -70.0 } },
		"no width":          { "name": "X" , "view": fiber.Map{ "south": 41.0 , "west": -71.0 , "north": 42.0 , "east": -71.0 } },
		"off the world":     { "name": "X" , "view": fiber.Map{ "south": 41.0 , "west": -71.0 , "north": 92.0 , "east": -70.0 } },
		"no view":           { "name": "X" },
	} {
		if status , reply := send( t , alice , list , wrong ); status != 400 { t.Errorf( "create, %s: %d %v" , name , status , reply ) }
		if status , reply := send( t , alice , list + "/" + both_id , wrong ); status != 400 { t.Errorf( "change, %s: %d %v" , name , status , reply ) }
	}
	for name , wrong := range map[ string ]fiber.Map{ "both" : { "zone_id": home , "plane_alert_id": spotter , "on": true } , "neither": { "on": true } } {
		if status , reply := item( both_id , wrong ); status != 400 { t.Errorf( "an item with %s ids: %d %v" , name , status , reply ) }
	}
	for name , wrong := range map[ string ]fiber.Map{
		"someone else's zone": mapBody( "X" , []string{ their_zone } , nil ) , "someone else's plane alert": mapBody( "X" , nil , []string{ their_alert } ),
		"no such zone": mapBody( "X" , []string{ "nope" } , nil ) , "a plane alert as a zone": mapBody( "X" , []string{ spotter } , nil ),
	} {
		if status , reply := send( t , alice , list , wrong ); status != 404 { t.Errorf( "create, %s: %d %v" , name , status , reply ) }
		if status , reply := send( t , alice , list + "/" + both_id , wrong ); status != 404 { t.Errorf( "change, %s: %d %v" , name , status , reply ) }
	}
	for name , wrong := range map[ string ]fiber.Map{ "someone else's zone": { "zone_id": their_zone , "on": true } , "someone else's plane alert": { "plane_alert_id": their_alert , "on": true } , "off, too": { "zone_id": their_zone , "on": false } } {
		if status , reply := item( both_id , wrong ); status != 404 { t.Errorf( "an item, %s: %d %v" , name , status , reply ) }
	}
	if reply := row( "Both" ); same( idsOf( t , reply[ "zone_ids" ] ) , []string{ home , work } ) == false { t.Fatalf( "a refused change got through: %v" , reply ) }
	// Someone else's map, and one that is not there, are the same to everybody.
	for _ , id := range []string{ both_id , "nope" } {
		for path , body := range map[ string ]fiber.Map{
			list + "/" + id: mapBody( "X" , nil , nil ) , list + "/" + id + "/items": { "zone_id": their_zone , "on": true } , list + "/" + id + "/delete": {} ,
			list + "/" + id + "/restore": {} , list + "/" + id + "/link": { "access": "anyone" , "ending": "bobs-grab" },
		} {
			if status , reply := send( t , bob , path , body ); status != 404 { t.Errorf( "%s: %d %v" , path , status , reply ) }
		}
	}
	if status , _ := send( t , alice , list + "/nope" , mapBody( "X" , nil , nil ) ); status != 404 { t.Errorf( "no such map: %d" , status ) }

	// Which map a look at the aircraft is about is the caller's own.
	if status , reply := alice.do( t , http.MethodGet , "/api/aircraft?map_id=" + both_id , nil ); status != 200 { t.Fatalf( "own map: %d %v" , status , reply ) }
	for _ , id := range []string{ both_id , "nope" } {
		if status , _ := bob.do( t , http.MethodGet , "/api/aircraft?map_id=" + id , nil ); status != 404 { t.Errorf( "aircraft, map %s: %d" , id , status ) }
	}

	// Deleting a map leaves its zones and plane alerts, and their settings, as they were.
	before := zones_now()
	if status , _ := send( t , alice , list + "/" + both_id + "/delete" , fiber.Map{} ); status != 200 { t.Fatal( status ) }
	if rows := mapRows( t , alice ); len( rows ) != 1 || rows[ "Home only" ] == nil { t.Fatalf( "%v" , rows ) }
	if zones_now() != before { t.Fatal( "deleting a map changed a zone" ) }
	if zones := rowsOf( t , alice , "/api/zones" , "zones" ); len( zones ) != 2 || zones[ "Work" ][ "sound" ] != "cosmic" || zones[ "Work" ][ "quiet_from" ] != "22:00" { t.Fatalf( "%v" , zones ) }
	if alerts := rowsOf( t , alice , "/api/plane-alerts" , "plane_alerts" ); len( alerts ) != 1 { t.Fatalf( "%v" , alerts ) }
	for path , body := range map[ string ]fiber.Map{ list + "/" + both_id: mapBody( "X" , nil , nil ) , list + "/" + both_id + "/items": { "zone_id": home , "on": false } , list + "/" + both_id + "/delete": {} , list + "/" + both_id + "/link": { "access": "anyone" } } {
		if status , reply := send( t , alice , path , body ); status != 404 { t.Errorf( "deleted, %s: %d %v" , path , status , reply ) }
	}
	if status , _ := alice.do( t , http.MethodGet , "/api/aircraft?map_id=" + both_id , nil ); status != 404 { t.Errorf( "aircraft on a deleted map: %d" , status ) }
	if status , _ := send( t , bob , list + "/" + both_id + "/restore" , fiber.Map{} ); status != 404 { t.Fatalf( "someone else restored it: %d" , status ) }
	if status , _ := send( t , alice , list + "/" + both_id + "/restore" , fiber.Map{} ); status != 200 { t.Fatal( status ) }
	if reply := row( "Both" ); same( idsOf( t , reply[ "zone_ids" ] ) , []string{ home , work } ) == false || same( idsOf( t , reply[ "plane_alert_ids" ] ) , []string{ spotter } ) == false { t.Fatalf( "%v" , reply ) }
	if zones_now() != before { t.Fatal( "restoring a map changed a zone" ) }

	// A zone that is deleted leaves the lists it is on, and is not lost: a
	// change to the map meanwhile keeps it, and restoring the zone puts it back.
	if status , _ := send( t , alice , "/api/zones/" + home + "/delete" , fiber.Map{} ); status != 200 { t.Fatal( status ) }
	if reply := row( "Both" ); same( idsOf( t , reply[ "zone_ids" ] ) , []string{ work } ) == false { t.Fatalf( "%v" , reply ) }
	if reply := row( "Home only" ); len( reply[ "zone_ids" ].( []any ) ) != 0 { t.Fatalf( "%v" , reply ) }
	if status , reply := send( t , alice , list + "/" + both_id , mapBody( "Both, changed" , []string{ work } , []string{ spotter } ) ); status != 200 || same( idsOf( t , reply[ "zone_ids" ] ) , []string{ work } ) == false { t.Fatalf( "%d %v" , status , reply ) }
	if status , reply := item( both_id , fiber.Map{ "zone_id": home , "on": true } ); status != 404 { t.Fatalf( "a deleted zone put on a map: %d %v" , status , reply ) }
	if status , _ := send( t , alice , "/api/zones/" + home + "/restore" , fiber.Map{} ); status != 200 { t.Fatal( status ) }
	if reply := row( "Both, changed" ); same( idsOf( t , reply[ "zone_ids" ] ) , []string{ home , work } ) == false { t.Fatalf( "the zone is not back on the map it was changed on: %v" , reply ) }
	if reply := row( "Home only" ); same( idsOf( t , reply[ "zone_ids" ] ) , []string{ home } ) == false { t.Fatalf( "the zone is not back: %v" , reply ) }
	// So is a plane alert.
	if status , _ := send( t , alice , "/api/plane-alerts/" + spotter + "/delete" , fiber.Map{} ); status != 200 { t.Fatal( status ) }
	if reply := row( "Both, changed" ); len( reply[ "plane_alert_ids" ].( []any ) ) != 0 { t.Fatalf( "%v" , reply ) }
	if status , _ := send( t , alice , "/api/plane-alerts/" + spotter + "/restore" , fiber.Map{} ); status != 200 { t.Fatal( status ) }
	if reply := row( "Both, changed" ); same( idsOf( t , reply[ "plane_alert_ids" ] ) , []string{ spotter } ) == false { t.Fatalf( "%v" , reply ) }
	if only_row := row( "Home only" ); only_row[ "id" ] != only_id { t.Fatalf( "%v" , only_row ) }
}

// seen is the status a browser gets for a path.
func seen( t *testing.T , client *browser , path string ) ( status int ) {
	t.Helper()
	status , _ = rawGet( t , client , path )
	return
}

func TestAMapsAddressIsOneMapsOnTheWholeServer( t *testing.T ) {
	fixture := newAuthFixture( t )
	other , _ := models.CreateUser( fixture.store , "Bob" , models.RoleUser )
	alice , bob , out := fixture.signIn( t , fixture.alice.ID ) , fixture.signIn( t , other.ID ) , fixture.browser()
	carol , _ , _ := fixture.signInTo( t , "Elsewhere" , "Carol" )
	control , scope := fixture.handlers.Instances.Control() , fixture.store.Scope()
	make_map := func( client *browser , name string ) ( id string ) { return make201( t , client , "/api/saved-maps" , mapBody( name , nil , nil ) ) }
	a , b , c := make_map( alice , "A" ) , make_map( bob , "B" ) , make_map( carol , "C" )
	share := func( client *browser , id string , body fiber.Map ) ( status int , reply map[ string ]any ) {
		t.Helper()
		return send( t , client , "/api/saved-maps/" + id + "/link" , body )
	}
	opens := func( ending string ) ( status int ) {
		t.Helper()
		status = seen( t , out , "/api/shared-maps/" + ending )
		if again := seen( t , out , "/api/shared-maps/" + ending + "/aircraft" ); again != status { t.Errorf( "%s: the map %d, its aircraft %d" , ending , status , again ) }
		return
	}
	ending_of := func( client *browser , name string ) ( ending any ) { return mapRows( t , client )[ name ][ "ending" ] }

	// The ending is cleaned, and the address opens the map.
	status , reply := share( alice , a , fiber.Map{ "access": "anyone" , "ending": " My-Map-1 " } )
	if status != 200 || reply[ "ending" ] != "my-map-1" || reply[ "path" ] != "/m/my-map-1" || reply[ "access" ] != "anyone" { t.Fatalf( "%d %v" , status , reply ) }
	if ending_of( alice , "A" ) != "my-map-1" || opens( "my-map-1" ) != 200 { t.Fatal( "the address does not open the map" ) }
	// Saying the same again is not a clash with itself, and leaving it out keeps it.
	if status , reply = share( alice , a , fiber.Map{ "access": "anyone" , "ending": "my-map-1" } ); status != 200 || reply[ "ending" ] != "my-map-1" { t.Fatalf( "%d %v" , status , reply ) }
	if status , reply = share( alice , a , fiber.Map{ "access": "anyone" } ); status != 200 || reply[ "ending" ] != "my-map-1" { t.Fatalf( "%d %v" , status , reply ) }

	for name , wrong := range map[ string ]fiber.Map{
		"too short": { "access": "anyone" , "ending": "ab" } , "41 characters": { "access": "anyone" , "ending": strings.Repeat( "a" , 41 ) },
		"a space": { "access": "anyone" , "ending": "my map" } , "a leading dash": { "access": "anyone" , "ending": "-map" } , "a trailing dash": { "access": "anyone" , "ending": "map-" },
		"an underscore": { "access": "anyone" , "ending": "my_map" } , "a dot": { "access": "anyone" , "ending": "my.map" } , "a slash": { "access": "anyone" , "ending": "my/map" },
		"a letter with an accent": { "access": "anyone" , "ending": "caf\u00e9" } , "only spaces": { "access": "anyone" , "ending": "   " },
		"no such access": { "access": "public" , "ending": "fine-ending" } , "no access": { "ending": "fine-ending" },
	} {
		if status , reply = share( alice , a , wrong ); status != 400 { t.Errorf( "%s: %d %v" , name , status , reply ) }
	}
	if ending_of( alice , "A" ) != "my-map-1" || opens( "my-map-1" ) != 200 { t.Fatal( "a refused ending changed the address" ) }
	// The shortest and the longest that are allowed.
	long := strings.Repeat( "b" , 40 )
	if status , reply = share( bob , b , fiber.Map{ "access": "anyone" , "ending": long } ); status != 200 || reply[ "ending" ] != long { t.Fatalf( "40 characters: %d %v" , status , reply ) }
	if status , reply = share( carol , c , fiber.Map{ "access": "anyone" , "ending": "c-3" } ); status != 200 || reply[ "ending" ] != "c-3" { t.Fatalf( "3 characters: %d %v" , status , reply ) }

	// An ending someone uses is taken, also by someone in another instance, and in any case.
	for name , client := range map[ string ]*browser{ "the same instance": bob , "another instance": carol } {
		id := map[ string ]string{ "the same instance": b , "another instance": c }[ name ]
		if status , reply = share( client , id , fiber.Map{ "access": "anyone" , "ending": "MY-MAP-1" } ); status != 409 { t.Errorf( "%s: %d %v" , name , status , reply ) }
	}
	if ending_of( bob , "B" ) != long { t.Fatal( "a refused claim changed the address" ) }
	// It is still taken while its map is deleted and can be restored.
	if status , _ = send( t , alice , "/api/saved-maps/" + a + "/delete" , fiber.Map{} ); status != 200 { t.Fatal( status ) }
	if status , reply = share( bob , b , fiber.Map{ "access": "anyone" , "ending": "my-map-1" } ); status != 409 { t.Fatalf( "taken by a deleted map: %d %v" , status , reply ) }
	if opens( "my-map-1" ) != 404 { t.Fatal( "a deleted map opens" ) }
	if status , _ = send( t , alice , "/api/saved-maps/" + a + "/restore" , fiber.Map{} ); status != 200 { t.Fatal( status ) }
	if row := mapRows( t , alice )[ "A" ]; row[ "ending" ] != "my-map-1" || row[ "access" ] != "anyone" || opens( "my-map-1" ) != 200 { t.Fatalf( "not as it was: %v" , row ) }

	// After a rename the old address answers 404 at once, and someone else can take it.
	if status , reply = share( alice , a , fiber.Map{ "access": "anyone" , "ending": "my-map-2" } ); status != 200 || reply[ "ending" ] != "my-map-2" { t.Fatalf( "%d %v" , status , reply ) }
	if opens( "my-map-1" ) != 404 || opens( "my-map-2" ) != 200 { t.Fatal( "the old address still opens, or the new one does not" ) }
	if status , reply = share( bob , b , fiber.Map{ "access": "anyone" , "ending": "my-map-1" } ); status != 200 { t.Fatalf( "taking a freed ending: %d %v" , status , reply ) }
	if opens( "my-map-1" ) != 200 || opens( long ) != 404 { t.Fatal( "the freed ending does not open the other map, or the one it left still does" ) }
	if body := func() string { _ , text := rawGet( t , out , "/api/shared-maps/my-map-1" ); return string( text ) }(); strings.Contains( body , `"name":"B"` ) == false { t.Fatalf( "my-map-1 opens the wrong map: %s" , body ) }
	if status , reply = share( alice , a , fiber.Map{ "access": "anyone" , "ending": "my-map-1" } ); status != 409 { t.Fatalf( "taking it back: %d %v" , status , reply ) }
	if status , reply = share( carol , c , fiber.Map{ "access": "anyone" , "ending": long } ); status != 200 { t.Fatalf( "taking the 40 characters: %d %v" , status , reply ) }
	if _ , held , _ := models.MapAt( control , "my-map-1" ); held != b { t.Fatalf( "control says %q" , held ) }

	// An empty ending is a new random one, and the old address stops.
	status , reply = share( alice , a , fiber.Map{ "access": "anyone" , "ending": "" } )
	random , _ := reply[ "ending" ].( string )
	if status != 200 || len( random ) != 16 || random == "my-map-2" || reply[ "path" ] != "/m/" + random { t.Fatalf( "%d %v" , status , reply )  }
	if opens( "my-map-2" ) != 404 || opens( random ) != 200 { t.Fatal( "a new random ending did not replace the old" ) }
	if _ , held , _ := models.MapAt( control , "my-map-2" ); held != "" { t.Fatalf( "the old ending is still held for %q" , held ) }

	// What control keeps for an ending that its map does not agree with is left over: it can be taken.
	for ending , entry := range map[ string ][]string{ "stale-one": { scope , "no-such-map" } , "stale-two": { scope , b } , "stale-three": { "nowhere" , "m" } } {
		if err := models.SetMapAt( control , ending , entry[ 0 ] , entry[ 1 ] ); err != nil { t.Fatal( err ) }
	}
	if opens( "stale-one" ) != 404 || opens( "stale-two" ) != 404 || opens( "stale-three" ) != 404 { t.Fatal( "a left-over entry opens something" ) }
	for _ , ending := range []string{ "stale-one" , "stale-two" , "stale-three" } {
		if status , reply = share( alice , a , fiber.Map{ "access": "anyone" , "ending": ending } ); status != 200 || reply[ "ending" ] != ending { t.Errorf( "%s: %d %v" , ending , status , reply ) }
		if opens( ending ) != 200 { t.Errorf( "%s does not open the map it was claimed for" , ending ) }
	}
	if opens( "my-map-1" ) != 200 { t.Fatal( "claiming left-over entries took the other map's own address" ) }

	// An instance that is archived may come back with its maps: its endings stay taken.
	gone , _ , gone_store := fixture.signInTo( t , "Gone" , "Gina" )
	gone_map := make_map( gone , "Gone map" )
	if status , reply = share( gone , gone_map , fiber.Map{ "access": "anyone" , "ending": "gone-map" } ); status != 200 { t.Fatalf( "%d %v" , status , reply ) }
	if opens( "gone-map" ) != 200 { t.Fatal( "the other instance's map does not open" ) }
	if err := fixture.handlers.Instances.Archive( gone_store.Scope() ); err != nil { t.Fatal( err ) }
	if status , reply = share( alice , a , fiber.Map{ "access": "anyone" , "ending": "gone-map" } ); status != 409 { t.Fatalf( "taken by an archived instance: %d %v" , status , reply ) }
	if opens( "gone-map" ) != 404 { t.Fatal( "a map of an archived instance opens" ) }
	if err := fixture.handlers.Instances.Restore( gone_store.Scope() ); err != nil { t.Fatal( err ) }
	if opens( "gone-map" ) != 200 { t.Fatal( "the restored instance's map does not open" ) }
}

// An account copied from another (the portal's "Duplicate a person" and
// "Import data from someone") gets maps that point at its own copies.
func TestCopyingAnAccountCopiesItsMapsOntoTheCopies( t *testing.T ) {
	fixture := newAuthFixture( t )
	pia , _ := models.CreateUser( fixture.store , "Pia" , models.RoleAdmin )
	target , _ := models.CreateUser( fixture.store , "Bob" , models.RoleUser )
	admin , alice , bob , out := fixture.signIn( t , pia.ID ) , fixture.signIn( t , fixture.alice.ID ) , fixture.signIn( t , target.ID ) , fixture.browser()
	z1 := make201( t , alice , "/api/zones" , zoneBody( "Z1" , nil ) )
	z2 := make201( t , alice , "/api/zones" , zoneBody( "Z2" , fiber.Map{ "center": fiber.Map{ "lat": 48.9 , "lon": 2.4 } } ) )
	z3 := make201( t , alice , "/api/zones" , zoneBody( "Z3" , fiber.Map{ "center": fiber.Map{ "lat": 49.9 , "lon": 2.9 } } ) )
	p1 := make201( t , alice , "/api/plane-alerts" , planeBody( fiber.Map{ "name" : "P1" , "callsigns": []string{ "JIA*" } , "zone_id": z1 } ) )
	m := make201( t , alice , "/api/saved-maps" , mapBody( "M" , []string{ z1 , z2 , z3 } , []string{ p1 } ) )
	m2 := make201( t , alice , "/api/saved-maps" , mapBody( "M2" , []string{ z1 } , nil ) )
	share( t , alice , m , models.MapAnyone , "orig-end" )
	if status , _ := send( t , alice , "/api/zones/" + z3 + "/delete" , fiber.Map{} ); status != 200 { t.Fatal( status ) }

	copy_from := func() {
		t.Helper()
		if status , reply := send( t , admin , "/api/admin/users/" + idText( target.ID ) + "/copy-from" , fiber.Map{ "from_user_id": fixture.alice.ID } ); status != 200 { t.Fatalf( "copy: %d %v" , status , reply ) }
	}
	// owns is whether a zone or plane alert in the database is the person's.
	owns := func( bucket string , id string , user_id uint64 ) ( result bool ) {
		t.Helper()
		var record struct { UserID uint64 `json:"user_id"` }
		result = fixture.store.Get( bucket , []byte( id ) , &record ) == nil && record.UserID == user_id
		return
	}
	copy_from()

	maps := mapRows( t , bob )
	copied , second := maps[ "M" ] , maps[ "M2" ]
	if len( maps ) != 2 || copied == nil || second == nil { t.Fatalf( "%v" , maps )  }
	zones , alerts := rowsOf( t , bob , "/api/zones" , "zones" ) , rowsOf( t , bob , "/api/plane-alerts" , "plane_alerts" )
	bobs_z1 , bobs_z2 , bobs_p1 := zones[ "Z1" ][ "id" ].( string ) , zones[ "Z2" ][ "id" ].( string ) , alerts[ "P1" ][ "id" ].( string )
	// It lists the copies, and not the zone that was deleted.
	if same( idsOf( t , copied[ "zone_ids" ] ) , []string{ bobs_z1 , bobs_z2 } ) == false || same( idsOf( t , copied[ "plane_alert_ids" ] ) , []string{ bobs_p1 } ) == false { t.Fatalf( "%v, zones %v" , copied , zones ) }
	if same( idsOf( t , second[ "zone_ids" ] ) , []string{ bobs_z1 } ) == false || len( second[ "plane_alert_ids" ].( []any ) ) != 0 { t.Fatalf( "%v" , second )  }
	if bobs_z1 == z1 || bobs_z2 == z2 || bobs_p1 == p1 || copied[ "id" ] == m || second[ "id" ] == m2 { t.Fatal( "the copies have the ids of what they are copies of" ) }
	// Nothing on a copied map is the other person's, also what is deleted and is not shown.
	stored , err := models.ListSavedMaps( fixture.store , target.ID )
	if err != nil || len( stored ) != 2 { t.Fatalf( "%v %v" , stored , err ) }
	for _ , each := range stored {
		for _ , id := range each.ZoneIDs { if owns( db.BucketZones , id , target.ID ) == false { t.Errorf( "%s lists a zone that is not the copy's: %s" , each.Name , id ) } }
		for _ , id := range each.PlaneAlertIDs { if owns( db.BucketPlaneAlerts , id , target.ID ) == false { t.Errorf( "%s lists a plane alert that is not the copy's: %s" , each.Name , id ) } }
	}
	if alerts[ "P1" ][ "zone_id" ] != bobs_z1 { t.Errorf( "the plane alert is about %v, not the copy of its zone" , alerts[ "P1" ][ "zone_id" ] ) }
	// The copy starts private, at an address of its own, and the original keeps its own.
	for name , each := range maps {
		if each[ "access" ] != "private" || each[ "ending" ] != each[ "id" ] || each[ "ending" ] == "orig-end" { t.Errorf( "%s: %v" , name , each ) }
		if status , _ := rawGet( t , out , "/api/shared-maps/" + each[ "ending" ].( string ) ); status != 404 { t.Errorf( "%s opens for a stranger: %d" , name , status ) }
	}
	if status , text := rawGet( t , out , "/api/shared-maps/orig-end" ); status != 200 || strings.Contains( string( text ) , `"name":"M"` ) == false { t.Fatalf( "the original: %d %s" , status , text ) }
	original := mapRows( t , alice )
	if len( original ) != 2 || original[ "M" ][ "ending" ] != "orig-end" || original[ "M" ][ "access" ] != "anyone" || original[ "M2" ][ "id" ] != m2 || same( idsOf( t , original[ "M" ][ "zone_ids" ] ) , []string{ z1 , z2 } ) == false { t.Fatalf( "the original changed: %v" , original ) }
	// The deleted zone is still the original's, and comes back on its map.
	if status , _ := send( t , alice , "/api/zones/" + z3 + "/restore" , fiber.Map{} ); status != 200 { t.Fatal( status ) }
	if same( idsOf( t , mapRows( t , alice )[ "M" ][ "zone_ids" ] ) , []string{ z1 , z2 , z3 } ) == false { t.Fatalf( "%v" , mapRows( t , alice )[ "M" ] ) }

	// Copied again, the second copy points at the second copy of the zones.
	copy_from()
	again := mapRows( t , bob )
	if len( again ) != 4 { t.Fatalf( "%v" , again ) }
	first := map[ string ]bool{ bobs_z1: true , bobs_z2: true }
	for name , each := range again {
		if name == "M" || name == "M2" { continue }
		if strings.HasPrefix( name , "M2" ) == false && strings.HasPrefix( name , "M" ) == false { t.Fatalf( "%s" , name ) }
		for _ , id := range idsOf( t , each[ "zone_ids" ] ) {
			if first[ id ] { t.Errorf( "%s is on a map of the first copy: %s" , name , id ) }
			if owns( db.BucketZones , id , target.ID ) == false { t.Errorf( "%s: %s is not bob's" , name , id ) }
		}
		if each[ "access" ] != "private" || each[ "ending" ] != each[ "id" ] { t.Errorf( "%s: %v" , name , each ) }
	}
}
