package flyover

import (
	filepath "path/filepath"
	strings "strings"
	testing "testing"
	time "time"

	adsb "flyovernotifier/server/adsb"
	config "flyovernotifier/server/config"
	geo "flyovernotifier/server/geo"
	instances "flyovernotifier/server/instances"
	models "flyovernotifier/server/models"
)

// Each person's questions go out with their own key, else their instance's,
// and are counted on the key they used.
func TestTheKeysAPersonsZonesAreAskedWith( t *testing.T ) {
	folder := t.TempDir()
	cfg := &config.Config{ ProjectName: "Test" , AppDir: folder , DatabasePath: filepath.Join( folder , "test.db" ) , SecretKey: strings.Repeat( "ab" , 32 ) , Flyover: config.FlyoverSection{ Enabled: true } }
	manager , err := instances.Open( cfg )
	if err != nil { t.Fatal( err ) }
	defer manager.Close()
	instance , err := manager.Create( "Test" )
	if err != nil { t.Fatal( err ) }
	store , release , err := manager.Acquire( instance.IID )
	if err != nil { t.Fatal( err ) }
	defer release()

	people := map[ uint64 ]string{}
	for _ , name := range []string{ "Alice" , "Bob" } {
		user , create_err := models.CreateUser( store , name , models.RoleUser )
		if create_err != nil { t.Fatal( create_err ) }
		people[ user.ID ] = name
		settings := models.ZoneSettings{ Name: "Home" , Shape: models.ShapeCircle , Center: geo.Point{ Lat: 42.36 , Lon: -71.06 } , RadiusM: 1000 , Mode: models.ModeHearing , Sensitivity: 3 , LeadMinutes: 3 , Enabled: true }
		if _ , err = models.CreateZone( store , user.ID , settings , models.ZoneDevice{} ); err != nil { t.Fatal( err ) }
		if name == "Alice" { err = models.SetSourceKey( store , user.ID , adsb.SourceADSBExchange , "alices" ) }
		if err != nil { t.Fatal( err ) }
	}
	if err = models.SetSourceKey( store , 0 , adsb.SourceADSBExchange , "instances" ); err != nil { t.Fatal( err ) }

	settings := config.NewStaticHolder( cfg )
	engine := NewEngine( manager , settings , adsb.New( manager.Control() , settings ) , NewLive() , NewViews() , nil )
	askers , err := engine.lookAt( instance.IID , store , func( adsb.Choice ) []adsb.Aircraft { return nil } , time.Now() )
	if err != nil || len( askers ) != 2 { t.Fatalf( "%d askers, %v" , len( askers ) , err ) }
	used := map[ string ]bool{}
	for _ , asker := range askers {
		key := asker.Keys[ adsb.SourceADSBExchange ]
		used[ key.Secret ] = true
		if _ , has := asker.Keys[ adsb.SourceFlyItaly ]; has { t.Fatal( "a key nobody set" ) }
		if key.Secret == "alices" {
			if ok , spend_err := key.Spend( adsb.SourceADSBExchange , 1 , 10 , time.Now() ); ok == false || spend_err != nil { t.Fatalf( "%v %v" , ok , spend_err ) }
		}
	}
	if used[ "alices" ] == false || used[ "instances" ] == false { t.Fatalf( "%v" , used ) }
	for user_id , name := range people {
		if name != "Alice" { continue }
		record , _ := models.GetSource( store , user_id , adsb.SourceADSBExchange )
		if record.UsedToday( time.Now() ) != 1 { t.Fatal( "Alice's request was not counted on her key" ) }
	}
	shared , _ := models.GetSource( store , 0 , adsb.SourceADSBExchange )
	if shared.UsedToday( time.Now() ) != 0 { t.Fatal( "Alice's request was counted on the instance's key" ) }
}

// A zone alerts the way its map says when it uses the map's notifications,
// and a map whose alerts are off asks only to learn.
func TestAMapsNotificationsAreItsZones( t *testing.T ) {
	folder := t.TempDir()
	cfg := &config.Config{ ProjectName: "Test" , AppDir: folder , DatabasePath: filepath.Join( folder , "test.db" ) , SecretKey: strings.Repeat( "ab" , 32 ) , Flyover: config.FlyoverSection{ Enabled: true } }
	manager , err := instances.Open( cfg )
	if err != nil { t.Fatal( err ) }
	defer manager.Close()
	instance , err := manager.Create( "Test" )
	if err != nil { t.Fatal( err ) }
	store , release , err := manager.Acquire( instance.IID )
	if err != nil { t.Fatal( err ) }
	defer release()
	user , err := models.CreateUser( store , "Alice" , models.RoleUser )
	if err != nil { t.Fatal( err ) }
	settings := models.MapSettings{ Name: "Boston" , Center: home , Zoom: 9 , Alerts: true , IPB: true , Pushover: true , Urgency: models.UrgencyEmergency , Sound: "siren" }
	saved , err := models.CreateMap( store , user.ID , settings , nil )
	if err != nil { t.Fatal( err ) }
	zone := models.ZoneSettings{ Name: "Shared" , Shape: models.ShapeCircle , Center: home , RadiusM: 1000 , Mode: models.ModeOverhead , Sensitivity: 3 , LeadMinutes: 3 , Enabled: true , Push: true , MapID: saved.ID , UseMapAlerts: true }
	if _ , err = models.CreateZone( store , user.ID , zone , models.ZoneDevice{} ); err != nil { t.Fatal( err ) }
	zone.Name , zone.UseMapAlerts = "Own" , false
	if _ , err = models.CreateZone( store , user.ID , zone , models.ZoneDevice{} ); err != nil { t.Fatal( err ) }

	sent := map[ string ]*models.Zone{}
	holder := config.NewStaticHolder( cfg )
	engine := NewEngine( manager , holder , adsb.New( manager.Control() , holder ) , NewLive() , NewViews() , func( _ string , told *models.Zone , alert *models.FlyoverAlert ) {
		if alert.MapID != saved.ID || alert.MapName != "Boston" { t.Errorf( "%v" , alert ) }
		sent[ told.Name ] = told
	} )
	now := time.Now()
	coming := func( adsb.Choice ) []adsb.Aircraft { return []adsb.Aircraft{ *flying( now , 270 , 3000 , 90 ) } }
	if _ , err = engine.lookAt( instance.IID , store , coming , now ); err != nil { t.Fatal( err ) }
	if len( sent ) != 2 { t.Fatalf( "%v" , sent ) }
	if sent[ "Shared" ].Push || sent[ "Shared" ].IPB == false { t.Fatal( "the map's choice was not used" ) }
	if sent[ "Shared" ].Pushover == false || sent[ "Shared" ].Urgency != models.UrgencyEmergency { t.Fatal( "the map's Pushover choice was not used" ) }
	if sent[ "Shared" ].Sound != "siren" || sent[ "Own" ].Sound != "" { t.Fatal( "the map's sound is for the zones that use its notifications" ) }
	if sent[ "Own" ].Pushover || sent[ "Own" ].Urgency != "" { t.Fatal( "the zone did not keep its own Pushover choice" ) }
	if sent[ "Own" ].Push == false || sent[ "Own" ].IPB { t.Fatal( "the zone's own choice was not used" ) }

	settings.Alerts = false
	if _ , err = models.UpdateMap( store , user.ID , saved.ID , settings , models.Keep{} ); err != nil { t.Fatal( err ) }
	if askers , _ := engine.lookAt( instance.IID , store , coming , now ); len( askers ) != 1 || len( askers[ 0 ].Areas ) != 0 || len( askers[ 0 ].Learning ) != 2 { t.Fatalf( "%v" , askers ) }
	engine.views.Look( instance.IID , user.ID , "" , []adsb.Area{ { Lat: 48 , Lon: 2 , RadiusNm: 50 } } )
	if askers , _ := engine.lookAt( instance.IID , store , coming , now ); len( askers ) != 1 || len( askers[ 0 ].Views ) != 1 { t.Fatalf( "an open map is not asked for: %v" , askers ) }
}
