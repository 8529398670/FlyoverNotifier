package routes

import (
	testing "testing"

	fiber "github.com/gofiber/fiber/v3"

	models "flyovernotifier/server/models"
)

func TestAZoneAlertsWhileYouAreThere( t *testing.T ) {
	fixture := newAuthFixture( t )
	other , _ := models.CreateUser( fixture.store , "Bob" , models.RoleUser )
	alice , bob := fixture.signIn( t , fixture.alice.ID ) , fixture.signIn( t , other.ID )
	home := make201( t , alice , "/api/zones" , zoneBody( "Home" , fiber.Map{ "alert_when": "there" } ) )
	work := make201( t , alice , "/api/zones" , zoneBody( "Work" , fiber.Map{ "alert_when": "there" , "there_on": "arrive" , "there_seconds": 0 , "there_keep_gps": true , "center": fiber.Map{ "lat": 48.95 , "lon": 2.35 } } ) )
	follow := func( name string , device string ) {
		make201( t , alice , "/api/zones" , zoneBody( name , fiber.Map{ "shape": "follow" , "center": nil , "device_id": device } ) )
	}
	follow( "Phone" , "phone" )
	follow( "Laptop" , "laptop" )
	follow( "Any" , "" )
	rows := func() ( found map[ string ]map[ string ]any ) { found = rowsOf( t , alice , "/api/zones" , "zones" ); return }
	say := func( path string , body fiber.Map ) ( reply map[ string ]any ) {
		t.Helper()
		status , reply := send( t , alice , path , body )
		if status != 200 { t.Fatalf( "%s: %d %v" , path , status , reply ) }
		return
	}
	paused := func( step string , phone string , laptop string , any_device string ) {
		t.Helper()
		found := rows()
		for name , want := range map[ string ]string{ "Phone": phone , "Laptop": laptop , "Any": any_device } {
			if found[ name ][ "paused_by" ] != want { t.Fatalf( "%s: %s is paused by %q, not %q" , step , name , found[ name ][ "paused_by" ] , want ) }
		}
	}

	first := rows()
	if row := first[ "Home" ]; row[ "there_on" ] != "enter" || row[ "there_distance_m" ] != 61.0 || row[ "there_seconds" ] != 10.0 || row[ "there_keep_gps" ] != false || row[ "arrived_at" ] != nil { t.Fatalf( "%v" , row ) }
	if row := first[ "Work" ]; row[ "there_on" ] != "arrive" || row[ "there_seconds" ] != 0.0 || row[ "there_keep_gps" ] != true { t.Fatalf( "%v" , row ) }

	// Only checked: the zone switches over and nothing follows.
	at_home := fiber.Map{ "lat": 48.85 , "lon": 2.35 , "device_id": "phone" , "accuracy_m": 12.5 , "check_only": true }
	if reply := say( "/api/location" , at_home ); reply[ "zone_id" ] != home || reply[ "zone_name" ] != "Home" || reply[ "arrived" ] != true { t.Fatalf( "%v" , reply ) }
	if found := rows(); found[ "Home" ][ "arrived_at" ] == nil || found[ "Phone" ][ "position" ] != nil { t.Fatalf( "%v" , found ) }
	paused( "at home" , home , "" , home )
	if reply := say( "/api/location" , at_home ); reply[ "zone_id" ] != home || reply[ "arrived" ] != false { t.Fatalf( "%v" , reply ) }

	// The page closes: it is still there. Renamed too, but not moved.
	say( "/api/location/forget" , fiber.Map{} )
	if reply := say( "/api/zones/" + home , zoneBody( "Home" , fiber.Map{ "lead_minutes": 5 } ) ); reply[ "arrived_at" ] == nil || reply[ "alert_when" ] != "there" { t.Fatalf( "%v" , reply ) }
	if reply := say( "/api/zones/" + home , zoneBody( "Home" , fiber.Map{ "radius_m": 900 } ) ); reply[ "arrived_at" ] != nil { t.Fatalf( "%v" , reply ) }
	if reply := say( "/api/location" , at_home ); reply[ "arrived" ] != true { t.Fatalf( "%v" , reply ) }

	// On to work, which leaves the others on.
	at_work := fiber.Map{ "lat": 48.95 , "lon": 2.35 , "device_id": "phone" }
	if reply := say( "/api/location" , at_work ); reply[ "zone_id" ] != work { t.Fatalf( "%v" , reply ) }
	if found := rows(); found[ "Home" ][ "arrived_at" ] != nil || found[ "Work" ][ "arrived_at" ] == nil || found[ "Phone" ][ "position" ] == nil { t.Fatalf( "%v" , found ) }
	paused( "at work" , "" , "" , "" )

	// Said to have left, it stays off while the phone is still there.
	if status , _ := send( t , bob , "/api/zones/" + work + "/leave" , fiber.Map{} ); status != 404 { t.Fatal( status ) }
	if reply := say( "/api/zones/" + work + "/leave" , fiber.Map{} ); reply[ "arrived_at" ] != nil { t.Fatalf( "%v" , reply ) }
	if reply := say( "/api/location" , at_work ); reply[ "zone_id" ] != "" { t.Fatalf( "%v" , reply ) }

	// Switched off, a zone pauses nothing.
	say( "/api/location" , at_home )
	paused( "home again" , home , "" , home )
	say( "/api/zones/" + home , zoneBody( "Home" , fiber.Map{ "radius_m": 900 , "enabled": false } ) )
	paused( "off" , "" , "" , "" )

	for _ , wrong := range []fiber.Map{ { "there_on": "near" } , { "there_distance_m": 5 } , { "there_seconds": 601 } , { "shape": "follow" } } {
		wrong[ "alert_when" ] = "there"
		if status , reply := send( t , alice , "/api/zones/" + home , zoneBody( "Home" , wrong ) ); status != 400 { t.Fatalf( "%v: %d %v" , wrong , status , reply ) }
	}
	// Nobody has arrived at a copy of someone else's zone.
	say( "/api/zones/" + home , zoneBody( "Home" , nil ) )
	say( "/api/location" , at_home )
	zones , _ := models.ListZones( fixture.store , fixture.alice.ID )
	for _ , zone := range zones {
		if zone.ID != home { continue }
		zone.ID , zone.UserID = "copied" , other.ID
		if err := fixture.store.Put( "zones" , []byte( zone.ID ) , zone ); err != nil { t.Fatal( err ) }
	}
	if row := rowsOf( t , bob , "/api/zones" , "zones" )[ "Home" ]; row[ "alert_when" ] != "there" || row[ "arrived_at" ] != nil { t.Fatalf( "%v" , row ) }
}
