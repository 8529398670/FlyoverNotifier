package routes

import (
	testing "testing"

	fiber "github.com/gofiber/fiber/v3"
)

func TestEachDeviceMovesOnlyItsOwnZone( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice := fixture.signIn( t , fixture.alice.ID )
	follow := func( name string , device string ) ( body fiber.Map ) {
		body = zoneBody( name , fiber.Map{ "shape": "follow" , "center": nil } )
		if device != "" { body[ "device_id" ] , body[ "device_name" ] = device , name + " device" }
		return
	}
	phone := make201( t , alice , "/api/zones" , follow( "Phone" , "phone-1" ) )
	make201( t , alice , "/api/zones" , follow( "Laptop" , "laptop-1" ) )
	make201( t , alice , "/api/zones" , follow( "Any" , "" ) )
	circle := zoneBody( "Home" , fiber.Map{ "device_id": "phone-1" } )
	make201( t , alice , "/api/zones" , circle )
	say := func( path string , body fiber.Map ) {
		t.Helper()
		if status , reply := send( t , alice , path , body ); status != 200 { t.Fatalf( "%d %v" , status , reply ) }
	}
	latitude := func( name string ) ( found any ) {
		row := rowsOf( t , alice , "/api/zones" , "zones" )[ name ]
		if position , ok := row[ "position" ].( map[ string ]any ); ok { found = position[ "lat" ] }
		if row[ "shape" ] == "follow" && row[ "waiting" ] != ( found == nil ) { t.Fatalf( "%v" , row ) }
		return
	}

	say( "/api/location" , fiber.Map{ "lat": 10 , "lon": 20 , "device_id": "phone-1" } )
	if latitude( "Phone" ) != 10.0 || latitude( "Laptop" ) != nil || latitude( "Any" ) != 10.0 || latitude( "Home" ) != nil { t.Fatal( "the phone moved the wrong zones" ) }
	say( "/api/location" , fiber.Map{ "lat": 30 , "lon": 20 , "device_id": "laptop-1" } )
	if latitude( "Phone" ) != 10.0 || latitude( "Laptop" ) != 30.0 || latitude( "Any" ) != 30.0 { t.Fatal( "the laptop moved the wrong zones" ) }

	// A change that says nothing about the device leaves it.
	say( "/api/zones/" + phone , follow( "Phone" , "" ) )
	rows := rowsOf( t , alice , "/api/zones" , "zones" )
	if rows[ "Phone" ][ "device_id" ] != "phone-1" || rows[ "Phone" ][ "device_name" ] != "Phone device" { t.Fatalf( "%v" , rows[ "Phone" ] ) }
	if rows[ "Home" ][ "device_id" ] != "" { t.Fatal( "a circle has a device" ) }

	say( "/api/location/forget" , fiber.Map{ "device_id": "laptop-1" } )
	if latitude( "Laptop" ) != nil || latitude( "Phone" ) != 10.0 { t.Fatal( "forgot the wrong device" ) }
	say( "/api/location/forget" , fiber.Map{} )
	if latitude( "Phone" ) != nil || latitude( "Any" ) != nil { t.Fatal( "a position was kept" ) }
}
