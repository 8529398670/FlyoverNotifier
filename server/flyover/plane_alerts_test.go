package flyover

import (
	filepath "path/filepath"
	slices "slices"
	strings "strings"
	testing "testing"
	time "time"

	adsb "flyovernotifier/server/adsb"
	config "flyovernotifier/server/config"
	geo "flyovernotifier/server/geo"
	instances "flyovernotifier/server/instances"
	models "flyovernotifier/server/models"
)

func TestPatterns( t *testing.T ) {
	for _ , each := range []struct { text string; pattern string; want bool }{
		{ "JIA5420" , "JIA5420" , true } , { "JIA5420" , "JIA542" , false } , { "JIA542" , "JIA5420" , false },
		{ "JIA5420" , "JIA*" , true } , { "JIA" , "JIA*" , true } , { "AJIA5" , "JIA*" , false },
		{ "N123PD" , "N*PD" , true } , { "N1PD2PD" , "N*PD" , true } , { "N123P" , "N*PD" , false } , { "NPD" , "N*PD" , true },
		{ "CRJ9" , "CRJ?" , true } , { "CRJ" , "CRJ?" , false } , { "CRJ97" , "CRJ?" , false },
		{ "ABCABD" , "*ABD" , true } , { "AXBYC" , "A*B*C" , true } , { "AXBY" , "A*B*C" , false } , { "A" , "A**" , true },
	} {
		if got := matchesPattern( each.text , each.pattern ); got != each.want { t.Errorf( "%s like %s: %v" , each.text , each.pattern , got ) }
	}
}

func TestChosenAircraft( t *testing.T ) {
	globemaster := &adsb.Aircraft{ Hex: "ae1234" , Flight: "RCH871" , Registration: "05-5140" , Type: "C17" , Military: true }
	for name , each := range map[ string ]struct { settings models.PlaneAlertSettings; want bool }{
		"callsign":          { models.PlaneAlertSettings{ Callsigns: []string{ "rch*" } } , true },
		"one of two":        { models.PlaneAlertSettings{ Callsigns: []string{ "JIA*" , "RCH*" } } , true },
		"both fields":       { models.PlaneAlertSettings{ Callsigns: []string{ "RCH*" } , Types: []string{ "C17" } } , true },
		"only one of both":  { models.PlaneAlertSettings{ Callsigns: []string{ "RCH*" } , Types: []string{ "C5*" } } , false },
		"class":             { models.PlaneAlertSettings{ Classes: []string{ IconMilitaryTransport } } , true },
		"another class":     { models.PlaneAlertSettings{ Classes: []string{ IconFighter } } , false },
		"registration":      { models.PlaneAlertSettings{ Registrations: []string{ "055140" } } , true },
		"address":           { models.PlaneAlertSettings{ Registrations: []string{ "AE1234" } } , true },
		"military":          { models.PlaneAlertSettings{ MilitaryOnly: true } , true },
	} {
		settings := each.settings
		if name != "both fields" && settings.Check() != nil { t.Fatalf( "%s: %v" , name , settings.Check() ) }
		if settings.Check(); Chosen( &settings , globemaster ) != each.want { t.Errorf( "%s: not %v" , name , each.want ) }
	}
	parked := *globemaster
	parked.OnGround = true
	if Chosen( &models.PlaneAlertSettings{ MilitaryOnly: true } , &parked ) { t.Error( "one on the ground counts" ) }
	if Chosen( &models.PlaneAlertSettings{ Callsigns: []string{ "RCH*" } , MilitaryOnly: true } , &adsb.Aircraft{ Flight: "RCH1" } ) { t.Error( "one that is not military counts" ) }
	if Chosen( &models.PlaneAlertSettings{ Callsigns: []string{ "A*" } } , &adsb.Aircraft{ Hex: "a1" } ) { t.Error( "an address counts as a callsign" ) }
}

func TestAPlaneAlertTellsOncePerVisit( t *testing.T ) {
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
	// The zone itself would tell about none of these: they are military only there.
	zone , err := models.CreateZone( store , user.ID , models.ZoneSettings{ Name: "Home" , Shape: models.ShapeCircle , Center: home , RadiusM: 1000 , Mode: models.ModeMilitary , Sensitivity: 3 , LeadMinutes: 3 , Enabled: true } , models.ZoneDevice{} )
	if err != nil { t.Fatal( err ) }
	settings := models.PlaneAlertSettings{ Callsigns: []string{ "JIA*" } , DistanceM: 40000 , Enabled: true , Pushover: true , Urgency: models.UrgencyEmergency , Sound: "siren" }
	if err = settings.Check(); err != nil || settings.Name != "JIA*" { t.Fatalf( "%v %s" , err , settings.Name ) }
	chosen , err := models.CreatePlaneAlert( store , user.ID , settings )
	if err != nil { t.Fatal( err ) }

	told := []*models.FlyoverAlert{}
	holder := config.NewStaticHolder( cfg )
	fresh := func() ( engine *Engine ) {
		engine = NewEngine( manager , holder , adsb.New( manager.Control() , holder ) , NewLive() , NewViews() , func( _ string , alert *models.FlyoverAlert , ways models.AlertWays ) {
			if ways.Pushover == false || ways.Push || ways.Urgency != models.UrgencyEmergency || ways.Sound != "siren" { t.Fatalf( "%v" , ways ) }
			told = append( told , alert )
		} )
		return
	}
	engine := fresh()
	// plane is one flying away, so it is not on its way to the zone.
	plane := func( hex string , flight string , meters float64 ) ( aircraft adsb.Aircraft ) {
		aircraft = *flying( chosen.ChangedAt , 270 , meters , 270 )
		aircraft.Hex , aircraft.Flight , aircraft.Type = hex , flight , "CRJ9"
		return
	}
	look := func( after time.Duration , seen ...adsb.Aircraft ) ( count int , askers []adsb.Asker ) {
		t.Helper()
		told = nil
		now := chosen.ChangedAt.Add( after )
		for index := range seen { seen[ index ].SeenAt = now }
		var look_err error
		askers , look_err = engine.lookAt( instance.IID , store , func( adsb.Choice ) []adsb.Aircraft { return seen } , now )
		if look_err != nil { t.Fatal( look_err ) }
		count = len( told )
		return
	}
	near , far , other := plane( "a1" , "JIA5420" , 30000 ) , plane( "a2" , "JIA1" , 45000 ) , plane( "a3" , "DAL1" , 5000 )
	count , askers := look( 10 * time.Second , near , far , other )
	if count != 0 { t.Fatal( "told about one that was there when it was made" ) }
	if wide := slices.ContainsFunc( askers[ 0 ].Learning , func( area adsb.Area ) bool { return area.RadiusNm >= 22 } ); wide == false { t.Fatalf( "its area is not looked at: %v" , askers ) }
	if count , _ = look( 2 * time.Minute , near , far , other ); count != 0 { t.Fatalf( "still the one that was there: %d" , count ) }
	far = plane( "a2" , "JIA1" , 39000 )
	if count , _ = look( 3 * time.Minute , near , far , other ); count != 1 || told[ 0 ].Hex != "a2" || told[ 0 ].PlaneAlertID != chosen.ID || told[ 0 ].ZoneID != zone.ID || told[ 0 ].DistanceM < 37900 || told[ 0 ].DistanceM > 38100 { t.Fatalf( "%d %v" , count , told ) }
	if len( engine.recordings ) != 1 || engine.recordings[ 0 ].replay.Rule != nil { t.Fatal( "its flight is not recorded" ) }
	if count , _ = look( 10 * time.Minute , near , far ); count != 0 { t.Fatal( "told twice" ) }
	// Out of reach for less than the pause, and then for longer.
	if count , _ = look( 20 * time.Minute , near , far ); count != 0 { t.Fatal( "told again after 10 minutes" ) }
	look( 40 * time.Minute , near )
	if count , _ = look( 41 * time.Minute , near , far ); count != 1 { t.Fatalf( "back after a long time: %d" , count ) }

	// A restart does not tell again about one that is still there.
	engine = fresh()
	if count , _ = look( 45 * time.Minute , far ); count != 0 { t.Fatal( "told again after a restart" ) }
	if count , _ = look( 47 * time.Minute , far ); count != 0 { t.Fatal( "told again a while after a restart" ) }
	// Nor about one that was there before and not told about.
	engine = fresh()
	if count , _ = look( 48 * time.Minute , near ); count != 0 { t.Fatal( "told about one that was only noted" ) }
	if count , _ = look( 50 * time.Minute , near , plane( "a6" , "JIA6" , 30000 ) ); count != 1 || told[ 0 ].Hex != "a6" { t.Fatalf( "one that came after the start: %d" , count ) }

	settings.QuietFrom , settings.QuietTo , settings.TimeZone = "00:00" , "23:59" , "UTC"
	settings.ZoneID = zone.ID
	if chosen , err = models.UpdatePlaneAlert( store , user.ID , chosen.ID , settings ); err != nil { t.Fatal( err ) }
	engine = fresh()
	look( 10 * time.Second )
	if count , _ = look( 2 * time.Minute , plane( "a4" , "JIA4" , 3000 ) ); chosen.Quiet( chosen.ChangedAt.Add( 2 * time.Minute ) ) && count != 0 { t.Fatal( "told in quiet hours" ) }
	kept , err := models.ListFlyoverAlerts( store , user.ID )
	if err != nil || slices.ContainsFunc( kept , func( alert *models.FlyoverAlert ) bool { return alert.Hex == "a4" } ) == false { t.Fatalf( "a quiet one is not kept: %v" , err ) }

	// Gone with its zone, and not for every other.
	if err = models.DeleteZone( store , user.ID , zone.ID ); err != nil { t.Fatal( err ) }
	if _ , err = models.CreateZone( store , user.ID , zone.ZoneSettings , models.ZoneDevice{} ); err != nil { t.Fatal( err ) }
	if count , _ = look( 4 * time.Minute , plane( "a5" , "JIA5" , 3000 ) ); count != 0 { t.Fatal( "measured from another zone" ) }
}

// Where the person is cannot be worked out from what is kept.
func TestAPlaneAlertNearAFollowZoneIsRounded( t *testing.T ) {
	zone := &models.Zone{ ID: "z" , ZoneSettings: models.ZoneSettings{ Name: "Me" , Shape: models.ShapeFollow , RadiusM: 500 } }
	wanted , _ := WantedFor( zone , Spot{ Point: home , At: time.Now() } , true )
	places := []PlanePlace{ { zone , wanted } }
	aircraft := flying( time.Now() , 100 , 12345 , 270 )
	place , away_m := NearestPlace( places , aircraft , 50000 )
	if place == nil { t.Fatal( "not found" ) }
	alert , _ := newPlaneAlert( &models.PlaneAlert{ ID: "p" } , place , aircraft , away_m , time.Now() )
	if alert.DistanceM != 12000 || alert.FromDeg != 90 { t.Fatalf( "%v %v" , alert.DistanceM , alert.FromDeg ) }
}

func TestFarApartIsMeasuredRoundTheWorld( t *testing.T ) {
	places := []PlanePlace{ { &models.Zone{} , Wanted{ Shape: NewCircle( home , 1000 ) } } }
	aircraft := flying( time.Now() , 45 , 300000 , 90 )
	if _ , away_m := NearestPlace( places , aircraft , 400000 ); away_m < 298000 || away_m > 300000 { t.Fatal( away_m ) }
	if place , _ := NearestPlace( places , aircraft , 250000 ); place != nil { t.Fatal( "too far, and found" ) }
	if area := places[ 0 ].Area( models.PlaneAlertFarM ); area.RadiusNm < 218 || area.RadiusNm > adsb.MaxRadiusNm || geo.Distance( geo.Point{ Lat: area.Lat , Lon: area.Lon } , home ) > 1 { t.Fatalf( "%v" , area ) }
}

func TestAPlaneAlertsWords( t *testing.T ) {
	words := func( key string ) ( text string ) {
		text = map[ string ]string{ "alerts.plane_title": "{aircraft} is {distance} from {zone}" , "alerts.plane_title_over": "{aircraft} is over {zone}" , "alerts.plane_body": "{direction} {altitude} {alert}" , "alerts.from_w": "west" }[ key ]
		return
	}
	now := time.Now()
	alert := &models.FlyoverAlert{ Hex: "a" , Name: "RCH871" , Type: "C17" , ZoneID: "z" , ZoneName: "Home" , DistanceM: 28968 , AltitudeFt: 9000 , FromDeg: 270 , PlaneAlertID: "p" , PlaneAlertName: "Big {zone}" , CreatedAt: now , PassAt: now }
	title , body := Text( words , alert , models.UnitsUS , now )
	if strings.Contains( title , "RCH871" ) == false || strings.HasSuffix( title , "is 18.0 mi from Home" ) == false || strings.Contains( body , "west" ) == false || strings.HasSuffix( body , "Big {zone}" ) == false { t.Fatalf( "%s / %s" , title , body ) }
	if MessageUntil( alert ) != now.Add( 10 * time.Minute ) || Tag( alert ) != "p-a" { t.Fatal( "it ends with the pass, or replaces the zone's" ) }
	alert.PlaneAlertID = ""
	if MessageUntil( alert ) != now || Tag( alert ) != "z-a" { t.Fatal( "a zone's alert changed" ) }
}

