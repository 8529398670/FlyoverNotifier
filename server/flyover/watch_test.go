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
	// alerts is how many a fresh engine sends, and whether it asks for the area.
	alerts := func( store *db.Store ) ( sent int , asked int ) {
		engine := NewEngine( manager , settings , adsb.New( manager.Control() , settings ) , NewLive() , NewViews() , func( string , *models.Zone , *models.FlyoverAlert ) { sent++ } )
		engine.seeded[ instance.IID ] = true
		askers , look_err := engine.lookAt( instance.IID , store , func( adsb.Choice ) []adsb.Aircraft { return []adsb.Aircraft{ *flying( now , 270 , 5000 , 90 ) } } , now )
		if look_err != nil { t.Fatal( look_err ) }
		asked = len( askers )
		return
	}
	if sent , asked := alerts( store ); sent != 0 || asked != 0 { t.Fatalf( "not started: %d %d" , sent , asked ) }
	for length , want := range map[ time.Duration ]int{ time.Hour: 1 , 20 * time.Second: 0 } {
		if _ , err = models.WatchMap( store , user.ID , saved.ID , length , now ); err != nil { t.Fatal( err ) }
		if sent , asked := alerts( store ); sent != want || asked != 1 { t.Fatalf( "%s: %d %d" , length , sent , asked ) }
	}
	if _ , err = models.WatchMap( store , user.ID , saved.ID , time.Hour , now.Add( -2 * time.Hour ) ); err != nil { t.Fatal( err ) }
	if sent , asked := alerts( store ); sent != 0 || asked != 0 { t.Fatalf( "over: %d %d" , sent , asked ) }
}
