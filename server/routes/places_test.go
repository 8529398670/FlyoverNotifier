package routes

import (
	http "net/http"
	httptest "net/http/httptest"
	testing "testing"

	fiber "github.com/gofiber/fiber/v3"
)

func TestPlacesAreSearched( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice := fixture.signIn( t , fixture.alice.ID )
	search := func( client *browser , query string ) ( status int , reply map[ string ]any ) {
		status , reply = send( t , client , "/api/places/search" , fiber.Map{ "query": query } )
		return
	}
	_ , listed := alice.do( t , http.MethodGet , "/api/zones" , nil )
	if status , _ := search( alice , "Jordan" ); status != 404 || listed[ "place_search" ] != false { t.Fatalf( "switched off: %d %v" , status , listed[ "place_search" ] ) }

	service := httptest.NewServer( http.HandlerFunc( func( writer http.ResponseWriter , request *http.Request ) {
		writer.Write( []byte( `[{"name":"Jordan","display_name":"Jordan","lat":"31.2","lon":"36.9","boundingbox":["29.2","33.4","34.9","39.3"]}]` ) )
	} ) )
	t.Cleanup( service.Close )
	fixture.cfg.Flyover.PlacesURL = service.URL
	_ , listed = alice.do( t , http.MethodGet , "/api/zones" , nil )
	if listed[ "place_search" ] != true { t.Fatal( "the page is not told" ) }
	status , reply := search( alice , "Jordan" )
	if status != 200 { t.Fatalf( "%d %v" , status , reply ) }
	row := reply[ "places" ].( []any )[ 0 ].( map[ string ]any )
	if row[ "name" ] != "Jordan" || row[ "view" ].( map[ string ]any )[ "north" ] != 33.4 { t.Fatalf( "%v" , row ) }
	for _ , query := range []string{ "" , "   " } {
		if status , _ := search( alice , query ); status != 400 { t.Fatalf( "%q: %d" , query , status ) }
	}
	if status , _ := ( &browser{ fixture: fixture } ).do( t , http.MethodPost , "/api/places/search" , fiber.Map{ "query": "Jordan" } ); status != 401 { t.Fatalf( "signed out: %d" , status ) }
}
