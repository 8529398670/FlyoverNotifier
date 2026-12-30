package routes

import (
	fmt "fmt"
	http "net/http"
	testing "testing"

	fiber "github.com/gofiber/fiber/v3"

	models "flyovernotifier/server/models"
)

func zoneBody( name string , changes fiber.Map ) ( body fiber.Map ) {
	body = fiber.Map{ "name": name , "shape": "circle" , "center": fiber.Map{ "lat": 48.85 , "lon": 2.35 } , "radius_m": 1000 , "mode": "hearing" , "sensitivity": 3 , "lead_minutes": 3 , "enabled": true , "push": true , "ipb": false }
	for field , value := range changes { body[ field ] = value }
	return
}

// rowsOf is a list's rows by name.
func rowsOf( t *testing.T , client *browser , path string , list string ) ( rows map[ string ]map[ string ]any ) {
	t.Helper()
	status , reply := client.do( t , http.MethodGet , path , nil )
	if status != 200 { t.Fatalf( "GET %s: %d %v" , path , status , reply ) }
	rows = map[ string ]map[ string ]any{}
	for _ , each := range reply[ list ].( []any ) {
		row := each.( map[ string ]any )
		rows[ row[ "name" ].( string ) ] = row
	}
	return
}

func make201( t *testing.T , client *browser , path string , body fiber.Map ) ( id string ) {
	t.Helper()
	status , reply := send( t , client , path , body )
	if status != 201 { t.Fatalf( "POST %s: %d %v" , path , status , reply ) }
	id = reply[ "id" ].( string )
	return
}

func TestTheMapsBoxIsChecked( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice := fixture.signIn( t , fixture.alice.ID )
	for path , want := range map[ string ]int{
		"":                                         200,
		"?south=48&west=2&north=49.5&east=3.25":    200,
		"?south=-20&west=176&north=-14&east=-176":  200,
		"?south=48&west=2&north=49":                400,
		"?south=49&west=2&north=48&east=3":         400,
		"?south=48&west=2&north=49&east=999":       400,
		"?south=NaN&west=2&north=49&east=3":        400,
		"?south=48&west=here&north=49&east=3":      400,
	} {
		if status , reply := alice.do( t , http.MethodGet , "/api/aircraft" + path , nil ); status != want { t.Fatalf( "%s: %d %v" , path , status , reply ) }
	}
	if views := fixture.handlers.Views.Of( fixture.store.Scope() )[ fixture.alice.ID ]; len( views ) != 1 { t.Fatalf( "%v" , views ) }
}

func TestAZoneHasItsOwnTimesAndWatch( t *testing.T ) {
	fixture := newAuthFixture( t )
	other , _ := models.CreateUser( fixture.store , "Bob" , models.RoleUser )
	alice , bob := fixture.signIn( t , fixture.alice.ID ) , fixture.signIn( t , other.ID )
	windows := []fiber.Map{ { "days": []int{ 1 , 2 } , "from": "07:00" , "to": "09:00" } }
	zone := "/api/zones/" + make201( t , alice , "/api/zones" , zoneBody( "Home" , fiber.Map{ "alert_when": "times" , "windows": windows , "time_zone": "America/New_York" } ) )

	// A change that says nothing about when leaves it, with its time zone.
	if status , reply := send( t , alice , zone , zoneBody( "House" , nil ) ); status != 200 || reply[ "alert_when" ] != "times" || len( reply[ "windows" ].( []any ) ) != 1 || reply[ "time_zone" ] != "America/New_York" { t.Fatalf( "%d %v" , status , reply ) }

	if status , reply := send( t , alice , zone , zoneBody( "House" , fiber.Map{ "alert_when": "started" , "watch_minutes": 90 } ) ); status != 200 || reply[ "watch_minutes" ] != 90.0 || reply[ "watch_until" ] != nil || len( reply[ "windows" ].( []any ) ) != 0 { t.Fatalf( "%d %v" , status , reply ) }
	if status , reply := send( t , alice , zone + "/watch" , fiber.Map{ "minutes": 90 } ); status != 200 || reply[ "watch_until" ] == nil { t.Fatalf( "%d %v" , status , reply ) }
	// Renamed, it is still watched. Told to alert at other times, it is not.
	if status , reply := send( t , alice , zone , zoneBody( "Home" , fiber.Map{ "alert_when": "started" } ) ); status != 200 || reply[ "watch_until" ] == nil { t.Fatalf( "%d %v" , status , reply ) }
	if status , reply := send( t , alice , zone , zoneBody( "Home" , fiber.Map{ "alert_when": "any" } ) ); status != 200 || reply[ "watch_until" ] != nil { t.Fatalf( "%d %v" , status , reply ) }
	if status , reply := send( t , alice , zone + "/watch" , fiber.Map{ "minutes": 5 } ); status != 200 || reply[ "watch_until" ] == nil { t.Fatalf( "%d %v" , status , reply ) }
	if status , reply := send( t , alice , zone + "/watch" , fiber.Map{ "minutes": 0 } ); status != 200 || reply[ "watch_until" ] != nil { t.Fatalf( "%d %v" , status , reply ) }

	if status , _ := send( t , bob , zone + "/watch" , fiber.Map{ "minutes": 5 } ); status != 404 { t.Fatal( status ) }
	if status , _ := send( t , alice , zone + "/watch" , fiber.Map{ "minutes": 525601 } ); status != 400 { t.Fatal( status ) }
	for _ , wrong := range []fiber.Map{ { "alert_when": "never" } , { "alert_when": "times" , "time_zone": "UTC" } , { "alert_when": "times" , "windows": windows } , { "alert_when": "started" , "watch_minutes": 1441 } } {
		if status , reply := send( t , alice , zone , zoneBody( "Home" , wrong ) ); status != 400 { t.Fatalf( "%v: %d %v" , wrong , status , reply ) }
	}
}

func TestAZoneIsSwitchedForAWhile( t *testing.T ) {
	fixture := newAuthFixture( t )
	other , _ := models.CreateUser( fixture.store , "Bob" , models.RoleUser )
	alice , bob := fixture.signIn( t , fixture.alice.ID ) , fixture.signIn( t , other.ID )
	zone := "/api/zones/" + make201( t , alice , "/api/zones" , zoneBody( "Home" , nil ) )
	turn := func( on bool , minutes int ) ( reply map[ string ]any ) {
		status , reply := send( t , alice , zone + "/switch" , fiber.Map{ "enabled": on , "minutes": minutes } )
		if status != 200 { t.Fatalf( "%d %v" , status , reply ) }
		return
	}
	if reply := turn( false , 1500 ); reply[ "enabled" ] != false || reply[ "switch_at" ] == nil || reply[ "switch_minutes" ] != 1500.0 { t.Fatalf( "%v" , reply ) }
	// Renamed, it still comes back on. Switched by hand, it is for good.
	if _ , reply := send( t , alice , zone , zoneBody( "House" , fiber.Map{ "enabled": false } ) ); reply[ "switch_at" ] == nil { t.Fatalf( "%v" , reply ) }
	if _ , reply := send( t , alice , zone , zoneBody( "House" , nil ) ); reply[ "enabled" ] != true || reply[ "switch_at" ] != nil { t.Fatalf( "%v" , reply ) }
	// One that alerts only when started is started, and that is what ends.
	send( t , alice , zone , zoneBody( "House" , fiber.Map{ "alert_when": "started" , "enabled": false } ) )
	if reply := turn( true , 2 ); reply[ "enabled" ] != true || reply[ "watch_until" ] == nil || reply[ "switch_at" ] != nil { t.Fatalf( "%v" , reply ) }

	if status , _ := send( t , bob , zone + "/switch" , fiber.Map{ "enabled": true , "minutes": 5 } ); status != 404 { t.Fatal( status ) }
	for _ , minutes := range []int{ 0 , 525601 } {
		if status , _ := send( t , alice , zone + "/switch" , fiber.Map{ "enabled": true , "minutes": minutes } ); status != 400 { t.Fatal( status ) }
	}
}

// Addresses of saved maps are still bookmarked.
func TestAnOldMapAddressOpensTheMap( t *testing.T ) {
	fixture := newAuthFixture( t )
	request , _ := http.NewRequest( http.MethodGet , "/maps/abc.def" , nil )
	response , err := fixture.app.Test( request )
	if err != nil { t.Fatal( err ) }
	if response.StatusCode != http.StatusSeeOther || response.Header.Get( "Location" ) != "/map" { t.Fatalf( "%d %s" , response.StatusCode , response.Header.Get( "Location" ) ) }
}

func TestZonesSayWhereTheyHear( t *testing.T ) {
	fixture := newAuthFixture( t )
	other , _ := models.CreateUser( fixture.store , "Bob" , models.RoleUser )
	alice , bob := fixture.signIn( t , fixture.alice.ID ) , fixture.signIn( t , other.ID )
	home := make201( t , alice , "/api/zones" , zoneBody( "Home" , nil ) )
	make201( t , alice , "/api/zones" , zoneBody( "Over" , fiber.Map{ "mode": "overhead" } ) )
	make201( t , alice , "/api/zones" , zoneBody( "Off" , fiber.Map{ "enabled": false } ) )
	army := make201( t , alice , "/api/zones" , zoneBody( "Army" , fiber.Map{ "mode": "military" } ) )
	ask := func( client *browser , query string ) ( reaches map[ string ]float64 ) {
		status , reply := client.do( t , http.MethodGet , "/api/zones/hearable?" + query , nil )
		if status != 200 { t.Fatalf( "%s: %d %v" , query , status , reply ) }
		reaches = map[ string ]float64{}
		for _ , each := range reply[ "areas" ].( []any ) {
			area := each.( map[ string ]any )
			if len( area[ "outline" ].( []any ) ) < 3 { t.Fatalf( "%v" , area ) }
			reaches[ area[ "zone_id" ].( string ) ] = area[ "reach_m" ].( float64 )
		}
		return
	}
	low , high := ask( alice , "kind=airliner&altitude_ft=3000" ) , ask( alice , "kind=airliner&altitude_ft=10000" )
	if len( low ) != 2 || low[ home ] <= high[ home ] || high[ home ] == 0 || low[ army ] == 0 { t.Fatalf( "%v %v" , low , high ) }
	if civilian := ask( alice , "kind=airliner&altitude_ft=3000&civilian=true" ); len( civilian ) != 1 || civilian[ home ] == 0 { t.Fatalf( "%v" , civilian ) }
	if above := ask( alice , "kind=piston&altitude_ft=35000" ); len( above ) != 0 { t.Fatalf( "%v" , above ) }
	// A lower height limit leaves a real aircraft out, and brings an example down.
	limited := make201( t , alice , "/api/zones" , zoneBody( "Low" , fiber.Map{ "max_altitude_ft": 2000 } ) )
	if real := ask( alice , "kind=airliner&altitude_ft=5000" ); real[ limited ] != 0 { t.Fatalf( "%v" , real ) }
	example := ask( alice , "kind=airliner&altitude_ft=5000&typical=true" )
	if example[ limited ] <= example[ home ] { t.Fatalf( "%v" , example ) }
	// One not saved yet hears as far as the same one saved.
	preview := func( changes fiber.Map ) ( reply map[ string ]any ) {
		body := zoneBody( "" , fiber.Map{ "kind": "airliner" , "altitude_ft": 5000 , "typical": true } )
		for name , value := range changes { body[ name ] = value }
		for _ , name := range []string{ "name" , "lead_minutes" , "enabled" , "push" , "ipb" } { delete( body , name ) }
		status , reply := send( t , alice , "/api/zones/hearable/preview" , body )
		if status != 200 { t.Fatalf( "%d %v" , status , reply ) }
		return
	}
	if area := preview( fiber.Map{ "max_altitude_ft": 2000 } )[ "area" ].( map[ string ]any ); area[ "reach_m" ] != example[ limited ] { t.Fatalf( "%v" , area ) }
	if area := preview( fiber.Map{ "mode": "overhead" } )[ "area" ]; area != nil { t.Fatalf( "%v" , area ) }
	if area := preview( fiber.Map{ "shape": "follow" } )[ "area" ]; area != nil { t.Fatalf( "nobody said where they are: %v" , area ) }
	if theirs := ask( bob , "kind=airliner&altitude_ft=3000" ); len( theirs ) != 0 { t.Fatalf( "someone else's zones: %v" , theirs ) }
	if status , _ := alice.do( t , http.MethodGet , "/api/zones/hearable?kind=zeppelin&altitude_ft=3000" , nil ); status != 400 { t.Fatalf( "an unknown kind: %d" , status ) }
}

func TestAZoneTakesAnyLevelAndWarning( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice := fixture.signIn( t , fixture.alice.ID )
	without := func( name string , changes fiber.Map ) ( body fiber.Map ) {
		body = zoneBody( name , nil )
		delete( body , "sensitivity" )
		for field , value := range changes { body[ field ] = value }
		return
	}
	row := func( name string ) ( found map[ string ]any ) { return rowsOf( t , alice , "/api/zones" , "zones" )[ name ] }
	id := make201( t , alice , "/api/zones" , without( "Fine" , fiber.Map{ "heard_above_db": 45.3 , "lead_minutes": 2.5 } ) )
	if fine := row( "Fine" ); fine[ "heard_above_db" ] != 45.3 || fine[ "lead_minutes" ] != 2.5 || fine[ "sensitivity" ] != 3.0 { t.Fatalf( "%v" , fine ) }
	// It is heard from as far as its preview said.
	preview := without( "" , fiber.Map{ "kind": "airliner" , "altitude_ft": 5000 , "heard_above_db": 45.3 } )
	for _ , name := range []string{ "name" , "lead_minutes" , "enabled" , "push" , "ipb" } { delete( preview , name ) }
	_ , previewed := send( t , alice , "/api/zones/hearable/preview" , preview )
	_ , saved := alice.do( t , http.MethodGet , "/api/zones/hearable?kind=airliner&altitude_ft=5000" , nil )
	reach := saved[ "areas" ].( []any )[ 0 ].( map[ string ]any )[ "reach_m" ]
	if previewed[ "area" ].( map[ string ]any )[ "reach_m" ] != reach { t.Fatalf( "%v, not %v" , previewed[ "area" ] , reach ) }
	for _ , step := range []struct {
		changes fiber.Map
		want    float64
	}{
		// Neither: as it was. Only the round number: that. Both: the level.
		{ fiber.Map{} , 45.3 } , { fiber.Map{ "sensitivity": 5 } , 36 } , { fiber.Map{ "sensitivity": 5 , "heard_above_db": 70 } , 70 } , { fiber.Map{} , 70 },
	} {
		if status , reply := send( t , alice , "/api/zones/" + id , without( "Fine" , step.changes ) ); status != 200 || reply[ "heard_above_db" ] != step.want { t.Fatalf( "%v: %d %v" , step.changes , status , reply ) }
	}
	make201( t , alice , "/api/zones" , without( "Usual" , nil ) )
	if usual := row( "Usual" ); usual[ "heard_above_db" ] != 48.0 { t.Fatalf( "%v" , usual ) }
	for _ , wrong := range []fiber.Map{ { "heard_above_db": 19.9 } , { "heard_above_db": 90.5 } , { "lead_minutes": 0.4 } , { "lead_minutes": 20.5 } , { "sensitivity": 6 } } {
		if status , _ := send( t , alice , "/api/zones" , zoneBody( "Wrong" , wrong ) ); status != 400 { t.Fatalf( "%v: %d" , wrong , status ) }
	}
}

func TestTheTurnSettingsOfAZone( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice := fixture.signIn( t , fixture.alice.ID )
	id := make201( t , alice , "/api/zones" , zoneBody( "Turns" , nil ) )
	expect := func( turn float64 , anyway float64 ) {
		t.Helper()
		row := rowsOf( t , alice , "/api/zones" , "zones" )[ "Turns" ]
		if row[ "steady_turn_seconds" ] != turn || row[ "steady_anyway_seconds" ] != anyway { t.Fatalf( "%v" , row ) }
	}
	change := func( changes fiber.Map ) ( status int ) {
		status , _ = send( t , alice , "/api/zones/" + id , zoneBody( "Turns" , changes ) )
		return
	}
	expect( 90 , 0 )
	if status := change( fiber.Map{ "steady_turn_seconds": 30 , "steady_anyway_seconds": 45 } ); status != 200 { t.Fatal( status ) }
	expect( 30 , 45 )
	if status := change( nil ); status != 200 { t.Fatal( status ) }
	expect( 30 , 45 )
	if status := change( fiber.Map{ "steady_anyway_seconds": 0 } ); status != 200 { t.Fatal( status ) }
	expect( 30 , 0 )
	for _ , wrong := range []fiber.Map{ { "steady_turn_seconds": 4 } , { "steady_turn_seconds": 181 } , { "steady_anyway_seconds": -1 } , { "steady_anyway_seconds": 301 } } {
		if status := change( wrong ); status != 400 { t.Errorf( "%v: %d" , wrong , status ) }
	}
}

func TestTheExceptionsToHearing( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice := fixture.signIn( t , fixture.alice.ID )
	id := make201( t , alice , "/api/zones" , zoneBody( "Home" , nil ) )
	expect := func( changes fiber.Map , military bool , height bool ) {
		t.Helper()
		status , row := send( t , alice , "/api/zones/" + id , zoneBody( "Home" , changes ) )
		if status != 200 || row[ "military_overhead" ] != military || row[ "ignore_height" ] != height { t.Fatalf( "%d %v" , status , row ) }
	}
	expect( nil , true , false )
	expect( fiber.Map{ "military_overhead": false , "ignore_height": true } , false , true )
	expect( nil , false , true )
	expect( fiber.Map{ "military_overhead": true , "ignore_height": false } , true , false )
}

func TestAZonesFilter( t *testing.T ) {
	fixture := newAuthFixture( t )
	alice := fixture.signIn( t , fixture.alice.ID )
	id := make201( t , alice , "/api/zones" , zoneBody( "Home" , nil ) )
	// The filter as the zone answers it, in one line.
	expect := func( changes fiber.Map , want string ) {
		t.Helper()
		status , row := send( t , alice , "/api/zones/" + id , zoneBody( "Home" , changes ) )
		if got := fmt.Sprint( row[ "filter" ] ); status != 200 || got != want { t.Fatalf( "%d %s, not %s" , status , got , want ) }
		if got := fmt.Sprint( rowsOf( t , alice , "/api/zones" , "zones" )[ "Home" ][ "filter" ] ); got != want { t.Fatalf( "listed as %s" , got ) }
	}
	const none = "map[callsigns:[] classes:[] military:false registrations:[] skip_hidden_owner:false skip_medical:false types:[]]"
	const both = "map[callsigns:[] classes:[helicopter tanker] military:true registrations:[N*PD] skip_hidden_owner:false skip_medical:false types:[]]"
	expect( nil , none )
	expect( fiber.Map{ "filter": fiber.Map{ "military": true , "classes": []string{ "tanker" , "helicopter" , "tanker" } , "registrations": []string{ " n*pd " , "N*PD" } } } , both )
	// A change that says nothing about it keeps it, and an empty one removes it.
	expect( nil , both )
	expect( fiber.Map{ "filter": fiber.Map{ "types": []string{ "C17" } } } , "map[callsigns:[] classes:[] military:false registrations:[] skip_hidden_owner:false skip_medical:false types:[C17]]" )
	const no_medical = "map[callsigns:[] classes:[] military:false registrations:[] skip_hidden_owner:false skip_medical:true types:[]]"
	expect( fiber.Map{ "filter": fiber.Map{ "skip_medical": true } } , no_medical )
	expect( nil , no_medical )
	const no_hidden = "map[callsigns:[] classes:[] military:false registrations:[] skip_hidden_owner:true skip_medical:true types:[]]"
	expect( fiber.Map{ "filter": fiber.Map{ "skip_medical": true , "skip_hidden_owner": true } } , no_hidden )
	expect( nil , no_hidden )
	expect( fiber.Map{ "filter": fiber.Map{} } , none )
	many := []string{}
	for index := range 21 { many = append( many , fmt.Sprintf( "C%d" , index ) ) }
	for name , wrong := range map[ string ]fiber.Map{ "no such class": { "classes": []string{ "broom" } } , "only a wildcard": { "callsigns": []string{ "*" } } , "not a pattern": { "types": []string{ "C17!" } } , "too many": { "types": many } } {
		if status , reply := send( t , alice , "/api/zones/" + id , zoneBody( "Home" , fiber.Map{ "filter": wrong } ) ); status != 400 { t.Errorf( "%s: %d %v" , name , status , reply ) }
	}
	expect( nil , none )

	// Where a civilian aircraft is heard leaves out a zone for military ones.
	areas := func( filter fiber.Map ) ( count int ) {
		t.Helper()
		if status , reply := send( t , alice , "/api/zones/" + id , zoneBody( "Home" , fiber.Map{ "filter": filter } ) ); status != 200 { t.Fatalf( "%d %v" , status , reply ) }
		_ , reply := alice.do( t , http.MethodGet , "/api/zones/hearable?kind=airliner&altitude_ft=5000&civilian=true" , nil )
		count = len( reply[ "areas" ].([]any) )
		return
	}
	if count := areas( fiber.Map{} ); count != 1 { t.Errorf( "no filter: %d" , count ) }
	if count := areas( fiber.Map{ "military": true } ); count != 0 { t.Errorf( "military: %d" , count ) }
	if count := areas( fiber.Map{ "military": true , "classes": []string{ "airliner" } } ); count != 1 { t.Errorf( "military or airliners: %d" , count ) }
}
