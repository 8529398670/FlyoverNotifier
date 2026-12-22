package adsb

import (
	http "net/http"
	httptest "net/http/httptest"
	rand "math/rand"
	strings "strings"
	sync "sync"
	testing "testing"
	time "time"

	config "flyovernotifier/server/config"
	db "flyovernotifier/server/db"
	encryption "flyovernotifier/server/encryption"
	geo "flyovernotifier/server/geo"
	models "flyovernotifier/server/models"
)

// service stands in for every source, and notes the key of each request.
type service struct {
	lock    sync.Mutex
	asked   map[ string ]int
	refuses string
}

func ( fake *service ) ServeHTTP( reply http.ResponseWriter , request *http.Request ) {
	key := request.Header.Get( "Authorization" ) + request.Header.Get( "X-Api-Key" ) + request.Header.Get( "X-RapidAPI-Key" )
	fake.lock.Lock()
	defer fake.lock.Unlock()
	fake.asked[ strings.Split( request.URL.Path , "/" )[ 1 ] + ":" + key ]++
	if key != "" && key == fake.refuses {
		reply.WriteHeader( http.StatusUnauthorized )
		return
	}
	switch {
	case request.URL.Path == "/token" && request.FormValue( "client_secret" ) == "wrong":
		reply.WriteHeader( http.StatusUnauthorized )
	case request.URL.Path == "/token":
		reply.Write( []byte( `{"access_token":"for-` + request.FormValue( "client_id" ) + `","expires_in":1800}` ) )
	case strings.HasPrefix( request.URL.Path , "/opensky" ):
		reply.Write( []byte( `{"time":1,"states":null}` ) )
	default:
		reply.Write( []byte( `{"ac":[]}` ) )
	}
}

func ( fake *service ) count( name string ) ( count int ) {
	fake.lock.Lock()
	defer fake.lock.Unlock()
	count = fake.asked[ name ]
	return
}

func testFeed( t *testing.T ) ( feed *Feed , control *db.Store , fake *service ) {
	t.Helper()
	fake = &service{ asked: map[ string ]int{} }
	server := httptest.NewServer( fake )
	t.Cleanup( server.Close )
	control , err := db.OpenPath( t.TempDir() + "/control.db" , encryption.GenerateKeyHex() , true )
	if err != nil { t.Fatal( err ) }
	t.Cleanup( func() { control.Close() } )
	feed = New( control , config.NewStaticHolder( &config.Config{ Flyover: config.FlyoverSection{
		Enabled: true , ADSBFiURL: server.URL + "/fi" , FlyItalyURL: server.URL + "/italy" , AirplanesLiveURL: server.URL + "/live",
		ADSBLolURL: server.URL + "/lol" , ADSBLolTraceURL: server.URL + "/trace" , ADSBExchangeURL: server.URL + "/exchange",
		OpenSkyURL: server.URL + "/opensky" , OpenSkyTokenURL: server.URL + "/token" , AvioADSBURL: server.URL + "/avio",
	} } ) )
	t.Cleanup( feed.Close )
	return
}

func ownKey( holder string , secret string ) ( key Key ) {
	key = Key{ Holder: holder , Secret: secret , Spend: func( string , int , int , time.Time ) ( bool , error ) { return true , nil } }
	return
}

var boston , denver = Area{ Lat: 42.36 , Lon: -71.06 , RadiusNm: 40 } , Area{ Lat: 39.74 , Lon: -104.99 , RadiusNm: 40 }

func TestAPersonsOwnKeyIsUsedInPlaceOfTheServers( t *testing.T ) {
	feed , control , fake := testFeed( t )
	if err := models.SetSourceKey( control , 0 , SourceFlyItaly , "servers" ); err != nil { t.Fatal( err ) }
	mine := Asker{ Areas: []Area{ boston } , Keys: map[ string ]Key{ SourceFlyItaly: ownKey( "person:a:1" , "mine" ) } }

	feed.Watch( []Asker{ mine } )
	feed.step( time.Now() )
	feed.done.Wait()
	if fake.count( "italy:mine" ) != 1 || fake.count( "italy:servers" ) != 0 { t.Fatalf( "only my key should be used: %v" , fake.asked ) }

	feed.Watch( []Asker{ mine , { Areas: []Area{ denver } } } )
	feed.step( time.Now() )
	feed.done.Wait()
	if fake.count( "italy:servers" ) != 1 { t.Fatalf( "someone without a key uses the server's: %v" , fake.asked ) }
	if fake.count( "italy:mine" ) != 1 { t.Fatalf( "my key waits its turn: %v" , fake.asked ) }
	if fake.count( "live:" ) != 0 || fake.count( "exchange:" ) != 0 { t.Fatalf( "a source with no key anywhere was asked: %v" , fake.asked ) }
}

func TestARefusedKeyHoldsBackNobodyElse( t *testing.T ) {
	feed , control , fake := testFeed( t )
	fake.refuses = "bad"
	models.SetSourceKey( control , 0 , SourceFlyItaly , "servers" )
	asker := func( secret string ) ( result []Asker ) {
		result = []Asker{ { Areas: []Area{ boston } , Keys: map[ string ]Key{ SourceFlyItaly: ownKey( "person:a:1" , secret ) } } , { Areas: []Area{ denver } } }
		return
	}
	now := time.Now()
	feed.Watch( asker( "bad" ) )
	feed.step( now )
	feed.done.Wait()
	feed.step( now.Add( time.Minute ) )
	feed.done.Wait()
	if fake.count( "italy:bad" ) != 1 || fake.count( "italy:servers" ) != 2 { t.Fatalf( "%v" , fake.asked ) }
	if feed.StatusOf( "person:a:1" , SourceFlyItaly ).LastError == "" { t.Fatal( "the refusal is not shown to its holder" ) }
	if message := feed.StatusOf( ServerHolder , SourceFlyItaly ).LastError; message != "" { t.Fatalf( "the server's key shows %q" , message ) }

	feed.Watch( asker( "good" ) )
	if feed.StatusOf( "person:a:1" , SourceFlyItaly ).LastError != "" { t.Fatal( "a new key keeps the old one's failure" ) }
	feed.step( now.Add( time.Minute + time.Second ) )
	feed.done.Wait()
	if fake.count( "italy:good" ) != 1 { t.Fatalf( "a new key is used at once: %v" , fake.asked ) }
}

func TestAReserveSourceIsAskedOnceAboutAPlace( t *testing.T ) {
	feed , control , fake := testFeed( t )
	for _ , name := range []string{ SourceADSBFi , SourceADSBLol , SourceOpenSky , SourceAvioADSB } { models.SetSourceEnabled( control , name , false ) }
	people := []Asker{}
	for _ , name := range []string{ "one" , "two" } {
		people = append( people , Asker{ Areas: []Area{ boston } , Keys: map[ string ]Key{ SourceADSBExchange: ownKey( "person:a:" + name , name ) } } )
	}
	now := time.Now()
	feed.Watch( people )
	feed.step( now )
	feed.done.Wait()
	if fake.count( "exchange:one" ) + fake.count( "exchange:two" ) != 0 { t.Fatal( "a reserve source was asked too early" ) }
	feed.step( now.Add( reserveAfter + time.Second ) )
	feed.done.Wait()
	if fake.count( "exchange:one" ) + fake.count( "exchange:two" ) != 1 { t.Fatalf( "two paid requests for one place: %v" , fake.asked ) }
}

// A place is only marked answered by an area that covers it, so every place
// has to be covered by one of the areas planned for it.
func TestEveryPlaceIsCoveredByItsPlan( t *testing.T ) {
	random := rand.New( rand.NewSource( 1 ) )
	for round := 0; round < 2000; round++ {
		wanted := []Area{}
		for count := 1 + random.Intn( 8 ); count > 0; count-- {
			wanted = append( wanted , Area{ Lat: 40 + random.Float64() * 6 , Lon: -75 + random.Float64() * 8 , RadiusNm: 20 + random.Intn( 150 ) } )
		}
		planned := Plan( wanted )
		for _ , each := range wanted {
			found := false
			for _ , area := range planned { found = found || covers( area , coarse( each ) ) }
			if found == false { t.Fatalf( "%v is not covered by %v" , each , planned ) }
		}
	}
}

// only leaves one source switched on, and gives the time a reserve one is due.
func only( t *testing.T , control *db.Store , name string ) ( due time.Time ) {
	t.Helper()
	for _ , source := range Sources {
		if source.Name == name { continue }
		if err := models.SetSourceEnabled( control , source.Name , false ); err != nil { t.Fatal( err ) }
	}
	due = time.Now().Add( reserveAfter + time.Second )
	return
}

func TestAnOptionalKeyIsUsedWhenThereIsOne( t *testing.T ) {
	feed , control , fake := testFeed( t )
	due := only( t , control , SourceADSBLol )
	feed.Watch( []Asker{ { Areas: []Area{ denver } } , { Areas: []Area{ boston } , Keys: map[ string ]Key{ SourceADSBLol: ownKey( "person:a:1" , "mine" ) } } } )
	feed.step( due )
	feed.done.Wait()
	if fake.count( "lol:" ) != 1 || fake.count( "lol:mine" ) != 1 { t.Fatalf( "%v" , fake.asked ) }
}

func TestAnOpenSkyKeyIsExchangedOnce( t *testing.T ) {
	feed , control , fake := testFeed( t )
	due := only( t , control , SourceOpenSky )
	feed.Watch( []Asker{ { Areas: []Area{ boston } , Keys: map[ string ]Key{ SourceOpenSky: ownKey( "person:a:1" , "me:secret" ) } } } )
	for round := 0; round < 2; round++ {
		feed.step( due.Add( time.Duration( round ) * time.Minute ) )
		feed.done.Wait()
	}
	if fake.count( "opensky:Bearer for-me" ) != 2 || fake.count( "token:" ) != 1 { t.Fatalf( "%v" , fake.asked ) }

	feed.Watch( []Asker{ { Areas: []Area{ boston } , Keys: map[ string ]Key{ SourceOpenSky: ownKey( "person:a:1" , "me:wrong" ) } } } )
	feed.step( due.Add( 2 * time.Minute ) )
	feed.done.Wait()
	if status := feed.StatusOf( "person:a:1" , SourceOpenSky ); status.LastError != errKeyRefused.Error() { t.Fatalf( "%q" , status.LastError ) }
	if fake.count( "opensky:" ) != 0 { t.Fatal( "a refused key was used as if there were none" ) }
}

func TestOpenSkysAnswerIsRead( t *testing.T ) {
	received := time.Now()
	list , err := parseOpenSky( strings.NewReader( `{"time":1000,"states":[
		["A57339","MVK92   ","United States",990,1000,-88.25,41.88,1000,false,100,197.5,5,null,1100,null,false,0,8],
		["a03b6d",null,"United States",null,1000,null,null,null,true,0,2.8,null,null,null,null,false,0,0],
		["short"]]}` ) , SourceOpenSky , received )
	if err != nil || len( list ) != 1 { t.Fatalf( "%d aircraft, %v" , len( list ) , err ) }
	found := list[ 0 ]
	if found.Hex != "a57339" || found.Flight != "MVK92" || found.Category != "A7" || found.OnGround || found.HasVector == false { t.Fatalf( "%+v" , found ) }
	if int( found.AltitudeFt ) != 3608 || int( found.SpeedKt ) != 194 || int( found.RateFpm ) != 984 { t.Fatalf( "units: %+v" , found ) }
	if age := received.Sub( found.SeenAt ); age != 10 * time.Second { t.Fatalf( "seen %s ago" , age ) }
	if list , err = parseOpenSky( strings.NewReader( `{"time":1,"states":null}` ) , SourceOpenSky , received ); err != nil || list == nil { t.Fatalf( "an empty sky: %v" , err ) }
	if _ , err = parseOpenSky( strings.NewReader( `{"error":"x"}` ) , SourceOpenSky , received ); err == nil { t.Fatal( "an error was read as an empty sky" ) }
}

// The box holds the whole circle, anywhere, and the price follows its size.
func TestAnOpenSkyBoxHoldsItsCircle( t *testing.T ) {
	for _ , lat := range []float64{ -89 , -60 , 0 , 42 , 75 , 89 } {
		for _ , lon := range []float64{ -179.9 , -71 , 0 , 179.9 } {
			area := Area{ Lat: lat , Lon: lon , RadiusNm: 150 }
			south , north , west , east := box( area )
			for bearing := 0.0; bearing < 360; bearing += 5 {
				edge := geo.Move( geo.Point{ Lat: lat , Lon: lon } , bearing , 150 * geo.MetersPerNm )
				if edge.Lat < south || edge.Lat > north || edge.Lon < west || edge.Lon > east { t.Fatalf( "%v at %v is outside" , area , edge ) }
			}
		}
	}
	if small , large := openSkyCost( boston ) , openSkyCost( Area{ Lat: 42 , Lon: 179.9 , RadiusNm: 150 } ); small != 1 || large != 4 { t.Fatalf( "%d %d" , small , large ) }
}

func TestAvioADSBIsOnlyAskedAboutPlacesItCanCover( t *testing.T ) {
	areas := FindSource( SourceAvioADSB ).plan( []Area{ boston , { Lat: 43.2 , Lon: -71 , RadiusNm: 60 } , { Lat: 42 , Lon: -71 , RadiusNm: 140 } , denver } )
	if len( areas ) == 0 { t.Fatal( "nothing planned" ) }
	for _ , area := range areas {
		if area.RadiusNm > 100 { t.Fatalf( "%v" , areas ) }
	}
}
