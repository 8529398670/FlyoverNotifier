package routes

import (
	http "net/http"
	testing "testing"
	time "time"

	geo "flyovernotifier/server/geo"
	models "flyovernotifier/server/models"
)

func TestZoneAnalysis( t *testing.T ) {
	fixture := newAuthFixture( t )
	client := fixture.signIn( t , fixture.alice.ID )
	settings := models.ZoneSettings{ Name: "Home" , Shape: models.ShapeCircle , Center: geo.Point{ Lat: 42 , Lon: -71 } , RadiusM: 1000 , Mode: models.ModeHearing , Sensitivity: 3 , LeadMinutes: 3 , Enabled: true }
	zone , err := models.CreateZone( fixture.store , fixture.alice.ID , settings , models.ZoneDevice{} )
	if err != nil { t.Fatal( err ) }
	other , err := models.CreateZone( fixture.store , fixture.owner.ID , settings , models.ZoneDevice{} )
	if err != nil { t.Fatal( err ) }

	hour := time.Now().UTC().Truncate( time.Hour ).Add( -2 * time.Hour )
	visit := models.Visit{ Hex: "abc123" , Flight: "ONE" , Type: "C17" , At: hour.Add( 5 * time.Minute ) , AwayM: 3000 , AltitudeFt: 5000 }
	record := &models.TrafficHour{ ZoneID: zone.ID , Place: zone.TrafficPlace() , Hour: hour , WatchedSeconds: 1800 , Visits: []models.Visit{ visit } }
	// The second is the same visit, cut in two by a restart, and closer.
	closer := *record
	visit.At , visit.AwayM = visit.At.Add( time.Minute ) , 2500
	closer.Visits = []models.Visit{ visit }
	for _ , each := range []*models.TrafficHour{ record , &closer } {
		if err = models.SaveTraffic( fixture.store , []*models.TrafficHour{ each } ); err != nil { t.Fatal( err ) }
	}
	path := "/api/zones/" + zone.ID + "/analysis"
	status , reply := client.do( t , http.MethodGet , path + "?time_zone=America/New_York" , nil )
	if status != 200 || reply[ "visits" ] != 1.0 || reply[ "watched_hours" ] != 1.0 { t.Fatalf( "%d %v" , status , reply ) }
	if _ , reply = client.do( t , http.MethodGet , path + "?within_m=1000" , nil ); reply[ "visits" ] != 0.0 { t.Fatalf( "%v" , reply ) }
	for bad , want := range map[ string ]int{ path + "?time_zone=Nowhere": 400 , path + "?days=999": 400 , "/api/zones/" + other.ID + "/analysis": 404 } {
		if status , _ = client.do( t , http.MethodGet , bad , nil ); status != want { t.Fatalf( "%s: %d" , bad , status ) }
	}

	// Resized it keeps what it learned, moved it starts over, and moved back
	// it has it again.
	visits := func( change func( settings *models.ZoneSettings ) ) ( count any ) {
		changed := settings
		change( &changed )
		if _ , update_err := models.UpdateZone( fixture.store , fixture.alice.ID , zone.ID , changed , nil , models.Keep{} ); update_err != nil { t.Fatal( update_err ) }
		_ , answer := client.do( t , http.MethodGet , path , nil )
		count = answer[ "visits" ]
		return
	}
	if got := visits( func( changed *models.ZoneSettings ) { changed.RadiusM = 2000 } ); got != 1.0 { t.Fatalf( "resized: %v" , got ) }
	if got := visits( func( changed *models.ZoneSettings ) { changed.Center.Lat = 43 } ); got != 0.0 { t.Fatalf( "moved: %v" , got ) }
	if got := visits( func( *models.ZoneSettings ) {} ); got != 1.0 { t.Fatalf( "moved back: %v" , got ) }

	if removed , purge_err := models.PurgeTraffic( fixture.store , 24 * time.Hour ); purge_err != nil || removed != 0 { t.Fatalf( "%d %v" , removed , purge_err ) }
	if removed , purge_err := models.PurgeTraffic( fixture.store , time.Hour ); purge_err != nil || removed != 1 { t.Fatalf( "%d %v" , removed , purge_err ) }
}
