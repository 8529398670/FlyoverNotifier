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
	saved , err := models.CreateMap( store , user.ID , models.MapSettings{ Name: "Drive" , Center: home , Zoom: 10 , Push: true } , nil )
	if err != nil { t.Fatal( err ) }
	if _ , err = models.CreateZone( store , user.ID , models.ZoneSettings{ Name: "Road" , Shape: models.ShapeCircle , Center: home , RadiusM: 1000 , Mode: models.ModeOverhead , Sensitivity: 3 , LeadMinutes: 3 , Enabled: true , Push: true , MapID: saved.ID , UseMapAlerts: true } , models.ZoneDevice{} ); err != nil { t.Fatal( err ) }

	now := time.Now()
	settings := config.NewStaticHolder( cfg )
	// alerts is how many a fresh engine sends, and how many areas it asks for
	// to alert about and only to learn from. It learns either way.
	alerts := func( store *db.Store ) ( sent int , asked int , learning int ) {
		engine := NewEngine( manager , settings , adsb.New( manager.Control() , settings ) , NewLive() , NewViews() , func( string , *models.Zone , *models.FlyoverAlert ) { sent++ } )
		engine.seeded[ instance.IID ] = true
		askers , look_err := engine.lookAt( instance.IID , store , func( adsb.Choice ) []adsb.Aircraft { return []adsb.Aircraft{ *flying( now , 270 , 5000 , 90 ) } } , now )
		if look_err != nil { t.Fatal( look_err ) }
		for _ , asker := range askers { asked , learning = asked + len( asker.Areas ) , learning + len( asker.Learning ) }
		if len( engine.traffic.passing ) != 1 { t.Fatalf( "%d visits are being learned from" , len( engine.traffic.passing ) ) }
		return
	}
	if sent , asked , learning := alerts( store ); sent != 0 || asked != 0 || learning != 1 { t.Fatalf( "not started: %d %d %d" , sent , asked , learning ) }
	for length , want := range map[ time.Duration ]int{ time.Hour: 1 , 20 * time.Second: 0 } {
		if _ , err = models.WatchMap( store , user.ID , saved.ID , length , now ); err != nil { t.Fatal( err ) }
		if sent , asked , learning := alerts( store ); sent != want || asked != 1 || learning != 0 { t.Fatalf( "%s: %d %d %d" , length , sent , asked , learning ) }
	}
	if _ , err = models.WatchMap( store , user.ID , saved.ID , time.Hour , now.Add( -2 * time.Hour ) ); err != nil { t.Fatal( err ) }
	if sent , asked , learning := alerts( store ); sent != 0 || asked != 0 || learning != 1 { t.Fatalf( "over: %d %d %d" , sent , asked , learning ) }

	// The same for a watch of the zone alone, whatever its map is doing.
	zones , err := models.ListZones( store , user.ID )
	if err != nil { t.Fatal( err ) }
	before := zones[ 0 ].ZoneSettings
	set := func( when string ) {
		changed := before
		changed.AlertWhen = when
		if _ , err = models.UpdateZone( store , user.ID , zones[ 0 ].ID , changed , nil , models.Keep{} ); err != nil { t.Fatal( err ) }
	}
	set( models.WhenAny )
	if sent , _ , _ := alerts( store ); sent != 1 { t.Fatalf( "any time, in a map that is off: %d" , sent ) }
	set( models.WhenStarted )
	if sent , asked , learning := alerts( store ); sent != 0 || asked != 0 || learning != 1 { t.Fatalf( "the zone is not started: %d %d %d" , sent , asked , learning ) }
	if _ , err = models.WatchZone( store , user.ID , zones[ 0 ].ID , time.Hour , now ); err != nil { t.Fatal( err ) }
	if sent , _ , _ := alerts( store ); sent != 1 { t.Fatalf( "the zone is started: %d" , sent ) }
	set( models.WhenMap )

	// Only a zone that is on and stays in one place learns.
	off , follows := zones[ 0 ].ZoneSettings , zones[ 0 ].ZoneSettings
	off.Enabled , follows.Shape = false , models.ShapeFollow
	for _ , settings_now := range []models.ZoneSettings{ off , follows } {
		if _ , err = models.UpdateZone( store , user.ID , zones[ 0 ].ID , settings_now , nil , models.Keep{} ); err != nil { t.Fatal( err ) }
		live := NewLive()
		engine := NewEngine( manager , settings , adsb.New( manager.Control() , settings ) , live , NewViews() , func( string , *models.Zone , *models.FlyoverAlert ) {} )
		askers , look_err := engine.lookAt( instance.IID , store , func( adsb.Choice ) []adsb.Aircraft { return []adsb.Aircraft{ *flying( now , 270 , 5000 , 90 ) } } , now )
		if look_err != nil || len( askers ) != 0 || len( engine.traffic.passing ) != 0 { t.Fatalf( "%s %v: %v %v" , settings_now.Shape , settings_now.Enabled , askers , look_err ) }
	}
}
