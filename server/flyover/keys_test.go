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
		if _ , err = models.CreateZone( store , user.ID , settings ); err != nil { t.Fatal( err ) }
		if name == "Alice" { err = models.SetSourceKey( store , user.ID , adsb.SourceADSBExchange , "alices" ) }
		if err != nil { t.Fatal( err ) }
	}
	if err = models.SetSourceKey( store , 0 , adsb.SourceADSBExchange , "instances" ); err != nil { t.Fatal( err ) }

	settings := config.NewStaticHolder( cfg )
	engine := NewEngine( manager , settings , adsb.New( manager.Control() , settings ) , NewLive() , nil )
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
