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
	models "flyovernotifier/server/models"
)

// service stands in for every source, and notes the key of each request.
type service struct {
	lock    sync.Mutex
	asked   map[ string ]int
	refuses string
}

func ( fake *service ) ServeHTTP( reply http.ResponseWriter , request *http.Request ) {
	key := request.Header.Get( "X-Api-Key" ) + request.Header.Get( "X-RapidAPI-Key" )
	fake.lock.Lock()
	defer fake.lock.Unlock()
	fake.asked[ strings.Split( request.URL.Path , "/" )[ 1 ] + ":" + key ]++
	if key != "" && key == fake.refuses {
		reply.WriteHeader( http.StatusUnauthorized )
		return
	}
	reply.Write( []byte( `{"ac":[]}` ) )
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
		ADSBLolURL: server.URL + "/lol" , ADSBExchangeURL: server.URL + "/exchange",
	} } ) )
	t.Cleanup( feed.Close )
	return
}

func ownKey( holder string , secret string ) ( key Key ) {
	key = Key{ Holder: holder , Secret: secret , Spend: func( string , int , time.Time ) ( bool , error ) { return true , nil } }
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
	models.SetSourceEnabled( control , SourceADSBFi , false )
	models.SetSourceEnabled( control , SourceADSBLol , false )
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
