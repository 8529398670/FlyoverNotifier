package places

import (
	errors "errors"
	fmt "fmt"
	http "net/http"
	httptest "net/http/httptest"
	atomic "sync/atomic"
	testing "testing"
	time "time"

	config "flyovernotifier/server/config"
	geo "flyovernotifier/server/geo"
)

const jordan = `[{"name":"Jordan","display_name":"Jordan","lat":"31.1667049","lon":"36.9416280","boundingbox":["29.1834010","33.3734350","34.8844372","39.2998604"]},` +
	`{"name":"","display_name":"12, Main Street, Jordan","lat":"44.6","lon":"-93.6","boundingbox":["44.5","44.7","-93.7","-93.5"]},` +
	`{"name":"Broken","display_name":"Broken","lat":"x","lon":"0","boundingbox":["0","1","0","1"]}]`

// service answers every search the same, and counts them.
func service( t *testing.T , status int , body string ) ( base string , asked *atomic.Int32 , last *http.Request ) {
	t.Helper()
	asked , last = &atomic.Int32{} , &http.Request{}
	server := httptest.NewServer( http.HandlerFunc( func( writer http.ResponseWriter , request *http.Request ) {
		asked.Add( 1 )
		*last = *request
		writer.WriteHeader( status )
		writer.Write( []byte( body ) )
	} ) )
	t.Cleanup( server.Close )
	base = server.URL
	return
}

func nominatim( finder *Finder , base string , query string , language string ) ( places []Place , err error ) {
	places , err = finder.Search( config.FlyoverSection{ PlacesURL: base } , FindProvider( Nominatim ) , Question{ Query: query , Language: language } )
	return
}

func TestAPlaceIsFoundAndRemembered( t *testing.T ) {
	base , asked , last := service( t , 200 , jordan )
	finder := NewFinder()
	finder.every[ Nominatim ] = 0
	found , err := nominatim( finder , base + "/" , "  Jordan " , "" )
	if err != nil || len( found ) != 2 { t.Fatalf( "%v %v" , found , err ) }
	if found[ 0 ].Name != "Jordan" || found[ 0 ].Center.Lat != 31.1667049 || found[ 0 ].View != ( Box{ 29.183401 , 33.373435 , 34.8844372 , 39.2998604 } ) { t.Fatalf( "%+v" , found[ 0 ] ) }
	if found[ 1 ].Name != "12 Main Street" { t.Fatalf( "%+v" , found[ 1 ] ) }
	if last.URL.Path != "/search" || last.URL.Query().Get( "q" ) != "Jordan" || last.Header.Get( "Accept-Language" ) != "en" || last.Header.Get( "User-Agent" ) != "flyover-notifier" { t.Fatalf( "%v %v" , last.URL , last.Header ) }
	nominatim( finder , base + "/" , "jordan" , "" )
	if asked.Load() != 1 { t.Fatalf( "asked %d times" , asked.Load() ) }
	nominatim( finder , base + "/" , "jordan" , "ar" )
	if asked.Load() != 2 { t.Fatalf( "asked %d times" , asked.Load() ) }
}

func TestNoMatchIsAnEmptyList( t *testing.T ) {
	base , _ , _ := service( t , 200 , `[]` )
	found , err := nominatim( NewFinder() , base , "zzzz" , "en" )
	if err != nil || found == nil || len( found ) != 0 { t.Fatalf( "%v %v" , found , err ) }
}

func TestAFailureIsNotRemembered( t *testing.T ) {
	for status , body := range map[ int ]string{ 503: "" , 200: "<html>" } {
		base , asked , _ := service( t , status , body )
		finder := NewFinder()
		finder.every[ Nominatim ] = 0
		for range 2 {
			if _ , err := nominatim( finder , base , "Jordan" , "en" ); errors.Is( err , ErrNoAnswer ) == false { t.Fatalf( "%d: %v" , status , err ) }
		}
		if asked.Load() != 2 { t.Fatalf( "asked %d times" , asked.Load() ) }
	}
}

func TestSearchesTakeTurns( t *testing.T ) {
	base , _ , _ := service( t , 200 , `[]` )
	finder := NewFinder()
	finder.every[ Nominatim ] = 60 * time.Millisecond
	started := time.Now()
	for _ , query := range []string{ "a" , "b" , "c" } { nominatim( finder , base , query , "en" ) }
	if took := time.Since( started ); took < 120 * time.Millisecond { t.Fatalf( "three searches took %v" , took ) }
	finder.next[ Nominatim ] = time.Now().Add( time.Minute )
	if _ , err := nominatim( finder , base , "d" , "en" ); errors.Is( err , ErrBusy ) == false { t.Fatal( err ) }
}

// The boxes are what OpenStreetMap answered in December 2026.
func TestAViewLeavesOutFarawayLand( t *testing.T ) {
	for _ , each := range []struct {
		name   string
		center geo.Point
		box    Box
		widest float64
		same   bool
	}{
		{ "Jordan" , geo.Point{ Lat: 31.17 , Lon: 36.94 } , Box{ 29.18 , 33.37 , 34.88 , 39.3 } , 5 , true },
		{ "France" , geo.Point{ Lat: 46.6 , Lon: 1.89 } , Box{ -50.22 , 51.31 , -178.39 , 172.31 } , 15 , false },
		{ "Netherlands" , geo.Point{ Lat: 52.24 , Lon: 5.63 } , Box{ 11.78 , 53.75 , -70.27 , 7.23 } , 5 , false },
		{ "United States" , geo.Point{ Lat: 39.78 , Lon: -100.45 } , Box{ -14.76 , 71.59 , -180 , 180 } , 60 , false },
		{ "Fiji" , geo.Point{ Lat: -18.1 , Lon: 178.4 } , Box{ -21.9 , -12.2 , -180 , 180 } , 5 , false },
	} {
		view := viewOf( each.center , each.box )
		if view.East - view.West > each.widest || ( view == each.box ) != each.same { t.Errorf( "%s: %+v" , each.name , view ) }
		if view.South >= each.center.Lat || view.North <= each.center.Lat || view.West >= each.center.Lon || view.East <= each.center.Lon { t.Errorf( "%s is not in %+v" , each.name , view ) }
	}
}

func TestPhotonAnswers( t *testing.T ) {
	base , _ , last := service( t , 200 , `{"features":[
		{"geometry":{"coordinates":[13.4,52.5]},"properties":{"name":"Berlin","state":"Berlin","country":"Germany","type":"city","extent":[13.1,52.7,13.8,52.3]}},
		{"geometry":{"coordinates":[13.4,52.5]},"properties":{"name":"Berlin","state":"Berlin","country":"Germany","type":"state"}},
		{"geometry":{"coordinates":[2.1,48.8]},"properties":{"housenumber":"5","street":"Rue X","city":"Paris","country":"France","type":"house"}},
		{"geometry":{"coordinates":[]},"properties":{"name":"Nowhere"}}]}` )
	settings , provider := config.FlyoverSection{ PhotonURL: base } , FindProvider( Photon )
	found , err := NewFinder().Suggest( settings , provider , Question{ Query: "ber" , Language: "de" } )
	if err != nil || len( found ) != 2 { t.Fatalf( "%+v %v" , found , err ) }
	if found[ 0 ].Label != "Berlin, Germany" || found[ 0 ].View != ( Box{ 52.3 , 52.7 , 13.1 , 13.8 } ) { t.Fatalf( "%+v" , found[ 0 ] ) }
	if found[ 1 ].Name != "5 Rue X" || found[ 1 ].View.North - found[ 1 ].View.South > 0.01 { t.Fatalf( "%+v" , found[ 1 ] ) }
	if last.URL.Path != "/api" || last.Header.Get( "Accept-Language" ) != "de" { t.Fatalf( "%v" , last.URL ) }
}

func TestGeoapifyAnswers( t *testing.T ) {
	base , _ , last := service( t , 200 , `{"results":[{"name":"Berlin","formatted":"Berlin, Germany","lat":52.5,"lon":13.4,"result_type":"city"},{"address_line1":"5 Rue X","formatted":"5 Rue X, Paris","lat":48.8,"lon":2.1,"result_type":"building","bbox":{"lon1":2,"lat1":48.7,"lon2":2.2,"lat2":48.9}}]}` )
	settings , provider , finder := config.FlyoverSection{ GeoapifyURL: base } , FindProvider( Geoapify ) , NewFinder()
	found , err := finder.Suggest( settings , provider , Question{ Query: "ber" , Language: "pt-BR,en" , Key: "k" } )
	if err != nil || len( found ) != 2 || found[ 1 ].Name != "5 Rue X" || found[ 1 ].View != ( Box{ 48.7 , 48.9 , 2 , 2.2 } ) { t.Fatalf( "%+v %v" , found , err ) }
	if found[ 0 ].View.North - found[ 0 ].View.South < 0.1 { t.Fatalf( "a city is too small: %+v" , found[ 0 ] ) }
	if last.URL.Path != "/autocomplete" || last.URL.Query().Get( "lang" ) != "pt" || last.URL.Query().Get( "apiKey" ) != "k" { t.Fatalf( "%v" , last.URL ) }
	finder.Search( settings , provider , Question{ Query: "ber" , Key: "k" } )
	if last.URL.Path != "/search" { t.Fatalf( "%v" , last.URL ) }
}

const googleAnswer = `{"status":"OK","results":[{"formatted_address":"Suva, Fiji","geometry":{"location":{"lat":-18.1,"lng":178.4},"viewport":{"northeast":{"lat":-12,"lng":-178},"southwest":{"lat":-21,"lng":176}}}}]}`

func TestGoogleAnswersAndIsNotShared( t *testing.T ) {
	base , asked , last := service( t , 200 , googleAnswer )
	settings , provider , finder := config.FlyoverSection{ GoogleGeocodeURL: base } , FindProvider( Google ) , NewFinder()
	for range 2 {
		found , err := finder.Search( settings , provider , Question{ Query: "suva" , Key: "k" } )
		if err != nil || len( found ) != 1 || found[ 0 ].Name != "Suva" || found[ 0 ].View != ( Box{ -21 , -12 , 176 , 182 } ) { t.Fatalf( "%+v %v" , found , err ) }
	}
	if asked.Load() != 2 { t.Fatal( "Google's answer was kept for other people" ) }
	if last.URL.Query().Get( "address" ) != "suva" { t.Fatalf( "%v" , last.URL ) }
	if place , err := finder.Resolve( settings , provider , Question{ ID: "abc" , Key: "k" } ); err != nil || place.Label != "Suva, Fiji" || last.URL.Query().Get( "place_id" ) != "abc" { t.Fatalf( "%+v %v" , place , err ) }

	suggesting , _ , wanted := service( t , 200 , `{"suggestions":[{"placePrediction":{"placeId":"abc","text":{"text":"Suva, Fiji"},"structuredFormat":{"mainText":{"text":"Suva"}}}},{"queryPrediction":{}}]}` )
	settings.GooglePlacesURL = suggesting
	found , err := finder.Suggest( settings , provider , Question{ Query: "suv" , Key: "k" } )
	if err != nil || len( found ) != 1 || found[ 0 ].ID != "abc" || found[ 0 ].Name != "Suva" { t.Fatalf( "%+v %v" , found , err ) }
	if wanted.URL.Path != "/places:autocomplete" || wanted.URL.RawQuery != "" || wanted.Header.Get( "X-Goog-Api-Key" ) != "k" { t.Fatalf( "%v %v" , wanted.URL , wanted.Header ) }
}

func TestARefusedKeySaysSoAndNothingElse( t *testing.T ) {
	base , _ , _ := service( t , 200 , `{"status":"REQUEST_DENIED","error_message":"key secret-key"}` )
	if _ , err := NewFinder().Search( config.FlyoverSection{ GoogleGeocodeURL: base } , FindProvider( Google ) , Question{ Query: "x" , Key: "secret-key" } ); err != ErrKeyRefused { t.Fatal( err ) }
	if _ , err := NewFinder().Search( config.FlyoverSection{ GoogleGeocodeURL: "http://127.0.0.1:1" } , FindProvider( Google ) , Question{ Query: "x" , Key: "secret-key" } ); err != ErrNoAnswer { t.Fatal( err ) }
}

func TestNominatimIsNeverAskedForSuggestions( t *testing.T ) {
	base , asked , _ := service( t , 200 , jordan )
	found , err := NewFinder().Suggest( config.FlyoverSection{ PlacesURL: base } , FindProvider( Nominatim ) , Question{ Query: "jor" } )
	if err != nil || len( found ) != 0 || asked.Load() != 0 { t.Fatalf( "%v %v, asked %d" , found , err , asked.Load() ) }
}

func TestGoogleTilesShareASession( t *testing.T ) {
	sessions , pieces := &atomic.Int32{} , &atomic.Int32{}
	kind := "image/png"
	server := httptest.NewServer( http.HandlerFunc( func( writer http.ResponseWriter , request *http.Request ) {
		if request.URL.Path == "/v1/createSession" {
			sessions.Add( 1 )
			fmt.Fprintf( writer , `{"session":"s%d","expiry":"%d"}` , sessions.Load() , time.Now().Add( 24 * time.Hour ).Unix() )
			return
		}
		if request.URL.Path == "/tile/v1/viewport" {
			writer.Write( []byte( `{"copyright":"Map data"}` ) )
			return
		}
		pieces.Add( 1 )
		if request.URL.Query().Get( "session" ) == "s1" && pieces.Load() > 2 {
			writer.WriteHeader( 403 )
			return
		}
		writer.Header().Set( "Content-Type" , kind )
		writer.Header().Set( "Cache-Control" , "private, max-age=60" )
		writer.Write( []byte( "picture" ) )
	} ) )
	defer server.Close()
	tiles := NewTiles()
	for range 2 {
		tile , err := tiles.Get( server.URL , "k" , "en" , 3 , 7 , 7 )
		if err != nil || string( tile.Body ) != "picture" || tile.CacheControl != "private, max-age=60" { t.Fatalf( "%+v %v" , tile , err ) }
	}
	if sessions.Load() != 1 { t.Fatalf( "%d sessions" , sessions.Load() ) }
	// Google ends a session early: the next piece starts another.
	if _ , err := tiles.Get( server.URL , "k" , "en" , 3 , 1 , 1 ); err != ErrKeyRefused { t.Fatal( err ) }
	if _ , err := tiles.Get( server.URL , "k" , "en" , 3 , 1 , 1 ); err != nil || sessions.Load() != 2 { t.Fatalf( "%v, %d sessions" , err , sessions.Load() ) }
	if text , err := tiles.Copyright( server.URL , "k" , "en" , 3 , Box{ 1 , 2 , 3 , 4 } ); err != nil || text != "Map data" { t.Fatalf( "%q %v" , text , err ) }
	if _ , err := tiles.Get( server.URL , "k" , "en" , 3 , 8 , 0 ); err != ErrNoTile { t.Fatal( err ) }
	kind = "text/html"
	if _ , err := tiles.Get( server.URL , "k" , "en" , 3 , 1 , 1 ); err != ErrNoAnswer { t.Fatal( "a page was passed on as a picture" ) }
}

func TestAStreetAddressIsFoundWhenPhotonMissesIt( t *testing.T ) {
	photon , _ , photon_last := service( t , 200 , `{"features":[
		{"geometry":{"coordinates":[-94.59,39.04]},"properties":{"housenumber":"4521","street":"Summit Street","city":"Kansas City","type":"house"}},
		{"geometry":{"coordinates":[-94.5801,39.0401]},"properties":{"name":"Oak Cafe","city":"Kansas City","type":"house"}}]}` )
	nominatim , asked , last := service( t , 200 , `[{"name":"","display_name":"Oak Street, Kansas City, 4521","lat":"39.1","lon":"-94.5","boundingbox":["39","39.2","-94.6","-94.4"]},
		{"name":"","display_name":"4521, Oak Street, Kansas City","lat":"39.04","lon":"-94.58","boundingbox":["39.03","39.05","-94.59","-94.57"]}]` )
	settings , provider , finder := config.FlyoverSection{ PhotonURL: photon , PlacesURL: nominatim } , FindProvider( Photon ) , NewFinder()
	finder.every[ Nominatim ] = 0
	near := geo.Point{ Lat: 39.1 , Lon: -94.6 }
	found , err := finder.Search( settings , provider , Question{ Query: "4521 Oak St Apt 4, Kansas City" , Near: &near } )
	if err != nil || len( found ) != 3 || found[ 0 ].Name != "4521 Oak Street" || found[ 1 ].Name != "4521 Summit Street" || found[ 2 ].Name != "Oak Street" { t.Fatalf( "%+v %v" , found , err ) }
	if last.URL.Query().Get( "q" ) != "4521 Oak St, Kansas City" || last.URL.Query().Get( "viewbox" ) != "-95.6,40.1,-93.6,38.1" { t.Fatalf( "%v" , last.URL ) }
	if photon_last.URL.Query().Get( "lat" ) != "39.1" || photon_last.URL.Query().Get( "location_bias_scale" ) != "0.5" { t.Fatalf( "%v" , photon_last.URL ) }
	finder.Search( settings , FindProvider( Nominatim ) , Question{ Query: "Paris" , Near: &near } )
	if last.URL.Query().Has( "viewbox" ) { t.Fatalf( "%v" , last.URL ) }
	asked.Store( 1 )
	// A name Photon knows is not sent on, nor is anything while typing.
	finder.Search( settings , provider , Question{ Query: "Oak Cafe" } )
	finder.Suggest( settings , provider , Question{ Query: "4521 Oak" } )
	if asked.Load() != 1 { t.Fatalf( "asked %d times" , asked.Load() ) }
}

func TestNominatimStandsInForPhoton( t *testing.T ) {
	nominatim , _ , _ := service( t , 200 , jordan )
	provider := FindProvider( Photon )
	for status , body := range map[ int ]string{ 503: "" , 200: `{"features":[]}` } {
		photon , _ , _ := service( t , status , body )
		found , err := NewFinder().Search( config.FlyoverSection{ PhotonURL: photon , PlacesURL: nominatim } , provider , Question{ Query: "Jordan" } )
		if err != nil || len( found ) != 2 { t.Fatalf( "%d: %+v %v" , status , found , err ) }
	}
	photon , _ , _ := service( t , 503 , "" )
	if _ , err := NewFinder().Search( config.FlyoverSection{ PhotonURL: photon , PlacesURL: photon } , provider , Question{ Query: "Jordan" } ); err != ErrNoAnswer { t.Fatal( err ) }
}

func TestAUnitIsLeftOut( t *testing.T ) {
	for query , wanted := range map[ string ]string{
		"350 5th Ave Apt 4, New York": "350 5th Ave, New York" , "350 5th Ave, Suite 200B": "350 5th Ave" , "350 5th Ave #4 New York": "350 5th Ave New York",
		"12 Main St, Sault Ste Marie": "12 Main St, Sault Ste Marie" , "12 Unity Road": "12 Unity Road" , "Unit 4": "Unit 4" , "12 Apt Street": "12 Apt Street",
	} {
		if got := withoutUnit( query ); got != wanted { t.Errorf( "%q: %q" , query , got ) }
	}
}

func TestAnswersDifferByWhereTheMapIs( t *testing.T ) {
	photon , asked , _ := service( t , 200 , `{"features":[]}` )
	finder , settings , provider := NewFinder() , config.FlyoverSection{ PhotonURL: photon } , FindProvider( Photon )
	for _ , near := range []*geo.Point{ nil , { Lat: 1 , Lon: 2 } , { Lat: 1 , Lon: 2 } , { Lat: 3 , Lon: 4 } } { finder.Search( settings , provider , Question{ Query: "x" , Near: near } ) }
	if asked.Load() != 3 { t.Fatalf( "asked %d times" , asked.Load() ) }
}
