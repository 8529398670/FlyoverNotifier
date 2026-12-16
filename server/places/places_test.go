package places

import (
	errors "errors"
	http "net/http"
	httptest "net/http/httptest"
	atomic "sync/atomic"
	testing "testing"
	time "time"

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

func TestAPlaceIsFoundAndRemembered( t *testing.T ) {
	base , asked , last := service( t , 200 , jordan )
	finder := NewFinder()
	finder.every = 0
	found , err := finder.Find( base + "/" , "  Jordan " , "" )
	if err != nil || len( found ) != 2 { t.Fatalf( "%v %v" , found , err ) }
	if found[ 0 ].Name != "Jordan" || found[ 0 ].Center.Lat != 31.1667049 || found[ 0 ].View != ( Box{ 29.183401 , 33.373435 , 34.8844372 , 39.2998604 } ) { t.Fatalf( "%+v" , found[ 0 ] ) }
	if found[ 1 ].Name != "12" { t.Fatalf( "%+v" , found[ 1 ] ) }
	if last.URL.Path != "/search" || last.URL.Query().Get( "q" ) != "Jordan" || last.Header.Get( "Accept-Language" ) != "en" || last.Header.Get( "User-Agent" ) != "flyover-notifier" { t.Fatalf( "%v %v" , last.URL , last.Header ) }
	finder.Find( base + "/" , "jordan" , "" )
	if asked.Load() != 1 { t.Fatalf( "asked %d times" , asked.Load() ) }
	finder.Find( base + "/" , "jordan" , "ar" )
	if asked.Load() != 2 { t.Fatalf( "asked %d times" , asked.Load() ) }
}

func TestNoMatchIsAnEmptyList( t *testing.T ) {
	base , _ , _ := service( t , 200 , `[]` )
	found , err := NewFinder().Find( base , "zzzz" , "en" )
	if err != nil || found == nil || len( found ) != 0 { t.Fatalf( "%v %v" , found , err ) }
}

func TestAFailureIsNotRemembered( t *testing.T ) {
	for status , body := range map[ int ]string{ 503: "" , 200: "<html>" } {
		base , asked , _ := service( t , status , body )
		finder := NewFinder()
		finder.every = 0
		for range 2 {
			if _ , err := finder.Find( base , "Jordan" , "en" ); errors.Is( err , ErrNoAnswer ) == false { t.Fatalf( "%d: %v" , status , err ) }
		}
		if asked.Load() != 2 { t.Fatalf( "asked %d times" , asked.Load() ) }
	}
}

func TestSearchesTakeTurns( t *testing.T ) {
	base , _ , _ := service( t , 200 , `[]` )
	finder := NewFinder()
	finder.every = 60 * time.Millisecond
	started := time.Now()
	for _ , query := range []string{ "a" , "b" , "c" } { finder.Find( base , query , "en" ) }
	if took := time.Since( started ); took < 120 * time.Millisecond { t.Fatalf( "three searches took %v" , took ) }
	finder.next = time.Now().Add( time.Minute )
	if _ , err := finder.Find( base , "d" , "en" ); errors.Is( err , ErrBusy ) == false { t.Fatal( err ) }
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
