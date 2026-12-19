package routes

import (
	testing "testing"

	fiber "github.com/gofiber/fiber/v3"

	models "flyovernotifier/server/models"
)

func planeBody( changes fiber.Map ) ( body fiber.Map ) {
	body = fiber.Map{ "distance_m": 40000 , "enabled": true , "push": true , "pushover": false , "ipb": false }
	for field , value := range changes { body[ field ] = value }
	return
}

func TestPlaneAlertsAreOnesOwn( t *testing.T ) {
	fixture := newAuthFixture( t )
	other , _ := models.CreateUser( fixture.store , "Bob" , models.RoleUser )
	alice , bob := fixture.signIn( t , fixture.alice.ID ) , fixture.signIn( t , other.ID )
	zone_id := make201( t , alice , "/api/zones" , zoneBody( "Home" , nil ) )
	const list = "/api/plane-alerts"

	id := make201( t , alice , list , planeBody( fiber.Map{ "callsigns": []string{ " jia* " , "JIA*" , "" } , "classes": []string{ "helicopter" } , "zone_id": zone_id } ) )
	row := rowsOf( t , alice , list , "plane_alerts" )[ "JIA*, helicopter" ]
	if row == nil || len( row[ "callsigns" ].( []any ) ) != 1 || row[ "urgency" ] != "high" || row[ "in_reach" ] != 0.0 || row[ "no_place" ] != false { t.Fatalf( "%v" , row ) }
	if theirs := rowsOf( t , bob , list , "plane_alerts" ); len( theirs ) != 0 { t.Fatalf( "%v" , theirs ) }

	for name , wrong := range map[ string ]fiber.Map{
		"nothing chosen":  {} , "only a wildcard": { "callsigns": []string{ "*" } } , "not a pattern": { "types": []string{ "C17!" } },
		"no such class":   { "classes": []string{ "broom" } } , "too far": { "types": []string{ "C17" } , "distance_m": 500000 },
		"quiet hours without a time zone": { "types": []string{ "C17" } , "quiet_from": "22:00" , "quiet_to": "07:00" },
	} {
		if status , reply := send( t , alice , list , planeBody( wrong ) ); status != 400 { t.Errorf( "%s: %d %v" , name , status , reply ) }
	}
	if status , _ := send( t , bob , list , planeBody( fiber.Map{ "types": []string{ "C17" } , "zone_id": zone_id } ) ); status != 404 { t.Fatalf( "someone else's zone: %d" , status ) }

	one := list + "/" + id
	for path , body := range map[ string ]fiber.Map{ one: planeBody( fiber.Map{ "types": []string{ "C17" } } ) , one + "/delete": {} , one + "/restore": {} } {
		if status , _ := send( t , bob , path , body ); status != 404 { t.Fatalf( "%s: %d" , path , status ) }
	}
	// Its zone can be gone, and it can still be changed.
	if status , _ := send( t , alice , "/api/zones/" + zone_id + "/delete" , fiber.Map{} ); status != 200 { t.Fatal( status ) }
	if status , reply := send( t , alice , one , planeBody( fiber.Map{ "name": "Tankers" , "types": []string{ "K35*" } , "zone_id": zone_id } ) ); status != 200 || reply[ "no_place" ] != true || len( reply[ "callsigns" ].( []any ) ) != 0 { t.Fatalf( "%d %v" , status , reply ) }
	if status , _ := send( t , alice , one + "/delete" , fiber.Map{} ); status != 200 { t.Fatal( status ) }
	if rows := rowsOf( t , alice , list , "plane_alerts" ); len( rows ) != 0 { t.Fatalf( "%v" , rows ) }
	if status , _ := send( t , alice , one + "/restore" , fiber.Map{} ); status != 200 { t.Fatal( status ) }
	if rows := rowsOf( t , alice , list , "plane_alerts" ); rows[ "Tankers" ] == nil { t.Fatalf( "%v" , rows ) }
}
