package routes

import (
	http "net/http"
	httptest "net/http/httptest"
	testing "testing"
	time "time"

	config "flyovernotifier/server/config"
	geo "flyovernotifier/server/geo"
	models "flyovernotifier/server/models"
)

func TestAnAlertsAircraftIsFollowed( t *testing.T ) {
	fixture := newAuthFixture( t )
	// Every aircraft has its own answer, as one is asked about once a minute.
	server := httptest.NewServer( http.HandlerFunc( func( reply http.ResponseWriter , _ *http.Request ) {
		reply.Write( []byte( `{"ac":[
			{"hex":"aaa001","flight":"ONE","lat":42.1,"lon":-71,"alt_geom":3000,"gs":200,"track":90,"seen_pos":1},
			{"hex":"aaa002","flight":"OTHER","lat":42.1,"lon":-71,"alt_geom":3000,"gs":200,"track":90,"seen_pos":1},
			{"hex":"aaa003","flight":"ONE","lat":42.1,"lon":-71,"alt_baro":"ground","seen_pos":1}]}` ) )
	} ) )
	defer server.Close()
	fixture.cfg.Flyover = config.FlyoverSection{ Enabled: true , ADSBFiAircraftURL: server.URL }
	client := fixture.signIn( t , fixture.alice.ID )
	settings := models.ZoneSettings{ Name: "Home" , Shape: models.ShapeCircle , Center: geo.Point{ Lat: 42 , Lon: -71 } , RadiusM: 1000 , Mode: models.ModeHearing , Sensitivity: 3 , LeadMinutes: 3 , Enabled: true }
	zone , err := models.CreateZone( fixture.store , fixture.alice.ID , settings , models.ZoneDevice{} )
	if err != nil { t.Fatal( err ) }
	save := func( user_id uint64 , hex string , ago time.Duration ) ( id string ) {
		at := time.Now().Add( -ago )
		alert := &models.FlyoverAlert{ UserID: user_id , ZoneID: zone.ID , ZoneName: "Home" , Hex: hex , Name: "ONE" , CreatedAt: at , PassAt: at.Add( time.Minute ) }
		if save_err := models.SaveFlyoverAlert( fixture.store , alert ); save_err != nil { t.Fatal( save_err ) }
		if save_err := models.SaveAlertReplay( fixture.store , &models.AlertReplay{ AlertID: alert.ID , UserID: user_id , CreatedAt: at , Zone: models.ReplayZoneOf( &settings ) } ); save_err != nil { t.Fatal( save_err ) }
		id = alert.ID
		return
	}
	airborne := save( fixture.alice.ID , "aaa001" , time.Minute )
	want := map[ string ]string{
		airborne: "flying" , save( fixture.alice.ID , "aaa002" , time.Minute ): "landed" , save( fixture.alice.ID , "aaa003" , time.Minute ): "landed",
		save( fixture.alice.ID , "aaa004" , time.Minute ): "lost" , save( fixture.alice.ID , "aaa001" , 13 * time.Hour ): "lost",
	}
	theirs := save( fixture.owner.ID , "aaa001" , time.Minute )

	status , reply := client.do( t , http.MethodGet , "/api/alerts/flying" , nil )
	if ids , _ := reply[ "ids" ].( []any ); status != 200 || len( ids ) != 1 || ids[ 0 ] != airborne { t.Fatalf( "%d %v" , status , reply ) }
	for id , state := range want {
		if status , reply = client.do( t , http.MethodGet , "/api/alerts/" + id + "/live" , nil ); status != 200 || reply[ "state" ] != state { t.Fatalf( "%d %v, not %s" , status , reply , state ) }
		if ( reply[ "aircraft" ] != nil ) != ( state == "flying" ) { t.Fatalf( "%s: %v" , state , reply[ "aircraft" ] ) }
	}
	_ , reply = client.do( t , http.MethodGet , "/api/alerts/" + airborne + "/live" , nil )
	now := reply[ "aircraft" ].( map[ string ]any )
	if now[ "altitude_ft" ] != 3000.0 || now[ "db" ] == nil || len( reply[ "hearable" ].( []any ) ) != 1 || len( reply[ "path" ].( []any ) ) < 2 { t.Fatalf( "%v" , reply ) }
	if len( reply[ "flown" ].( []any ) ) != 1 { t.Fatalf( "%v" , reply[ "flown" ] ) }
	// Nothing new since then.
	if _ , reply = client.do( t , http.MethodGet , "/api/alerts/" + airborne + "/live?since=" + now[ "at" ].( string ) , nil ); len( reply[ "flown" ].( []any ) ) != 0 { t.Fatalf( "%v" , reply[ "flown" ] ) }
	if status , _ = client.do( t , http.MethodGet , "/api/alerts/" + airborne + "/live?since=noon" , nil ); status != 400 { t.Fatalf( "%d" , status ) }
	if status , _ = client.do( t , http.MethodGet , "/api/alerts/" + theirs + "/live" , nil ); status != 404 { t.Fatalf( "someone else's alert: %d" , status ) }

	if err = models.SetSourceChoice( fixture.store , fixture.alice.ID , []string{ "adsbfi" } , false ); err != nil { t.Fatal( err ) }
	if _ , reply = client.do( t , http.MethodGet , "/api/alerts/flying" , nil ); len( reply[ "ids" ].( []any ) ) != 0 { t.Fatalf( "a source they do not want was used: %v" , reply ) }
}
