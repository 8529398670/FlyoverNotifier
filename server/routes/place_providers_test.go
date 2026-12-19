package routes

import (
	fmt "fmt"
	http "net/http"
	httptest "net/http/httptest"
	strings "strings"
	atomic "sync/atomic"
	testing "testing"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	db "flyovernotifier/server/db"
	encryption "flyovernotifier/server/encryption"
	models "flyovernotifier/server/models"
	places "flyovernotifier/server/places"
)

// fakePlaces stands in for every provider, and counts what each is asked.
type fakePlaces struct {
	photon , google , suggest , tiles atomic.Int32
}

func newFakePlaces( t *testing.T , fixture *authFixture ) ( fake *fakePlaces ) {
	t.Helper()
	fake = &fakePlaces{}
	server := httptest.NewServer( http.HandlerFunc( func( writer http.ResponseWriter , request *http.Request ) {
		switch {
		case strings.HasPrefix( request.URL.Path , "/photon" ):
			fake.photon.Add( 1 )
			writer.Write( []byte( `{"features":[{"geometry":{"coordinates":[13.4,52.5]},"properties":{"name":"Berlin","country":"Germany","type":"city"}}]}` ) )
		case request.URL.Path == "/geocode":
			fake.google.Add( 1 )
			writer.Write( []byte( `{"status":"OK","results":[{"formatted_address":"Suva, Fiji","geometry":{"location":{"lat":-18.1,"lng":178.4}}}]}` ) )
		case strings.HasPrefix( request.URL.Path , "/places" ):
			fake.suggest.Add( 1 )
			writer.Write( []byte( `{"suggestions":[{"placePrediction":{"placeId":"abc","text":{"text":"Suva"}}}]}` ) )
		case request.URL.Path == "/tiles/v1/createSession":
			fmt.Fprintf( writer , `{"session":"s","expiry":"%d"}` , time.Now().Add( 24 * time.Hour ).Unix() )
		default:
			fake.tiles.Add( 1 )
			writer.Header().Set( "Content-Type" , "image/png" )
			writer.Header().Set( "Cache-Control" , "public, max-age=60" )
			writer.Write( []byte( "picture" ) )
		}
	} ) )
	t.Cleanup( server.Close )
	section := &fixture.cfg.Flyover
	section.PhotonURL , section.GoogleGeocodeURL , section.GooglePlacesURL , section.GoogleTilesURL = server.URL + "/photon" , server.URL + "/geocode" , server.URL + "/places" , server.URL + "/tiles"
	return
}

func pastQueries( t *testing.T , client *browser ) ( queries []string ) {
	t.Helper()
	status , reply := client.do( t , http.MethodGet , "/api/places/history" , nil )
	if status != 200 { t.Fatalf( "%d %v" , status , reply ) }
	for _ , each := range reply[ "searches" ].( []any ) { queries = append( queries , each.( map[ string ]any )[ "query" ].( string ) ) }
	return
}

func TestARepeatedSearchAsksNobody( t *testing.T ) {
	fixture := newAuthFixture( t )
	fake := newFakePlaces( t , fixture )
	bob , _ := models.CreateUser( fixture.store , "Bob" , models.RoleUser )
	alice , other := fixture.signIn( t , fixture.alice.ID ) , fixture.signIn( t , bob.ID )
	search := func( query string ) ( past bool ) {
		t.Helper()
		status , reply := send( t , alice , "/api/places/search" , fiber.Map{ "query": query } )
		if status != 200 || len( reply[ "places" ].( []any ) ) != 1 { t.Fatalf( "%d %v" , status , reply ) }
		past = reply[ "past" ].( bool )
		return
	}
	if search( "Berlin" ) || search( "  berlin " ) == false { t.Fatal( "past was wrong" ) }
	// A server that has forgotten everything still knows hers.
	fixture.handlers.Places = places.NewFinder()
	if search( "berlin" ) == false || fake.photon.Load() != 1 { t.Fatalf( "asked %d times" , fake.photon.Load() ) }
	if queries := pastQueries( t , other ); len( queries ) != 0 { t.Fatalf( "Bob sees %v" , queries ) }
	// The same words somewhere else can mean another place.
	for index , wanted := range []bool{ false , true } {
		_ , reply := send( t , alice , "/api/places/search" , fiber.Map{ "query": "berlin" , "near": fiber.Map{ "lat": 39.96 + float64( index ) / 100 , "lon": -84.2 } } )
		if reply[ "past" ] != wanted { t.Fatalf( "%d: %v" , index , reply ) }
	}
	if status , _ := send( t , alice , "/api/places/search" , fiber.Map{ "query": "berlin" , "near": fiber.Map{ "lat": 900 , "lon": 0 } } ); status != 400 { t.Fatal( status ) }

	// A picked suggestion is remembered, but is not the answer to its query.
	status , reply := send( t , alice , "/api/places/suggest" , fiber.Map{ "query": "Berl" } )
	if status != 200 { t.Fatalf( "%d %v" , status , reply ) }
	if status , reply = send( t , alice , "/api/places/resolve" , fiber.Map{ "query": "Berl" , "place": reply[ "places" ].( []any )[ 0 ] } ); status != 200 || reply[ "name" ] != "Berlin" { t.Fatalf( "%d %v" , status , reply ) }
	if queries := pastQueries( t , alice ); len( queries ) != 2 || queries[ 0 ] != "Berl" { t.Fatalf( "%v" , queries ) }
	if search( "Berl" ) { t.Fatal( "one pick stood in for the whole search" ) }
	if status , _ := send( t , alice , "/api/places/resolve" , fiber.Map{ "query": "x" , "place": fiber.Map{ "name": "x" , "label": "x" , "center": fiber.Map{ "lat": 900 , "lon": 0 } , "view": fiber.Map{} } } ); status != 400 { t.Fatal( status ) }

	if status , _ := send( t , alice , "/api/places/history/clear" , fiber.Map{} ); status != 200 { t.Fatal( status ) }
	if queries := pastQueries( t , alice ); len( queries ) != 0 { t.Fatalf( "%v" , queries ) }
}

func TestPastSearchesAreBoundedAndForgottenInTime( t *testing.T ) {
	fixture := newAuthFixture( t )
	id := fixture.alice.ID
	found := []models.FoundPlace{ { Name: "x" , Label: "x" } }
	// A full list is put in at once: as many searches would be as many waits
	// for the disk.
	full := []models.PlaceSearch{}
	for index := range models.PlaceSearchesMost { full = append( full , models.PlaceSearch{ Provider: "photon" , Query: fmt.Sprint( index ) , Places: found } ) }
	if err := fixture.store.Put( db.BucketPlaceSearches , encryption.Uint64ToBytes( id ) , fiber.Map{ "user_id": id , "searches": full } ); err != nil { t.Fatal( err ) }
	models.RememberPlaceSearch( fixture.store , id , models.PlaceSearch{ Provider: "photon" , Query: "new" , Places: found } )
	searches , _ := models.PlaceSearches( fixture.store , id , "photon" )
	if len( searches ) != models.PlaceSearchesMost || searches[ 0 ].Query != "new" { t.Fatalf( "%d, first %q" , len( searches ) , searches[ 0 ].Query ) }
	models.RememberPlaceSearch( fixture.store , id , models.PlaceSearch{ Provider: "google" , Query: "old" , Places: found , ExpiresAt: time.Now().Add( -time.Minute ) } )
	if past , _ := models.FindPlaceSearch( fixture.store , id , "google" , "old" , "" ); past != nil { t.Fatal( "an expired search was used" ) }
	if removed , err := models.PurgeFlyover( fixture.store , time.Hour ); err != nil || removed != 1 { t.Fatalf( "removed %d, %v" , removed , err ) }
}

func TestGoogleNeedsAKeyAndKeepsToItsLimits( t *testing.T ) {
	fixture := newAuthFixture( t )
	fake := newFakePlaces( t , fixture )
	alice := fixture.signIn( t , fixture.alice.ID )
	tile := func( client *browser ) ( status int , header http.Header ) {
		request , _ := http.NewRequest( http.MethodGet , "/api/map-tiles/google/3/1/1" , nil )
		if client.cookie != "" { request.Header.Set( "Cookie" , client.cookie ) }
		response , err := fixture.app.Test( request )
		if err != nil { t.Fatal( err ) }
		response.Body.Close()
		status , header = response.StatusCode , response.Header
		return
	}
	if status , _ := send( t , alice , "/api/places/provider" , fiber.Map{ "name": "google" } ); status != 409 { t.Fatalf( "chosen without a key: %d" , status ) }
	if status , _ := send( t , alice , "/api/places/providers/google/key" , fiber.Map{ "key": "alices-key" } ); status != 200 { t.Fatal( status ) }
	if status , _ := tile( alice ); status != 404 { t.Fatalf( "tiles without the choice: %d" , status ) }
	if status , _ := send( t , alice , "/api/places/provider" , fiber.Map{ "name": "google" } ); status != 200 { t.Fatal( status ) }
	if status , _ := tile( fixture.browser() ); status != 401 { t.Fatalf( "tiles signed out: %d" , status ) }
	status , header := tile( alice )
	if status != 200 || header.Get( "Cache-Control" ) != "private, max-age=60" || header.Get( "Content-Type" ) != "image/png" { t.Fatalf( "%d %v" , status , header ) }

	_ , listed := alice.do( t , http.MethodGet , "/api/zones" , nil )
	if listed[ "place_provider" ] != "google" || listed[ "place_suggest" ] != true { t.Fatalf( "%v" , listed ) }
	_ , reply := send( t , alice , "/api/places/suggest" , fiber.Map{ "query": "suv" } )
	row := reply[ "places" ].( []any )[ 0 ].( map[ string ]any )
	if row[ "id" ] != "abc" || row[ "center" ] != nil { t.Fatalf( "%v" , row ) }
	if status , reply = send( t , alice , "/api/places/resolve" , fiber.Map{ "query": "suv" , "id": "abc" } ); status != 200 || reply[ "label" ] != "Suva, Fiji" { t.Fatalf( "%d %v" , status , reply ) }
	// What Google found is never taken from anyone but Google, and is gone in
	// 30 days.
	if status , _ = send( t , alice , "/api/places/resolve" , fiber.Map{ "query": "x" , "place": fiber.Map{ "name": "x" , "label": "x" , "center": fiber.Map{ "lat": 1 , "lon": 1 } , "view": fiber.Map{ "south": 0 , "north": 2 , "west": 0 , "east": 2 } } } ); status != 400 { t.Fatal( status ) }
	kept , _ := models.PlaceSearches( fixture.store , fixture.alice.ID , "google" )
	if len( kept ) != 1 || time.Until( kept[ 0 ].ExpiresAt ) > 30 * 24 * time.Hour || kept[ 0 ].ExpiresAt.IsZero() { t.Fatalf( "%+v" , kept ) }

	providers := rowsOf( t , alice , "/api/places/providers" , "providers" )
	for _ , each := range providers {
		if strings.Contains( fmt.Sprint( each ) , "alices-key" ) { t.Fatal( "the key was shown" ) }
		if each[ "name" ] == "google" && ( each[ "used" ] != 1.0 || each[ "used_suggest" ] != 1.0 || each[ "used_tiles" ] != 50.0 || each[ "key_from" ] != "you" || each[ "chosen" ] != true ) { t.Fatalf( "%v" , each ) }
	}
	// The aircraft feed never sees a key that is not for it.
	if records , _ := models.SourcesWithKeys( fixture.store ); len( records ) != 0 { t.Fatalf( "%v" , records ) }

	google := places.FindProvider( places.Google )
	models.SpendSource( fixture.store , fixture.alice.ID , "places-google" , google.Daily - 1 , google.Daily , time.Now() )
	asked := fake.google.Load()
	if status , _ = send( t , alice , "/api/places/search" , fiber.Map{ "query": "more" } ); status != 409 || fake.google.Load() != asked { t.Fatalf( "past the limit: %d" , status ) }
	// Without the key nobody else is asked in Google's place.
	send( t , alice , "/api/places/providers/google/key" , fiber.Map{ "key": "" } )
	if status , _ = send( t , alice , "/api/places/search" , fiber.Map{ "query": "more" } ); status != 409 || fake.photon.Load() != 0 { t.Fatalf( "%d, Photon asked %d times" , status , fake.photon.Load() ) }
}

func TestTheNearestPlaceKeyIsUsed( t *testing.T ) {
	fixture := newAuthFixture( t )
	newFakePlaces( t , fixture )
	alice , admin := fixture.signIn( t , fixture.alice.ID ) , fixture.signIn( t , fixture.owner.ID )
	expect := func( want string ) {
		t.Helper()
		for _ , each := range rowsOf( t , alice , "/api/places/providers" , "providers" ) {
			if each[ "name" ] == "google" && each[ "key_from" ] != want { t.Fatalf( "key from %v, want %q" , each[ "key_from" ] , want ) }
		}
	}
	expect( "none" )
	if err := models.SetSourceKey( fixture.handlers.Instances.Control() , 0 , "places-google" , "servers" ); err != nil { t.Fatal( err ) }
	expect( "server" )
	if status , _ := send( t , admin , "/api/admin/place-providers/google/key" , fiber.Map{ "key": "instances" } ); status != 200 { t.Fatal( status ) }
	expect( "instance" )
	send( t , alice , "/api/places/providers/google/key" , fiber.Map{ "key": "alices" } )
	expect( "you" )
	if status , _ := send( t , alice , "/api/admin/place-providers/google/key" , fiber.Map{ "key": "x" } ); status != 403 { t.Fatalf( "a user set the instance's key: %d" , status ) }
	if status , _ := send( t , alice , "/api/places/providers/photon/key" , fiber.Map{ "key": "x" } ); status != 404 { t.Fatal( status ) }
}
