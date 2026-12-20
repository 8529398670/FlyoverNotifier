package routes

import (
	http "net/http"
	httptest "net/http/httptest"
	testing "testing"
	time "time"

	adsb "flyovernotifier/server/adsb"
	config "flyovernotifier/server/config"
	flyover "flyovernotifier/server/flyover"
	geo "flyovernotifier/server/geo"
	models "flyovernotifier/server/models"
)

func listIn( t *testing.T , row any , name string ) ( rows []map[ string ]any ) {
	t.Helper()
	list , ok := row.( map[ string ]any )[ name ].( []any )
	if ok == false { t.Fatalf( "no %s in %v" , name , row ) }
	for _ , each := range list { rows = append( rows , each.( map[ string ]any ) ) }
	return
}

func TestOverhead( t *testing.T ) {
	fixture := newAuthFixture( t )
	// Over Home, on its way there from the west, over it too high to hear, on
	// the ground, and 5 km off and leaving.
	server := httptest.NewServer( http.HandlerFunc( func( reply http.ResponseWriter , _ *http.Request ) {
		reply.Write( []byte( `{"ac":[
			{"hex":"aaa001","flight":"OVER","t":"B738","lat":42,"lon":-71,"alt_geom":3000,"gs":1,"track":90,"seen_pos":0},
			{"hex":"aaa002","flight":"COMING","t":"B738","lat":42,"lon":-71.2,"alt_geom":3000,"gs":250,"track":90,"seen_pos":0},
			{"hex":"aaa003","flight":"HIGH","t":"C172","lat":42,"lon":-71,"alt_geom":40000,"gs":1,"track":90,"seen_pos":0},
			{"hex":"aaa004","flight":"GROUND","lat":42,"lon":-71,"alt_baro":"ground","seen_pos":0},
			{"hex":"aaa005","flight":"AWAY","t":"C172","lat":42,"lon":-70.93,"alt_geom":9000,"gs":100,"track":90,"seen_pos":0}]}` ) )
	} ) )
	defer server.Close()
	fixture.cfg.Flyover = config.FlyoverSection{ Enabled: true , ADSBFiURL: server.URL }
	client := fixture.signIn( t , fixture.alice.ID )
	settings := models.ZoneSettings{ Name: "Home" , Shape: models.ShapeCircle , Center: geo.Point{ Lat: 42 , Lon: -71 } , RadiusM: 1000 , Mode: models.ModeHearing , Sensitivity: 3 , LeadMinutes: 3 , Enabled: true }
	create := func( user_id uint64 , change func( settings *models.ZoneSettings ) ) ( zone *models.Zone ) {
		changed := settings
		change( &changed )
		zone , err := models.CreateZone( fixture.store , user_id , changed , models.ZoneDevice{} )
		if err != nil { t.Fatal( err ) }
		return
	}
	home := create( fixture.alice.ID , func( *models.ZoneSettings ) {} )
	create( fixture.alice.ID , func( changed *models.ZoneSettings ) { changed.Name , changed.Enabled = "Beach House" , false } )
	create( fixture.alice.ID , func( changed *models.ZoneSettings ) { changed.Name , changed.Shape = "Phone" , models.ShapeFollow } )
	create( fixture.owner.ID , func( changed *models.ZoneSettings ) { changed.Name = "Theirs" } )
	wanted , _ := flyover.WantedFor( home , flyover.Spot{} , false )
	feed := fixture.handlers.Feed
	feed.Watch( []adsb.Asker{ { Areas: []adsb.Area{ flyover.AreaFor( wanted ) } } } )
	feed.Start()
	defer feed.Close()
	choice := flyover.ChoiceOf( &models.FlyoverPrefs{} )
	for until := time.Now().Add( 10 * time.Second ); len( feed.Aircraft( choice ) ) < 5; time.Sleep( 20 * time.Millisecond ) {
		if time.Now().After( until ) { t.Fatal( "the feed stayed empty" ) }
	}

	status , reply := client.do( t , http.MethodGet , "/api/overhead" , nil )
	zones := listIn( t , reply , "zones" )
	if status != 200 || len( zones ) != 2 || zones[ 0 ][ "zone_id" ] != home.ID || zones[ 0 ][ "status" ] != "watching" || zones[ 1 ][ "status" ] != "no_position" { t.Fatalf( "%d %v" , status , reply ) }
	names := func( rows []map[ string ]any ) ( list map[ string ]bool ) {
		list = map[ string ]bool{}
		for _ , row := range rows { list[ row[ "name" ].( string ) ] = row[ "counts" ].( bool ) }
		return
	}
	now , coming := names( listIn( t , zones[ 0 ] , "now" ) ) , names( listIn( t , zones[ 0 ] , "coming" ) )
	if high , listed := now[ "HIGH" ]; len( now ) != 2 || now[ "OVER" ] == false || listed == false || high { t.Fatalf( "now: %v" , now ) }
	if len( coming ) != 1 || coming[ "COMING" ] == false { t.Fatalf( "coming: %v" , coming ) }
	if len( listIn( t , reply , "credits" ) ) != 1 { t.Fatalf( "%v" , reply[ "credits" ] ) }

	_ , reply = client.do( t , http.MethodGet , "/api/overhead?zone=home&within_m=6000" , nil )
	if zones = listIn( t , reply , "zones" ); len( zones ) != 1 || len( listIn( t , zones[ 0 ] , "now" ) ) != 3 { t.Fatalf( "%v" , reply ) }
	_ , reply = client.do( t , http.MethodGet , "/api/overhead?zone=beach" , nil )
	if zones = listIn( t , reply , "zones" ); len( zones ) != 1 || zones[ 0 ][ "status" ] != "off" { t.Fatalf( "%v" , reply ) }
	for path , want := range map[ string ]int{ "/api/overhead?zone=theirs": 404 , "/api/passes?zone=theirs": 404 , "/api/overhead?within_m=-1": 400 } {
		if status , _ = client.do( t , http.MethodGet , path , nil ); status != want { t.Fatalf( "%s: %d" , path , status ) }
	}
}

func TestPasses( t *testing.T ) {
	fixture := newAuthFixture( t )
	client := fixture.signIn( t , fixture.alice.ID )
	settings := models.ZoneSettings{ Name: "Home" , Shape: models.ShapeCircle , Center: geo.Point{ Lat: 42 , Lon: -71 } , RadiusM: 1000 , Mode: models.ModeHearing , Sensitivity: 3 , LeadMinutes: 3 , Enabled: true }
	home , err := models.CreateZone( fixture.store , fixture.alice.ID , settings , models.ZoneDevice{} )
	if err != nil { t.Fatal( err ) }
	settings.Name , settings.Shape = "Phone" , models.ShapeFollow
	phone , err := models.CreateZone( fixture.store , fixture.alice.ID , settings , models.ZoneDevice{} )
	if err != nil { t.Fatal( err ) }
	start := time.Now().UTC().Truncate( time.Second )
	save := func( visit models.Visit ) {
		record := &models.TrafficHour{ ZoneID: home.ID , Place: home.TrafficPlace() , Hour: visit.At.Truncate( time.Hour ) , Visits: []models.Visit{ visit } }
		if save_err := models.SaveTraffic( fixture.store , []*models.TrafficHour{ record } ); save_err != nil { t.Fatal( save_err ) }
	}
	// AwayM is to the middle of the circle.
	save( models.Visit{ Hex: "a1" , Flight: "LOUD" , Type: "C17" , Military: true , At: start.Add( -20 * time.Minute ) , AwayM: 500 , AltitudeFt: 2000 } )
	save( models.Visit{ Hex: "a2" , Flight: "FAR" , Type: "C172" , At: start.Add( -10 * time.Minute ) , AwayM: 13000 , AltitudeFt: 5000 } )
	save( models.Visit{ Hex: "a3" , Flight: "OLD" , Type: "C17" , At: start.Add( -90 * time.Minute ) , AwayM: 500 , AltitudeFt: 2000 } )
	save( models.Visit{ Hex: "a4" , Flight: "TWICE" , Type: "B738" , At: start.Add( -6 * time.Minute ) , AwayM: 900 , AltitudeFt: 2000 } )
	fixture.handlers.Passed = func( _ string , zone *models.Zone ) ( visits []models.Visit ) {
		if zone.ID == home.ID { visits = []models.Visit{ { Hex: "a4" , Flight: "TWICE" , Type: "B738" , At: start.Add( -5 * time.Minute ) , AwayM: 100 , AltitudeFt: 2000 } } }
		return
	}
	for _ , alert := range []*models.FlyoverAlert{
		{ UserID: fixture.alice.ID , ZoneID: home.ID , Hex: "a1" , Name: "LOUD" , CreatedAt: start.Add( -23 * time.Minute ) , PassAt: start.Add( -21 * time.Minute ) },
		{ UserID: fixture.alice.ID , ZoneID: phone.ID , ZoneName: "Phone" , Hex: "b1" , Name: "WALK" , CreatedAt: start.Add( -33 * time.Minute ) , PassAt: start.Add( -30 * time.Minute ) },
		{ UserID: fixture.alice.ID , ZoneID: phone.ID , ZoneName: "Phone" , Hex: "b2" , Name: "SOON" , CreatedAt: start , PassAt: start.Add( 3 * time.Minute ) },
	} {
		if err = models.SaveFlyoverAlert( fixture.store , alert ); err != nil { t.Fatal( err ) }
	}
	for query , want := range map[ string ]string{
		"": "TWICE LOUD WALK " , "?zone=home": "TWICE LOUD " , "?zone=" + phone.ID: "WALK " , "?zone=home&within_m=16000": "TWICE FAR LOUD ",
		"?minutes=120": "TWICE LOUD WALK OLD " , "?military=true": "LOUD " , "?q=c17": "LOUD " , "?limit=1": "TWICE ",
	} {
		status , reply := client.do( t , http.MethodGet , "/api/passes" + query , nil )
		got := ""
		for _ , row := range listIn( t , reply , "passes" ) {
			got += row[ "name" ].( string ) + " "
			if alerted := row[ "alert_id" ] != ""; alerted != ( row[ "name" ] == "LOUD" || row[ "name" ] == "WALK" ) { t.Fatalf( "%v" , row ) }
			if row[ "name" ] == "TWICE" && row[ "at" ] != start.Add( -5 * time.Minute ).Format( time.RFC3339 ) { t.Fatalf( "not the closer one: %v" , row ) }
		}
		if status != 200 || got != want { t.Fatalf( "%q: %d %q, not %q" , query , status , got , want ) }
	}
}
