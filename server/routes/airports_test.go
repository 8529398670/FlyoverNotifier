package routes

import (
	http "net/http"
	httptest "net/http/httptest"
	testing "testing"

	fiber "github.com/gofiber/fiber/v3"
)

func TestAnAlertAboutAnAirport( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice := fixture.signIn( t , fixture.alice.ID )
	const list = "/api/plane-alerts"
	wanted := planeBody( fiber.Map{ "airport_id": "KDAY" , "events": []string{ "takeoff" , "landing" } } )
	// Switched off, as it is in the tests.
	if status , _ := send( t , alice , list , wanted ); status != 409 { t.Fatalf( "without a list: %d" , status ) }

	server := httptest.NewServer( http.HandlerFunc( func( reply http.ResponseWriter , _ *http.Request ) {
		reply.Write( []byte( "ident,type,name,latitude_deg,longitude_deg,elevation_ft,municipality,icao_code,iata_code\nKDAY,large_airport,Dayton International,39.9024,-84.2194,1009,Dayton,KDAY,DAY\n" ) )
	} ) )
	defer server.Close()
	fixture.handlers.Settings.Get().Flyover.AirportsURL = server.URL

	found := rowsOf( t , alice , "/api/airports?q=dayt" , "airports" )
	if row := found[ "Dayton International" ]; row == nil || row[ "id" ] != "KDAY" || row[ "code" ] != "DAY" { t.Fatalf( "%v" , found ) }
	id := make201( t , alice , list , wanted )
	row := rowsOf( t , alice , list , "plane_alerts" )[ "DAY" ]
	if row == nil || row[ "no_place" ] != false || len( row[ "events" ].([]any) ) != 2 || row[ "airport" ].(map[string]any)[ "code" ] != "DAY" { t.Fatalf( "%v" , row ) }
	for name , each := range map[ string ]struct { body fiber.Map; status int }{
		"no such airport": { fiber.Map{ "airport_id": "KXXX" , "events": []string{ "landing" } } , 404 },
		"nothing to tell": { fiber.Map{ "airport_id": "KDAY" } , 400 },
		"no such event":   { fiber.Map{ "airport_id": "KDAY" , "events": []string{ "crash" } } , 400 },
	} {
		if status , reply := send( t , alice , list , planeBody( each.body ) ); status != each.status { t.Errorf( "%s: %d %v" , name , status , reply ) }
	}
	// It can still be changed when the list is gone, and go back to zones.
	fixture.handlers.Settings.Get().Flyover.AirportsURL = ""
	wanted[ "name" ] = "Home field"
	if status , reply := send( t , alice , list + "/" + id , wanted ); status != 200 || reply[ "name" ] != "Home field" { t.Fatalf( "%d %v" , status , reply ) }
	if status , reply := send( t , alice , list + "/" + id , planeBody( fiber.Map{ "types": []string{ "C17" } } ) ); status != 200 || reply[ "airport" ] != nil || len( reply[ "events" ].([]any) ) != 0 { t.Fatalf( "%d %v" , status , reply ) }
}
