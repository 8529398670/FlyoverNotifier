package flyover

import (
	filepath "path/filepath"
	strings "strings"
	testing "testing"
	time "time"

	adsb "flyovernotifier/server/adsb"
	config "flyovernotifier/server/config"
	db "flyovernotifier/server/db"
	instances "flyovernotifier/server/instances"
	models "flyovernotifier/server/models"
)

// The engine itself, with an aircraft 40 seconds from the zone.
func TestAWatchAlertsUntilItEnds( t *testing.T ) {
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
	if _ , err = models.CreateZone( store , user.ID , models.ZoneSettings{ Name: "Road" , Shape: models.ShapeCircle , Center: home , RadiusM: 1000 , Mode: models.ModeOverhead , Sensitivity: 3 , LeadMinutes: 3 , Enabled: true , Push: true , AlertWhen: models.WhenStarted } , models.ZoneDevice{} ); err != nil { t.Fatal( err ) }

	zones , err := models.ListZones( store , user.ID )
	if err != nil { t.Fatal( err ) }
	now := time.Now()
	settings := config.NewStaticHolder( cfg )
	// alerts is how many a fresh engine sends, and how many areas it asks for
	// to alert about and only to learn from. It learns either way.
	alerts := func( store *db.Store ) ( sent int , asked int , learning int ) {
		engine := NewEngine( manager , settings , adsb.New( manager.Control() , settings ) , NewLive() , NewViews() , func( string , *models.FlyoverAlert , models.AlertWays ) { sent++ } )
		engine.seeded[ instance.IID ] = true
		askers := []adsb.Asker{}
		// Reported every 10 seconds until it is confirmed, the last time now.
		for before := 20; before >= 0; before -= 10 {
			at := now.Add( -time.Duration( before ) * time.Second )
			var look_err error
			askers , look_err = engine.lookAt( instance.IID , store , func( adsb.Choice ) []adsb.Aircraft { return []adsb.Aircraft{ *flying( at , 270 , 5000 + 100 * float64( before ) , 90 ) } } , at )
			if look_err != nil { t.Fatal( look_err ) }
		}
		for _ , asker := range askers { asked , learning = asked + len( asker.Areas ) , learning + len( asker.Learning ) }
		if len( engine.traffic.passing ) != 1 { t.Fatalf( "%d visits are being learned from" , len( engine.traffic.passing ) ) }
		return
	}
	if sent , asked , learning := alerts( store ); sent != 0 || asked != 0 || learning != 1 { t.Fatalf( "not started: %d %d %d" , sent , asked , learning ) }
	for length , want := range map[ time.Duration ]int{ time.Hour: 1 , 20 * time.Second: 0 } {
		if _ , err = models.WatchZone( store , user.ID , zones[ 0 ].ID , length , now ); err != nil { t.Fatal( err ) }
		if sent , asked , learning := alerts( store ); sent != want || asked != 1 || learning != 0 { t.Fatalf( "%s: %d %d %d" , length , sent , asked , learning ) }
	}
	if _ , err = models.WatchZone( store , user.ID , zones[ 0 ].ID , time.Hour , now.Add( -2 * time.Hour ) ); err != nil { t.Fatal( err ) }
	if sent , asked , learning := alerts( store ); sent != 0 || asked != 0 || learning != 1 { t.Fatalf( "over: %d %d %d" , sent , asked , learning ) }

	changed := zones[ 0 ].ZoneSettings
	changed.AlertWhen = models.WhenAny
	if _ , err = models.UpdateZone( store , user.ID , zones[ 0 ].ID , changed , nil , models.Keep{} ); err != nil { t.Fatal( err ) }
	if sent , _ , _ := alerts( store ); sent != 1 { t.Fatalf( "any time: %d" , sent ) }

	// While they are there, with no position known any more: the page is closed.
	changed.AlertWhen = models.WhenThere
	if _ , err = models.UpdateZone( store , user.ID , zones[ 0 ].ID , changed , nil , models.Keep{} ); err != nil { t.Fatal( err ) }
	nobody := func( string ) bool { return false }
	for place , want := range map[ string ]int{ zones[ 0 ].ID: 1 , "": 0 } {
		if err = models.MoveArrivals( store , user.ID , "phone" , place , nobody , now ); err != nil { t.Fatal( err ) }
		if sent , _ , _ := alerts( store ); sent != want { t.Fatalf( "there %q: %d" , place , sent ) }
	}

	// The zone that follows them waits meanwhile, unless it was started.
	around := &models.Zone{ ZoneSettings: models.ZoneSettings{ Shape: models.ShapeFollow } , PausedBy: "z" }
	if around.AlertsAt( now ) { t.Fatal( "it is paused" ) }
	until := now.Add( time.Hour )
	around.WatchUntil = &until
	if around.AlertsAt( now ) == false { t.Fatal( "it was started by hand" ) }

	// Only a zone that is on and stays in one place learns.
	off , follows := zones[ 0 ].ZoneSettings , zones[ 0 ].ZoneSettings
	off.Enabled , follows.Shape = false , models.ShapeFollow
	for _ , settings_now := range []models.ZoneSettings{ off , follows } {
		if _ , err = models.UpdateZone( store , user.ID , zones[ 0 ].ID , settings_now , nil , models.Keep{} ); err != nil { t.Fatal( err ) }
		live := NewLive()
		engine := NewEngine( manager , settings , adsb.New( manager.Control() , settings ) , live , NewViews() , func( string , *models.FlyoverAlert , models.AlertWays ) {} )
		askers , look_err := engine.lookAt( instance.IID , store , func( adsb.Choice ) []adsb.Aircraft { return []adsb.Aircraft{ *flying( now , 270 , 5000 , 90 ) } } , now )
		if look_err != nil || len( askers ) != 0 || len( engine.traffic.passing ) != 0 { t.Fatalf( "%s %v: %v %v" , settings_now.Shape , settings_now.Enabled , askers , look_err ) }
	}
}
