package push

import (
	json "encoding/json"
	http "net/http"
	httptest "net/http/httptest"
	filepath "path/filepath"
	strings "strings"
	sync "sync"
	testing "testing"
	time "time"

	config "flyovernotifier/server/config"
	db "flyovernotifier/server/db"
	instances "flyovernotifier/server/instances"
	models "flyovernotifier/server/models"
)

// fakePushover answers each send with the next of statuses, then with 200.
type fakePushover struct {
	lock     sync.Mutex
	statuses []int
	sent     []map[string]any
	paths    []string
}

func ( fake *fakePushover ) ServeHTTP( writer http.ResponseWriter , request *http.Request ) {
	fake.lock.Lock()
	defer fake.lock.Unlock()
	fields := map[string]any{}
	json.NewDecoder( request.Body ).Decode( &fields )
	fake.sent , fake.paths = append( fake.sent , fields ) , append( fake.paths , request.URL.Path )
	status := http.StatusOK
	if len( fake.statuses ) > 0 { status , fake.statuses = fake.statuses[ 0 ] , fake.statuses[ 1: ] }
	writer.WriteHeader( status )
	if status >= 400 { writer.Write( []byte( `{"status":0,"errors":["no good"]}` ) ) } else { writer.Write( []byte( `{"status":1}` ) ) }
}

func newPushoverTest( t *testing.T ) ( fake *fakePushover , notifier *Notifier , store *db.Store , user_id uint64 ) {
	t.Helper()
	fake = &fakePushover{}
	server := httptest.NewServer( fake )
	t.Cleanup( server.Close )
	folder := t.TempDir()
	cfg := &config.Config{ ProjectName: "Test" , URL: "https://fly.example" , AppDir: folder , DatabasePath: filepath.Join( folder , "test.db" ) , SecretKey: strings.Repeat( "ab" , 32 ) , Flyover: config.FlyoverSection{ PushoverURL: server.URL } }
	manager , err := instances.Open( cfg )
	if err != nil { t.Fatal( err ) }
	t.Cleanup( func() { manager.Close() } )
	instance , err := manager.Create( "Test" )
	if err != nil { t.Fatal( err ) }
	store , release , err := manager.Acquire( instance.IID )
	if err != nil { t.Fatal( err ) }
	t.Cleanup( release )
	user , err := models.CreateUser( store , "Alice" , models.RoleUser )
	if err != nil { t.Fatal( err ) }
	user_id = user.ID
	notifier = NewNotifier( manager , config.NewStaticHolder( cfg ) )
	notifier.pushoverWait = time.Millisecond
	if err = models.SetPushoverToken( manager.Control() , "servertoken" ); err != nil { t.Fatal( err ) }
	if err = models.SetPushover( store , user_id , "alicekey" , "" ); err != nil { t.Fatal( err ) }
	return
}

func messageFor( left time.Duration , urgency string ) ( message Message ) {
	message = Message{ Title: "C-17" , Body: "Passing over" , Path: "/map" , Until: time.Now().Add( left ) , Urgency: urgency }
	return
}

func TestAPersonsOwnPushoverTokenComesFirst( t *testing.T ) {
	fake , notifier , store , user_id := newPushoverTest( t )
	send := func() ( outcome Outcome ) {
		t.Helper()
		outcomes , err := notifier.Deliver( store , user_id , messageFor( time.Minute , "" ) , Ways{ Pushover: true } )
		if err != nil || len( outcomes ) != 1 || outcomes[ 0 ].Channel != ChannelPushover { t.Fatalf( "%v %v" , outcomes , err ) }
		outcome = outcomes[ 0 ]
		return
	}
	if outcome := send(); outcome.Ok == false { t.Fatal( outcome.Reason ) }
	first := fake.sent[ 0 ]
	if fake.paths[ 0 ] != "/1/messages.json" || first[ "token" ] != "servertoken" || first[ "user" ] != "alicekey" || first[ "url" ] != "https://fly.example/map" { t.Fatalf( "%v %v" , fake.paths , first ) }

	if err := models.SetPushover( store , user_id , "alicekey" , "alicetoken" ); err != nil { t.Fatal( err ) }
	// Refused, it is not sent again with the server's.
	fake.statuses = []int{ 400 }
	if outcome := send(); outcome.Ok || outcome.Reason != "400 no good" { t.Fatalf( "%v" , outcome ) }
	if len( fake.sent ) != 2 || fake.sent[ 1 ][ "token" ] != "alicetoken" { t.Fatalf( "%v" , fake.sent ) }

	if outcomes , err := notifier.Deliver( store , user_id , messageFor( time.Minute , "" ) , Ways{ Push: true , IPB: true } ); err != nil || len( outcomes ) != 0 || len( fake.sent ) != 2 { t.Fatalf( "sent a way nobody asked for: %v %v" , outcomes , err ) }
}

func TestEachUrgencyIsAPriority( t *testing.T ) {
	fake , notifier , store , user_id := newPushoverTest( t )
	for urgency , priority := range map[ string ]float64{ "": 1 , models.UrgencyQuiet: -1 , models.UrgencyNormal: 0 , models.UrgencyHigh: 1 , models.UrgencyEmergency: 2 } {
		fake.sent = nil
		if _ , err := notifier.Deliver( store , user_id , messageFor( 3 * time.Minute , urgency ) , Ways{ Pushover: true } ); err != nil { t.Fatal( err ) }
		sent := fake.sent[ 0 ]
		// Pushover would delete the message again after a ttl.
		if ttl , ok := sent[ "ttl" ]; ok { t.Fatalf( "%q: ttl %v" , urgency , ttl ) }
		if sent[ "priority" ] != priority { t.Fatalf( "%q: %v" , urgency , sent[ "priority" ] ) }
		expire , repeats := sent[ "expire" ].( float64 )
		if repeats != ( urgency == models.UrgencyEmergency ) { t.Fatalf( "%q: %v" , urgency , sent ) }
		if repeats && ( sent[ "retry" ] != 30.0 || expire < 170 || expire > 180 ) { t.Fatalf( "%v" , sent ) }
	}
	for left , expire := range map[ time.Duration ]float64{ time.Second: 30 , 9 * time.Hour: 10800 } {
		fake.sent = nil
		notifier.Deliver( store , user_id , messageFor( left , models.UrgencyEmergency ) , Ways{ Pushover: true } )
		if fake.sent[ 0 ][ "expire" ] != expire { t.Fatalf( "%v: %v" , left , fake.sent[ 0 ] ) }
	}
}

func TestPushoverIsAskedAgainOnlyWhenItIsDown( t *testing.T ) {
	fake , notifier , store , user_id := newPushoverTest( t )
	for status , tries := range map[ int ]int{ 400: 1 , 429: 1 , 503: 2 } {
		fake.sent , fake.statuses = nil , []int{ status }
		outcomes , _ := notifier.Deliver( store , user_id , messageFor( time.Minute , "" ) , Ways{ Pushover: true } )
		if len( fake.sent ) != tries || outcomes[ 0 ].Ok != ( status == 503 ) { t.Fatalf( "%d: %d tries, %v" , status , len( fake.sent ) , outcomes ) }
	}
}

func TestCheckingAPushoverKey( t *testing.T ) {
	fake , notifier , _ , _ := newPushoverTest( t )
	for status , want := range map[ int ]struct{ refusal string ; checked bool }{ 200: { "" , true } , 400: { "no good" , true } , 429: { "" , false } , 500: { "" , false } } {
		fake.statuses = []int{ status }
		if refusal , checked := notifier.CheckPushover( "token" , "key" ); refusal != want.refusal || checked != want.checked { t.Fatalf( "%d: %q %v" , status , refusal , checked ) }
	}
	if fake.paths[ 0 ] != "/1/users/validate.json" { t.Fatal( fake.paths ) }
}

func TestASoundIsSentOnlyWhenOneIsChosen( t *testing.T ) {
	fake , notifier , store , user_id := newPushoverTest( t )
	message := messageFor( time.Minute , "" )
	notifier.Deliver( store , user_id , message , Ways{ Pushover: true } )
	if _ , there := fake.sent[ 0 ][ "sound" ]; there { t.Fatalf( "%v" , fake.sent[ 0 ] ) }
	message.Sound = "siren"
	notifier.Deliver( store , user_id , message , Ways{ Pushover: true } )
	if fake.sent[ 1 ][ "sound" ] != "siren" { t.Fatalf( "%v" , fake.sent[ 1 ] ) }
}
