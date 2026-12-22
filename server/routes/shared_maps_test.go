package routes

import (
	bytes "bytes"
	json "encoding/json"
	http "net/http"
	httptest "net/http/httptest"
	strings "strings"
	testing "testing"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	adsb "flyovernotifier/server/adsb"
	db "flyovernotifier/server/db"
	flyover "flyovernotifier/server/flyover"
	geo "flyovernotifier/server/geo"
	models "flyovernotifier/server/models"
)

// viewing is a browser that holds a view link to an account.
func ( fixture *authFixture ) viewing( t *testing.T , store *db.Store , user_id uint64 ) ( client *browser ) {
	t.Helper()
	credential , _ , err := models.IssueViewLink( store , user_id , user_id , models.ViewLinkRequest{} )
	if err != nil { t.Fatal( err ) }
	client = fixture.browser()
	if status , reply := client.post( t , "/api/view" , fiber.Map{ "credential": credential } ); status != 200 { t.Fatalf( "view link: %d %v" , status , reply ) }
	if status , _ := client.do( t , http.MethodGet , "/api/me" , nil ); status != 200 { t.Fatalf( "a view link did not sign in: %d" , status ) }
	return
}

// dropped is a body without some of its fields.
func dropped( body fiber.Map , fields ...string ) ( result fiber.Map ) {
	for _ , field := range fields { delete( body , field ) }
	result = body
	return
}

// share gives a map of the caller's an address and says who can open it.
func share( t *testing.T , client *browser , map_id string , access string , ending string ) {
	t.Helper()
	if status , reply := send( t , client , "/api/saved-maps/" + map_id + "/link" , fiber.Map{ "access": access , "ending": ending } ); status != 200 { t.Fatalf( "share %s as %s: %d %v" , ending , access , status , reply ) }
}

// Who can open a map at its address, for each thing its owner can say.
func TestWhoCanOpenASharedMap( t *testing.T ) {
	fixture := newAuthFixture( t )
	other , _ := models.CreateUser( fixture.store , "Bob" , models.RoleUser )
	alice , bob , out := fixture.signIn( t , fixture.alice.ID ) , fixture.signIn( t , other.ID ) , fixture.browser()
	carol , _ , _ := fixture.signInTo( t , "Elsewhere" , "Carol" )
	// Someone looking through a view link, of a different account, is not signed in.
	bobs_view := fixture.viewing( t , fixture.store , other.ID )
	alices_view := fixture.viewing( t , fixture.store , fixture.alice.ID )
	// The owner of the whole server is signed in to control.db, which is not an instance.
	control := fixture.handlers.Instances.Control()
	boss , err := models.CreateUser( control , "Boss" , models.RoleAdmin )
	if err != nil { t.Fatal( err ) }
	login , err := models.IssueLoginToken( control , boss.ID , time.Hour )
	if err != nil { t.Fatal( err ) }
	controller := fixture.browser()
	if status , reply := controller.post( t , "/api/login" , fiber.Map{ "credential": login } ); status != 200 { t.Fatalf( "control login: %d %v" , status , reply ) }
	if status , reply := controller.do( t , http.MethodGet , "/api/me" , nil ); status != 200 { t.Fatalf( "control is not signed in: %d %v" , status , reply ) }

	park := make201( t , alice , "/api/zones" , zoneBody( "Park" , nil ) )
	ids := map[ string ]string{}
	for _ , access := range []string{ models.MapPrivate , models.MapSignedIn , models.MapAnyone } {
		ids[ access ] = make201( t , alice , "/api/saved-maps" , mapBody( "Map " + access , []string{ park } , nil ) )
		share( t , alice , ids[ access ] , access , "x-" + strings.ReplaceAll( access , "_" , "-" ) )
	}

	type visitor struct {
		name   string
		client *browser
		// want is the status for private, signed_in and anyone.
		want [ 3 ]int
	}
	visitors := []visitor{
		{ "the owner" , alice , [ 3 ]int{ 200 , 200 , 200 } },
		{ "the owner, through a view link of their own" , alices_view , [ 3 ]int{ 200 , 200 , 200 } },
		{ "another account of the instance" , bob , [ 3 ]int{ 404 , 200 , 200 } },
		{ "an account of another instance" , carol , [ 3 ]int{ 404 , 200 , 200 } },
		{ "the owner of the server, in control" , controller , [ 3 ]int{ 404 , 200 , 200 } },
		{ "someone through another account's view link" , bobs_view , [ 3 ]int{ 404 , 404 , 200 } },
		{ "a browser that is signed out" , out , [ 3 ]int{ 404 , 404 , 200 } },
	}
	_ , refused := rawGet( t , out , "/api/shared-maps/x-private" )
	if len( refused ) == 0 { t.Fatal( "no answer" ) }
	for _ , each := range visitors {
		for index , access := range []string{ models.MapPrivate , models.MapSignedIn , models.MapAnyone } {
			ending := "/api/shared-maps/x-" + strings.ReplaceAll( access , "_" , "-" )
			for _ , path := range []string{ ending , ending + "/aircraft" } {
				status , text := rawGet( t , each.client , path )
				if status != each.want[ index ] { t.Errorf( "%s, %s: %d, not %d: %s" , each.name , path , status , each.want[ index ] , text ) }
				if status == 404 && bytes.Equal( text , refused ) == false { t.Errorf( "%s, %s: a refusal that says more than the others: %s, not %s" , each.name , path , text , refused ) }
				if status == 200 && path == ending && strings.Contains( string( text ) , `"name":"Map ` + access + `"` ) == false { t.Errorf( "%s, %s: not the map: %s" , each.name , path , text ) }
			}
		}
	}
	// A private map that never had an address is at its id, and opens for nobody.
	never := make201( t , alice , "/api/saved-maps" , mapBody( "Never shared" , []string{ park } , nil ) )
	for name , client := range map[ string ]*browser{ "the owner": alice , "someone else": bob , "nobody": out } {
		if status , text := rawGet( t , client , "/api/shared-maps/" + never ) ; status != 404 || bytes.Equal( text , refused ) == false { t.Errorf( "%s: %d %s" , name , status , text ) }
	}

	// A map that is not there, and a map one may not see, answer the same.
	reference := func( what string , ending string ) {
		t.Helper()
		for _ , path := range []string{ "/api/shared-maps/" + ending , "/api/shared-maps/" + ending + "/aircraft" } {
			if status , text := rawGet( t , out , path ); status != 404 || bytes.Equal( text , refused ) == false { t.Errorf( "%s, %s: %d %s" , what , path , status , text ) }
		}
	}
	reference( "an unknown ending" , "x-unknown" )
	reference( "an unknown ending of the longest length" , strings.Repeat( "u" , 40 ) )

	// A deleted map, also for its owner.
	deleted := make201( t , alice , "/api/saved-maps" , mapBody( "Deleted" , []string{ park } , nil ) )
	share( t , alice , deleted , models.MapAnyone , "x-deleted" )
	if status , _ := rawGet( t , out , "/api/shared-maps/x-deleted" ); status != 200 { t.Fatalf( "before: %d" , status ) }
	if status , _ := send( t , alice , "/api/saved-maps/" + deleted + "/delete" , fiber.Map{} ); status != 200 { t.Fatal( status ) }
	reference( "a deleted map" , "x-deleted" )
	if status , text := rawGet( t , alice , "/api/shared-maps/x-deleted" ); status != 404 || bytes.Equal( text , refused ) == false { t.Errorf( "the owner opens a deleted map: %d %s" , status , text ) }
	if status , _ := send( t , alice , "/api/saved-maps/" + deleted + "/restore" , fiber.Map{} ); status != 200 { t.Fatal( status ) }
	if status , _ := rawGet( t , out , "/api/shared-maps/x-deleted" ); status != 200 { t.Fatalf( "restored: %d" , status ) }

	// An owner who is disabled.
	dave , _ := models.CreateUser( fixture.store , "Dave" , models.RoleUser )
	daves := fixture.signIn( t , dave.ID )
	share( t , daves , make201( t , daves , "/api/saved-maps" , mapBody( "Daves" , nil , nil ) ) , models.MapAnyone , "x-disabled" )
	if status , _ := rawGet( t , out , "/api/shared-maps/x-disabled" ); status != 200 { t.Fatalf( "before: %d" , status ) }
	if err = models.SetUserDisabled( fixture.store , dave.ID , true ); err != nil { t.Fatal( err ) }
	reference( "a disabled owner" , "x-disabled" )
	if err = models.SetUserDisabled( fixture.store , dave.ID , false ); err != nil { t.Fatal( err ) }
	if status , _ := rawGet( t , out , "/api/shared-maps/x-disabled" ); status != 200 { t.Fatalf( "enabled again: %d" , status ) }

	// An instance that is archived.
	erin , _ , erin_store := fixture.signInTo( t , "Archived" , "Erin" )
	share( t , erin , make201( t , erin , "/api/saved-maps" , mapBody( "Erins" , nil , nil ) ) , models.MapAnyone , "x-archived" )
	if status , _ := rawGet( t , out , "/api/shared-maps/x-archived" ); status != 200 { t.Fatalf( "before: %d" , status ) }
	if err = fixture.handlers.Instances.Archive( erin_store.Scope() ); err != nil { t.Fatal( err ) }
	reference( "an archived instance" , "x-archived" )

	// Setting it back to private is felt on the very next question, though one
	// answer about the aircraft serves everybody for 5 seconds.
	now := make201( t , alice , "/api/saved-maps" , mapBody( "Now private" , []string{ park } , nil ) )
	share( t , alice , now , models.MapAnyone , "x-now" )
	for _ , client := range []*browser{ out , carol , bob } {
		if status , text := rawGet( t , client , "/api/shared-maps/x-now/aircraft" ); status != 200 { t.Fatalf( "%d %s" , status , text ) }
	}
	share( t , alice , now , models.MapPrivate , "x-now" )
	reference( "a map set back to private" , "x-now" )
	for name , client := range map[ string ]*browser{ "carol": carol , "bob": bob } {
		if status , _ := rawGet( t , client , "/api/shared-maps/x-now/aircraft" ); status != 404 { t.Errorf( "%s, a private map's aircraft: %d" , name , status ) }
	}
	if status , _ := rawGet( t , alice , "/api/shared-maps/x-now/aircraft" ); status != 200 { t.Errorf( "the owner, a private map's aircraft: %d" , status ) }
	// From anyone to signed in, the signed-out are turned away at once and the rest are not.
	share( t , alice , now , models.MapAnyone , "x-now" )
	if status , _ := rawGet( t , out , "/api/shared-maps/x-now/aircraft" ); status != 200 { t.Fatalf( "%d" , status ) }
	share( t , alice , now , models.MapSignedIn , "x-now" )
	if status , _ := rawGet( t , out , "/api/shared-maps/x-now/aircraft" ); status != 404 { t.Errorf( "signed out, signed-in map's aircraft: %d" , status ) }
	if status , _ := rawGet( t , bobs_view , "/api/shared-maps/x-now/aircraft" ); status != 404 { t.Errorf( "a view link, signed-in map's aircraft: %d" , status ) }
	if status , _ := rawGet( t , bob , "/api/shared-maps/x-now/aircraft" ); status != 200 { t.Errorf( "signed in, signed-in map's aircraft: %d" , status ) }
	// A deleted map, an owner who is disabled and an address that moved are felt at once too.
	if status , _ := send( t , alice , "/api/saved-maps/" + now + "/delete" , fiber.Map{} ); status != 200 { t.Fatal( status ) }
	if status , _ := rawGet( t , bob , "/api/shared-maps/x-now/aircraft" ); status != 404 { t.Errorf( "a deleted map's aircraft: %d" , status ) }
	if status , _ := send( t , alice , "/api/saved-maps/" + now + "/restore" , fiber.Map{} ); status != 200 { t.Fatal( status ) }
	if status , _ := rawGet( t , bob , "/api/shared-maps/x-now/aircraft" ); status != 200 { t.Errorf( "restored: %d" , status ) }
	share( t , alice , now , models.MapSignedIn , "x-later" )
	if status , _ := rawGet( t , bob , "/api/shared-maps/x-now/aircraft" ); status != 404 { t.Errorf( "the old address's aircraft: %d" , status ) }
	if err = models.SetUserDisabled( fixture.store , fixture.alice.ID , true ); err != nil { t.Fatal( err ) }
	if status , _ := rawGet( t , bob , "/api/shared-maps/x-later/aircraft" ); status != 404 { t.Errorf( "a disabled owner's aircraft: %d" , status ) }
}

// What a visitor is shown of a map, and what stays private.
type sharedScene struct {
	fixture *authFixture
	owner   *models.User
	client  *browser
	// ids of what is on the map, and of the map.
	circle , polygon , off , follow , alert , airport_alert , map_id string
	ending                                                         string
}

// Things that are the owner's, and nobody else's business. Each is
// distinctive, so that one leaking is the only way it could be in a reply.
const (
	ownerName   = "Ownerperson Zxcvbnm"
	followName  = "Followzone Wertyuio"
	deviceName  = "Devicename Plmokn"
	deviceID    = "dev-xyzzy-4471"
	followLat   = "42.123456"
	followLon   = "-70.654321"
	alertName   = "Alertname Asdfghj"
	airportName = "Airportalert Qazwsx"
	mapName     = "Harbor Walk"
)

// leakTokens are the values, and leakKeys the fields, that no visitor may ever
// read in a reply.
var leakTokens = []string{
	ownerName , "Zxcvbnm" , followName , deviceName , deviceID , followLat , followLon , alertName , airportName,
	"zzsoundzz" , "plingplong" , "23:17" , "05:41" , "21:13" , "04:29" , "Pacific/Honolulu" , "Asia/Tokyo" ,
	"QXV*" , "Q9ZZ" , "ZQKJ*" , "N777*" ,
}

var leakKeys = []string{
	`"enabled"` , `"push"` , `"urgency"` , `"skips"` , `"heard_above_db"` , `"lead_minutes"` , `"source"` , `"user_id"` , `"quiet_` , `"filter"` , `"sound"` , `"time_zone"` , `"device_` , `"callsigns"` , `"pushover"` , `"ipb"` ,
}

// newSharedScene is an account with zones and plane alerts of every kind on
// one map that anyone can open.
func newSharedScene( t *testing.T , with_airports bool ) ( scene *sharedScene ) {
	t.Helper()
	fixture := newAuthFixture( t )
	owner , err := models.CreateUser( fixture.store , ownerName , models.RoleUser )
	if err != nil { t.Fatal( err ) }
	scene = &sharedScene{ fixture: fixture , owner: owner , client: fixture.signIn( t , owner.ID ) , ending: "harbor-walk" }
	client := scene.client
	secrets := fiber.Map{ "quiet_from": "23:17" , "quiet_to": "05:41" , "time_zone": "Pacific/Honolulu" , "sound": "zzsoundzz" , "urgency": "emergency" , "pushover": true , "filter": fiber.Map{ "callsigns": []string{ "QXV*" } , "types": []string{ "Q9ZZ" } , "registrations": []string{ "N777*" } } }
	with := func( changes fiber.Map ) ( body fiber.Map ) {
		body = fiber.Map{}
		for name , value := range secrets { body[ name ] = value }
		for name , value := range changes { body[ name ] = value }
		return
	}
	scene.circle = make201( t , client , "/api/zones" , zoneBody( "Harbor Lights" , with( fiber.Map{ "center": fiber.Map{ "lat": 42.3 , "lon": -71.3 } , "radius_m": 1500 , "elevation_ft": 33 } ) ) )
	scene.polygon = make201( t , client , "/api/zones" , dropped( zoneBody( "Quarry Ridge" , with( fiber.Map{ "shape": "polygon" , "points": []fiber.Map{ { "lat": 42.2 , "lon": -70.9 } , { "lat": 42.25 , "lon": -70.7 } , { "lat": 42.15 , "lon": -70.75 } } } ) ) , "center" , "radius_m" ) )
	scene.off = make201( t , client , "/api/zones" , dropped( zoneBody( "Beach House" , with( fiber.Map{ "center": fiber.Map{ "lat": 42.0 , "lon": -71.0 } , "enabled": false } ) ) , "filter" ) )
	scene.follow = make201( t , client , "/api/zones" , dropped( zoneBody( followName , with( fiber.Map{ "shape": "follow" , "radius_m": 2000 , "device_id": deviceID , "device_name": deviceName } ) ) , "center" ) )
	spot := flyover.Spot{ At: time.Now() }
	spot.Lat , spot.Lon = 42.123456 , -70.654321
	fixture.handlers.Live.Set( fixture.store.Scope() , owner.ID , deviceID , spot )
	scene.alert = make201( t , client , "/api/plane-alerts" , planeBody( fiber.Map{ "name": alertName , "callsigns": []string{ "ZQKJ*" } , "quiet_from": "21:13" , "quiet_to": "04:29" , "time_zone": "Asia/Tokyo" , "urgency": "emergency" , "sound": "plingplong" , "pushover": true } ) )
	alerts := []string{ scene.alert }
	if with_airports {
		server := httptest.NewServer( http.HandlerFunc( func( reply http.ResponseWriter , _ *http.Request ) {
			reply.Write( []byte( "ident,type,name,latitude_deg,longitude_deg,elevation_ft,municipality,icao_code,iata_code\nKDAY,large_airport,Dayton International,39.9024,-84.2194,1009,Dayton,KDAY,DAY\n" ) )
		} ) )
		t.Cleanup( server.Close )
		fixture.cfg.Flyover.AirportsURL = server.URL
		scene.airport_alert = make201( t , client , "/api/plane-alerts" , planeBody( fiber.Map{ "name": airportName , "airport_id": "KDAY" , "events": []string{ "landing" } , "quiet_from": "21:13" , "quiet_to": "04:29" , "time_zone": "Asia/Tokyo" } ) )
		alerts = append( alerts , scene.airport_alert )
	}
	scene.map_id = make201( t , client , "/api/saved-maps" , mapBody( mapName , []string{ scene.circle , scene.polygon , scene.off , scene.follow } , alerts ) )
	share( t , client , scene.map_id , models.MapAnyone , scene.ending )
	return
}

// real is every id of the owner's that a visitor must never be told.
func ( scene *sharedScene ) real() ( ids []string ) {
	ids = []string{ scene.circle , scene.polygon , scene.off , scene.follow , scene.alert , scene.map_id , scene.airport_alert }
	return
}

// checkLeaks says what is in a reply that is not meant to be.
func ( scene *sharedScene ) checkLeaks( t *testing.T , what string , text []byte , keys bool ) {
	t.Helper()
	tokens := append( scene.real() , leakTokens... )
	if keys { tokens = append( tokens , leakKeys... ) }
	for _ , token := range tokens {
		if token != "" && strings.Contains( string( text ) , token ) { t.Errorf( "%s tells %q: %s" , what , token , text ) }
	}
}

type sharedZones struct {
	ID      string      `json:"id"`
	Name    string      `json:"name"`
	Shape   string      `json:"shape"`
	Center  geo.Point   `json:"center"`
	RadiusM float64     `json:"radius_m"`
	Points  []geo.Point `json:"points"`
}

func TestAVisitorSeesOnlyWhatIsShown( t *testing.T ) {
	scene := newSharedScene( t , true )
	fixture , out := scene.fixture , scene.fixture.browser()
	path := "/api/shared-maps/" + scene.ending

	status , text := rawGet( t , out , path )
	if status != 200 { t.Fatalf( "%d %s" , status , text ) }
	scene.checkLeaks( t , "the map" , text , true )
	var shown struct {
		Name     string         `json:"name"`
		View     map[ string ]float64 `json:"view"`
		Zones    []sharedZones  `json:"zones"`
		Airports []map[ string ]any `json:"airports"`
		Version  string         `json:"version"`
	}
	if err := json.Unmarshal( text , &shown ); err != nil { t.Fatal( err ) }
	// The zones that follow someone are left out, those that are off are shown as on, and ids are places in the list.
	if shown.Name != mapName || shown.View[ "south" ] != 41.5 || len( shown.Zones ) != 3 || len( shown.Airports ) != 1 || shown.Version == "" { t.Fatalf( "%s" , text ) }
	if shown.Airports[ 0 ][ "code" ] != "DAY" || shown.Airports[ 0 ][ "name" ] != "Dayton International" || shown.Airports[ 0 ][ "city" ] != "Dayton" { t.Fatalf( "%v" , shown.Airports ) }
	by_name := map[ string ]sharedZones{}
	for index , zone := range shown.Zones {
		by_name[ zone.Name ] = zone
		if zone.ID != string( rune( '0' + index ) ) { t.Errorf( "zone %d is called %q" , index , zone.ID ) }
	}
	if harbor := by_name[ "Harbor Lights" ]; harbor.Shape != "circle" || harbor.Center.Lat != 42.3 || harbor.RadiusM != 1500 || len( harbor.Points ) != 0 { t.Errorf( "%v" , harbor ) }
	if quarry := by_name[ "Quarry Ridge" ]; quarry.Shape != "polygon" || len( quarry.Points ) != 3 || quarry.RadiusM != 0 || quarry.Center.Lat != 0 { t.Errorf( "%v" , quarry ) }
	if beach := by_name[ "Beach House" ]; beach.Shape != "circle" || beach.Center.Lon != -71 { t.Errorf( "%v" , beach ) }
	if _ , found := by_name[ followName ]; found { t.Error( "a zone that follows someone is shown" )  }

	// Switching a zone on or off, or changing how it alerts, leaves what is shown as it was, version and all.
	switched := func( zone_id string , on bool ) {
		t.Helper()
		if status , reply := send( t , scene.client , "/api/zones/" + zone_id + "/switch" , fiber.Map{ "enabled": on , "minutes": 90 } ); status != 200 { t.Fatalf( "%d %v" , status , reply ) }
		if again_status , again := rawGet( t , out , path ); again_status != 200 || bytes.Equal( again , text ) == false { t.Fatalf( "switching a zone to %v changed what is shown:\n%s\n%s" , on , text , again ) }
	}
	switched( scene.off , true )
	switched( scene.circle , false )
	switched( scene.circle , true )
	switched( scene.polygon , false )
	if status , reply := send( t , scene.client , "/api/zones/" + scene.circle , zoneBody( "Harbor Lights" , fiber.Map{ "center": fiber.Map{ "lat": 42.3 , "lon": -71.3 } , "radius_m": 1500 , "elevation_ft": 33 , "sound": "othersound" , "quiet_from": "01:00" , "quiet_to": "02:00" , "time_zone": "Asia/Tokyo" } ) ); status != 200 { t.Fatalf( "%d %v" , status , reply ) }
	if _ , again := rawGet( t , out , path ); bytes.Equal( again , text ) == false { t.Fatalf( "changing how a zone alerts changed what is shown:\n%s\n%s" , text , again ) }
	// Where the zone that follows is, and how it is called, are not part of it.
	fixture.handlers.Live.Set( fixture.store.Scope() , scene.owner.ID , deviceID , flyover.Spot{ Point: geo.Point{ Lat: 10 , Lon: 10 } , At: time.Now() } )
	if status , reply := send( t , scene.client , "/api/zones/" + scene.follow , dropped( zoneBody( "Renamed follower" , fiber.Map{ "shape": "follow" , "radius_m": 3000 } ) , "center" ) ); status != 200 { t.Fatalf( "%d %v" , status , reply ) }
	if _ , again := rawGet( t , out , path ); bytes.Equal( again , text ) == false { t.Fatalf( "a zone that follows someone changed what is shown:\n%s\n%s" , text , again ) }
	// What is shown does change with what is on the map.
	if status , _ := send( t , scene.client , "/api/saved-maps/" + scene.map_id + "/items" , fiber.Map{ "zone_id": scene.off , "on": false } ); status != 200 { t.Fatal( status ) }
	if _ , again := rawGet( t , out , path ); bytes.Equal( again , text ) { t.Fatal( "taking a zone off the map changed nothing" ) }

	// The aircraft: what the sources say about an area, picked out by the map's own plane alerts.
	server := httptest.NewServer( http.HandlerFunc( func( reply http.ResponseWriter , _ *http.Request ) {
		reply.Write( []byte( `{"ac":[
			{"hex":"bbb001","flight":"COMING","t":"B738","lat":42,"lon":-71.2,"alt_geom":3000,"gs":250,"track":90,"seen_pos":0},
			{"hex":"bbb002","flight":"ZQKJ77","t":"C172","lat":41.6,"lon":-70.5,"alt_geom":9000,"gs":100,"track":180,"seen_pos":0},
			{"hex":"bbb003","flight":"OTHER1","t":"C172","lat":41.7,"lon":-71.5,"alt_geom":9000,"gs":100,"track":180,"seen_pos":0},
			{"hex":"bbb004","flight":"ZQKJ99","t":"C172","lat":10,"lon":10,"alt_geom":9000,"gs":100,"track":180,"seen_pos":0}]}` ) )
	} ) )
	defer server.Close()
	fixture.cfg.Flyover.Enabled , fixture.cfg.Flyover.ADSBFiURL = true , server.URL
	if status , _ := send( t , scene.client , "/api/saved-maps/" + scene.map_id + "/items" , fiber.Map{ "zone_id": scene.off , "on": true } ); status != 200 { t.Fatal( status ) }
	view := flyover.Box{ South: 41.5 , West: -71.6 , North: 42.6 , East: -70.4 }
	areas , _ := view.Areas()
	feed := fixture.handlers.Feed
	feed.Watch( []adsb.Asker{ { Areas: areas } } )
	feed.Start()
	defer feed.Close()
	choice := flyover.ChoiceOf( &models.FlyoverPrefs{} )
	for until := time.Now().Add( 10 * time.Second ); len( feed.Aircraft( choice ) ) < 4; time.Sleep( 20 * time.Millisecond ) {
		if time.Now().After( until ) { t.Fatal( "the feed stayed empty" ) }
	}
	_ , text = rawGet( t , out , path )
	if err := json.Unmarshal( text , &shown ); err != nil { t.Fatal( err ) }
	status , text = rawGet( t , out , path + "/aircraft" )
	if status != 200 { t.Fatalf( "%d %s" , status , text ) }
	scene.checkLeaks( t , "the aircraft" , text , true )
	var found struct {
		Aircraft []struct {
			Hex    string `json:"hex"`
			Name   string `json:"name"`
			Chosen bool   `json:"chosen"`
			Passes []struct {
				ZoneID   string `json:"zone_id"`
				ZoneName string `json:"zone_name"`
			} `json:"passes"`
		} `json:"aircraft"`
		Version string `json:"version"`
	}
	if err := json.Unmarshal( text , &found ); err != nil { t.Fatal( err ) }
	if found.Version != shown.Version { t.Errorf( "the aircraft's version is %s, the map's %s" , found.Version , shown.Version ) }
	seen_aircraft , off_id := map[ string ]bool{} , ""
	for _ , zone := range shown.Zones {
		if zone.Name == "Beach House" { off_id = zone.ID }
	}
	for _ , each := range found.Aircraft {
		seen_aircraft[ each.Name ] = true
		// Picked out wherever it is, though it is far from every zone; the others are not.
		if each.Chosen != ( each.Name == "ZQKJ77" ) { t.Errorf( "%s: chosen is %v" , each.Name , each.Chosen ) }
		if each.Name == "COMING" {
			// A zone that is switched off is shown, and still gets its passes.
			if len( each.Passes ) != 1 || each.Passes[ 0 ].ZoneName != "Beach House" || each.Passes[ 0 ].ZoneID != off_id || off_id == "" { t.Errorf( "COMING: %v, for %q" , each.Passes , off_id ) }
		} else if len( each.Passes ) != 0 { t.Errorf( "%s passes %v" , each.Name , each.Passes ) }
	}
	// Those in the box are listed, and one far from it that is not on its way to a zone is not.
	if seen_aircraft[ "COMING" ] == false || seen_aircraft[ "ZQKJ77" ] == false || seen_aircraft[ "OTHER1" ] == false || seen_aircraft[ "ZQKJ99" ] { t.Errorf( "%v" , seen_aircraft ) }
	// The same answer, as one everybody gets.
	if _ , again := rawGet( t , fixture.browser() , path + "/aircraft" ); bytes.Equal( again , text ) == false { t.Errorf( "another visitor got another answer:\n%s\n%s" , text , again ) }
	// It watches where the map opens, so the feed is asked about it and kept so.
	if views := fixture.handlers.Views.Of( fixture.store.Scope() )[ scene.owner.ID ]; len( views ) != 1 { t.Errorf( "%v" , views ) }
	if status , _ = rawGet( t , out , path + "/aircraft?south=1&west=1&north=2&east=2" ); status != 200 { t.Errorf( "%d" , status ) }
	if views := fixture.handlers.Views.Of( fixture.store.Scope() )[ scene.owner.ID ]; len( views ) != 1 || views[ 0 ][ 0 ] != areas[ 0 ] { t.Errorf( "a visitor moved the map: %v, not %v" , views , areas ) }
}

// What a copy gives, and what it does not.
func TestACopyOfASharedMapIsPlainAndPrivate( t *testing.T ) {
	scene := newSharedScene( t , false )
	fixture , out := scene.fixture , scene.fixture.browser()
	other , _ := models.CreateUser( fixture.store , "Bob" , models.RoleUser )
	bob := fixture.signIn( t , other.ID )
	path := "/api/shared-maps/" + scene.ending + "/copy"

	// It needs a sign-in, and creates nothing without one.
	if status , _ := out.post( t , path , fiber.Map{} ); status != 401 { t.Fatalf( "signed out: %d" , status )  }
	if status , _ := fixture.viewing( t , fixture.store , other.ID ).post( t , path , fiber.Map{} ); status == 201 { t.Fatalf( "a view link copied a map: %d" , status ) }
	if rows := mapRows( t , bob ); len( rows ) != 0 { t.Fatalf( "%v" , rows ) }
	// A map one may not open cannot be copied.
	share( t , scene.client , scene.map_id , models.MapPrivate , scene.ending )
	if status , _ := send( t , bob , path , fiber.Map{} ); status != 404 { t.Fatalf( "a private map: %d" , status ) }
	share( t , scene.client , scene.map_id , models.MapSignedIn , scene.ending )
	if status , _ := send( t , bob , "/api/shared-maps/nope/copy" , fiber.Map{} ); status != 404 { t.Fatalf( "no such map: %d" , status ) }
	if rows := mapRows( t , bob ); len( rows ) != 0 { t.Fatalf( "%v" , rows ) }

	status , reply := send( t , bob , path , fiber.Map{} )
	if status != 201 || reply[ "name" ] != mapName || reply[ "access" ] != "private" || reply[ "ending" ] != reply[ "id" ] || reply[ "id" ] == scene.map_id || reply[ "view" ].( map[ string ]any )[ "north" ] != 42.6 { t.Fatalf( "%d %v" , status , reply ) }
	if len( reply[ "zone_ids" ].( []any ) ) != 3 || len( reply[ "plane_alert_ids" ].( []any ) ) != 0 { t.Fatalf( "%v" , reply ) }
	zones := rowsOf( t , bob , "/api/zones" , "zones" )
	if len( zones ) != 3 || zones[ "Harbor Lights" ] == nil || zones[ "Quarry Ridge" ] == nil || zones[ "Beach House" ] == nil { t.Fatalf( "%v" , zones ) }
	for name , zone := range zones {
		for _ , owners := range scene.real() {
			if zone[ "id" ] == owners && owners != "" { t.Errorf( "%s has the owner's id" , name ) }
		}
		// Switched off, with the usual settings, none of the owner's.
		if zone[ "enabled" ] != false || zone[ "shape" ] == "follow" || zone[ "mode" ] != "hearing" || zone[ "lead_minutes" ] != 3.0 || zone[ "heard_above_db" ] != 48.0 { t.Errorf( "%s: %v" , name , zone ) }
		if zone[ "quiet_from" ] != "" || zone[ "quiet_to" ] != "" || zone[ "time_zone" ] != "" || zone[ "sound" ] != "" && zone[ "sound" ] != nil || zone[ "urgency" ] == "emergency" || zone[ "pushover" ] == true { t.Errorf( "%s keeps how its owner is alerted: %v" , name , zone ) }
		if fmtFilter := zone[ "filter" ]; fmtFilter != nil {
			filter := fmtFilter.( map[ string ]any )
			for _ , field := range []string{ "callsigns" , "types" , "registrations" , "classes" } {
				if len( filter[ field ].( []any ) ) != 0 { t.Errorf( "%s keeps a filter: %v" , name , filter ) }
			}
		}
	}
	if harbor := zones[ "Harbor Lights" ]; harbor[ "radius_m" ] != 1500.0 || harbor[ "center" ].( map[ string ]any )[ "lat" ] != 42.3 || harbor[ "elevation_ft" ] != 33.0 { t.Errorf( "%v" , harbor ) }
	if quarry := zones[ "Quarry Ridge" ]; len( quarry[ "points" ].( []any ) ) != 3 { t.Errorf( "%v" , quarry ) }
	if alerts := rowsOf( t , bob , "/api/plane-alerts" , "plane_alerts" ); len( alerts ) != 0 { t.Fatalf( "plane alerts were copied: %v" , alerts ) }
	// The map has the new zones, and the owner's own are as they were.
	row := mapRows( t , bob )[ mapName ]
	for _ , id := range idsOf( t , row[ "zone_ids" ] ) {
		found := false
		for _ , zone := range zones { found = found || zone[ "id" ] == id }
		if found == false { t.Errorf( "the copy has a zone that is not bob's: %s" , id ) }
	}
	_ , raw := rawGet( t , bob , "/api/zones" )
	scene.checkLeaks( t , "the copied zones" , raw , false )
	_ , raw = rawGet( t , bob , "/api/saved-maps" )
	scene.checkLeaks( t , "the copied map" , raw , false )
	if theirs := rowsOf( t , scene.client , "/api/zones" , "zones" ); len( theirs ) != 4 || theirs[ "Harbor Lights" ][ "sound" ] != "zzsoundzz" || theirs[ "Harbor Lights" ][ "enabled" ] != true { t.Fatalf( "the owner's zones changed: %v" , theirs ) }
	// Copying again makes another map, with its own address.
	if status , again := send( t , bob , path , fiber.Map{} ); status != 201 || again[ "id" ] == reply[ "id" ] || again[ "ending" ] == reply[ "ending" ] { t.Fatalf( "%d %v" , status , again ) }
	if all , _ := models.ListZones( fixture.store , other.ID ); len( all ) != 6 { t.Fatalf( "%d zones" , len( all ) ) }

	// At the most zones allowed, it is refused and nothing is made.
	crowded , _ := models.CreateUser( fixture.store , "Crowded" , models.RoleUser )
	err := fixture.store.Write( func( tx *db.Tx ) ( tx_err error ) {
		for index := range models.MaxZonesPerUser - 1 {
			zone := &models.Zone{ ID: "crowd" + string( rune( 'a' + index / 26 ) ) + string( rune( 'a' + index % 26 ) ) , UserID: crowded.ID , ZoneSettings: models.ZoneSettings{ Name: "Z" + string( rune( 'a' + index / 26 ) ) + string( rune( 'a' + index % 26 ) ) , Shape: models.ShapeCircle } }
			if tx_err = tx.Put( db.BucketZones , []byte( zone.ID ) , zone ); tx_err != nil { return }
		}
		return
	} )
	if err != nil { t.Fatal( err ) }
	full := fixture.signIn( t , crowded.ID )
	if status , reply = send( t , full , path , fiber.Map{} ); status != 409 { t.Fatalf( "at the limit: %d %v" , status , reply ) }
	if all , _ := models.ListZones( fixture.store , crowded.ID ); len( all ) != models.MaxZonesPerUser - 1 { t.Fatalf( "%d zones" , len( all ) ) }
	if rows := mapRows( t , full ); len( rows ) != 0 { t.Fatalf( "a map was made: %v" , rows ) }
}
