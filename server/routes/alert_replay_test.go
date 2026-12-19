package routes

import (
	http "net/http"
	testing "testing"
	time "time"

	geo "flyovernotifier/server/geo"
	models "flyovernotifier/server/models"
)

func TestAlertReplay( t *testing.T ) {
	fixture := newAuthFixture( t )
	client := fixture.signIn( t , fixture.alice.ID )
	center := geo.Point{ Lat: 42 , Lon: -71 }
	settings := models.ZoneSettings{ Name: "Home" , Shape: models.ShapeCircle , Center: center , RadiusM: 1000 , Mode: models.ModeHearing , Sensitivity: 3 , LeadMinutes: 3 , Enabled: true }
	zone , err := models.CreateZone( fixture.store , fixture.alice.ID , settings , models.ZoneDevice{} )
	if err != nil { t.Fatal( err ) }
	start := time.Now().UTC().Add( -time.Hour )
	save := func( user_id uint64 , zone_id string , overhead bool ) ( alert *models.FlyoverAlert ) {
		alert = &models.FlyoverAlert{ UserID: user_id , ZoneID: zone_id , ZoneName: "Home" , Hex: "abc123" , Name: "ONE" , CreatedAt: start , PassAt: start.Add( 2 * time.Minute ) , FromDeg: 270 , DistanceM: 500 , Overhead: overhead }
		if save_err := models.SaveFlyoverAlert( fixture.store , alert ); save_err != nil { t.Fatal( save_err ) }
		return
	}
	get := func( alert *models.FlyoverAlert ) ( status int , reply map[ string ]any ) {
		status , reply = client.do( t , http.MethodGet , "/api/alerts/" + alert.ID + "/replay" , nil )
		return
	}

	recorded := save( fixture.alice.ID , zone.ID , true )
	replay := &models.AlertReplay{ AlertID: recorded.ID , UserID: fixture.alice.ID , CreatedAt: start , Zone: models.ReplayZoneOf( &zone.ZoneSettings ) , Done: true }
	for seconds := -120.0; seconds <= 120; seconds += 10 {
		replay.Flown = append( replay.Flown , models.ReplayFix{ Point: geo.Move( center , 90 , seconds * 100 ) , At: start.Add( time.Duration( 120 + seconds ) * time.Second ) } )
	}
	if err = models.SaveAlertReplay( fixture.store , replay ); err != nil { t.Fatal( err ) }
	status , reply := get( recorded )
	if status != 200 || reply[ "kind" ] != "recorded" || reply[ "live" ] != false || len( reply[ "flown" ].( []any ) ) != 25 { t.Fatalf( "%d %v" , status , reply ) }
	if nearest := reply[ "nearest" ].( map[ string ]any ); nearest[ "distance_m" ] != 0.0 { t.Fatalf( "%v" , nearest ) }

	// Nothing said how high it was, so nothing says how loud.
	if rule := reply[ "rule" ].( map[ string ]any ); rule[ "saved" ] != false || rule[ "heard_above_db" ] != 48.0 { t.Fatalf( "%v" , rule ) }
	if first := reply[ "flown" ].( []any )[ 0 ].( map[ string ]any ); first[ "db" ] != nil || first[ "reach_m" ] != nil { t.Fatalf( "%v" , first ) }

	heard := save( fixture.alice.ID , zone.ID , true )
	feet := 3000.0
	replay.AlertID , replay.Rule = heard.ID , &models.ReplayRule{ Mode: models.ModeHearing , Kind: "regional" , HeardAboveDb: 54 }
	for index := range replay.Flown { replay.Flown[ index ].AltitudeFt = &feet }
	if err = models.SaveAlertReplay( fixture.store , replay ); err != nil { t.Fatal( err ) }
	_ , reply = get( heard )
	flown := reply[ "flown" ].( []any )
	if rule := reply[ "rule" ].( map[ string ]any ); rule[ "saved" ] != true || rule[ "heard_above_db" ] != 54.0 { t.Fatalf( "%v" , rule ) }
	if flown[ 0 ].( map[ string ]any )[ "counts" ] != false || flown[ 12 ].( map[ string ]any )[ "counts" ] != true { t.Fatalf( "%v" , flown ) }
	reaches := map[ any ]bool{}
	for _ , area := range reply[ "hearable" ].( []any ) { reaches[ area.( map[ string ]any )[ "reach_m" ] ] = true }
	if reaches[ flown[ 0 ].( map[ string ]any )[ "reach_m" ] ] == false { t.Fatalf( "no outline for %v in %v" , flown[ 0 ] , reaches ) }

	if status , reply = get( save( fixture.alice.ID , zone.ID , true ) ); status != 200 || reply[ "kind" ] != "estimated" || len( reply[ "line" ].( []any ) ) != 3 { t.Fatalf( "%d %v" , status , reply ) }
	if status , reply = get( save( fixture.alice.ID , zone.ID , false ) ); status != 200 || reply[ "kind" ] != "none" { t.Fatalf( "%d %v" , status , reply ) }
	if status , reply = get( save( fixture.alice.ID , "gone" , true ) ); status != 200 || reply[ "kind" ] != "none" || reply[ "zone" ] != nil { t.Fatalf( "%d %v" , status , reply ) }
	if status , _ = get( save( fixture.owner.ID , zone.ID , true ) ); status != 404 { t.Fatalf( "someone else's alert: %d" , status ) }
}
