package flyover

import (
	http "net/http"
	httptest "net/http/httptest"
	filepath "path/filepath"
	slices "slices"
	strings "strings"
	testing "testing"
	time "time"

	adsb "flyovernotifier/server/adsb"
	config "flyovernotifier/server/config"
	flights "flyovernotifier/server/flights"
	geo "flyovernotifier/server/geo"
	instances "flyovernotifier/server/instances"
	models "flyovernotifier/server/models"
)

var dayton = &models.AlertAirport{ ID: "KDAY" , Code: "DAY" , ICAO: "KDAY" , Name: "Dayton International" , City: "Dayton" , Center: geo.Point{ Lat: 39.9024 , Lon: -84.2194 } , ElevationFt: 1009 }

// Someone with no zone at all is told about an airport, once for each thing.
func TestAnAirportAlert( t *testing.T ) {
	server := httptest.NewServer( http.HandlerFunc( func( reply http.ResponseWriter , request *http.Request ) {
		switch request.URL.Path {
		case "/list":
			reply.Write( []byte( "ident,type,name,latitude_deg,longitude_deg,elevation_ft,municipality,icao_code,iata_code\nKDAY,large_airport,Dayton International,39.9024,-84.2194,1009,Dayton,KDAY,DAY\nKFFO,large_airport,Wright-Patterson,39.8261,-84.0483,823,Dayton,KFFO,FFO\n" ) )
		case "/routes/schema-01/J/JIA-all.csv":
			reply.Write( []byte( "Callsign,Code,Number,AirlineCode,AirportCodes\nJIA1,JIA,1,JIA,KDEN-KDAY\nJIA2,JIA,2,JIA,KDEN-KDAY\n" ) )
		case "/airports/schema-01/K/KD.csv":
			reply.Write( []byte( "KDAY,Dayton,KDAY,DAY,Dayton,US,39.9024,-84.2194,1009\nKDEN,Denver,KDEN,DEN,Denver,US,39.8617,-104.673,5431\n" ) )
		default:
			reply.WriteHeader( http.StatusNotFound )
		}
	} ) )
	defer server.Close()
	folder := t.TempDir()
	cfg := &config.Config{ ProjectName: "Test" , AppDir: folder , DatabasePath: filepath.Join( folder , "test.db" ) , SecretKey: strings.Repeat( "ab" , 32 ) , Flyover: config.FlyoverSection{ Enabled: true , AirportsURL: server.URL + "/list" , RoutesURL: server.URL } }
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
	settings := models.PlaneAlertSettings{ Airport: dayton , Events: []string{ "inbound" , "landing" , "takeoff" } , DistanceM: 40000 , Enabled: true , Push: true }
	if err = settings.Check(); err != nil || settings.Name != "DAY" { t.Fatalf( "%v %s" , err , settings.Name ) }
	chosen , err := models.CreatePlaneAlert( store , user.ID , settings )
	if err != nil { t.Fatal( err ) }

	holder := config.NewStaticHolder( cfg )
	airports := flights.NewAirports()
	airports.Load( cfg.Flyover.AirportsURL )
	told := []*models.FlyoverAlert{}
	fresh := func() ( engine *Engine ) {
		engine = NewEngine( manager , holder , adsb.New( manager.Control() , holder ) , NewLive() , NewViews() , func( _ string , alert *models.FlyoverAlert , _ models.AlertWays ) { told = append( told , alert ) } )
		engine.Arrivals = flights.NewArrivals( flights.NewRoutes() , airports , holder )
		return
	}
	engine := fresh()
	look := func( after time.Duration , seen ...adsb.Aircraft ) ( events string , askers []adsb.Asker ) {
		t.Helper()
		told = nil
		now := chosen.ChangedAt.Add( after )
		for index := range seen { seen[ index ].SeenAt = now }
		var look_err error
		askers , look_err = engine.lookAt( instance.IID , store , func( adsb.Choice ) []adsb.Aircraft { return seen } , now )
		if look_err != nil { t.Fatal( look_err ) }
		names := []string{}
		for _ , alert := range told { names = append( names , alert.Hex + " " + alert.Event ) }
		events = strings.Join( names , ", " )
		return
	}
	final := func( hex string , center geo.Point , toward float64 , miles float64 ) ( aircraft adsb.Aircraft ) {
		point := geo.Move( center , toward , miles * geo.MetersPerNm )
		aircraft = adsb.Aircraft{ Hex: hex , Type: "CRJ9" , Lat: point.Lat , Lon: point.Lon , AltitudeFt: 1000 + 320 * miles , HasAltitude: true , HasVector: true , SpeedKt: 140 , TrackDeg: geo.Normalize( toward + 180 ) , RateFpm: -740 }
		return
	}
	airliner := func( flight string , miles float64 ) ( aircraft adsb.Aircraft ) {
		aircraft = final( flight , dayton.Center , 270 , miles )
		aircraft.Flight , aircraft.AltitudeFt , aircraft.SpeedKt , aircraft.RateFpm = flight , 34000 , 450 , 0
		return
	}

	_ , askers := look( time.Second , airliner( "JIA1" , 200 ) )
	if len( askers ) != 1 || len( askers[ 0 ].Areas ) != 1 || askers[ 0 ].Areas[ 0 ].RadiusNm > 20 { t.Fatalf( "landings are not looked for: %v" , askers ) }
	if slices.ContainsFunc( askers[ 0 ].Learning , func( area adsb.Area ) bool { return area.RadiusNm == adsb.MaxRadiusNm } ) == false { t.Fatalf( "what is on its way is not looked for: %v" , askers ) }

	// Three reports over 20 seconds say it is landing. The other airport's own
	// do not count.
	base := geo.Point{ Lat: 39.8261 , Lon: -84.0483 }
	for index , want := range []string{ "" , "" , "b1 landing" , "" } {
		step := float64( index ) * 0.4
		if events , _ := look( 2 * time.Minute + time.Duration( index ) * 10 * time.Second , final( "b1" , dayton.Center , 90 , 6 - step ) , final( "b2" , base , 119 , 5 - step ) ); events != want { t.Fatalf( "look %d: %q" , index , events ) }
	}
	alert := told
	if kept , _ := models.ListFlyoverAlerts( store , user.ID ); len( kept ) != 1 || kept[ 0 ].Event != "landing" || kept[ 0 ].ZoneName != "Dayton International (DAY)" || kept[ 0 ].ZoneID != "" || kept[ 0 ].LandsAt.IsZero() { t.Fatalf( "%v %v" , kept , alert ) }
	if len( engine.recordings ) != 1 || engine.recordings[ 0 ].replay.Zone == nil { t.Fatal( "its flight is not recorded" ) }
	// Once around the pattern and in again.
	around := final( "b1" , dayton.Center , 0 , 3 )
	around.TrackDeg , around.RateFpm = 90 , 0
	look( 5 * time.Minute , around )
	for index := range 3 {
		if events , _ := look( 8 * time.Minute + time.Duration( index ) * 10 * time.Second , final( "b1" , dayton.Center , 90 , 5 ) ); events != "" { t.Fatalf( "told again: %q" , events ) }
	}
	// Nor after a restart.
	engine = fresh()
	for index := range 6 {
		if events , _ := look( 9 * time.Minute + time.Duration( index ) * 20 * time.Second , final( "b1" , dayton.Center , 90 , 4 ) ); events != "" { t.Fatalf( "told again after a restart: %q" , events ) }
	}

	// An airline flight is told about once its route is known, however long it
	// goes unheard. The one that was there from the start is not.
	engine = fresh()
	look( 20 * time.Minute , airliner( "JIA1" , 200 ) )
	arrived := ""
	for try := 0; try < 200 && arrived == ""; try++ {
		arrived , _ = look( 22 * time.Minute , airliner( "JIA1" , 180 ) , airliner( "JIA2" , 200 ) )
		time.Sleep( 10 * time.Millisecond )
	}
	if arrived != "JIA2 inbound" || told[ 0 ].LandsAt.Before( chosen.ChangedAt.Add( 40 * time.Minute ) ) { t.Fatalf( "%q %v" , arrived , told ) }
	if events , _ := look( 100 * time.Minute , airliner( "JIA2" , 100 ) ); events != "" { t.Fatalf( "told again after a gap: %q" , events ) }
}

func TestAnAirportAlertNeedsSomethingToTell( t *testing.T ) {
	for name , each := range map[ string ]struct { settings models.PlaneAlertSettings; name string }{
		"no events":   { models.PlaneAlertSettings{ Airport: dayton } , "" },
		"unknown":     { models.PlaneAlertSettings{ Airport: dayton , Events: []string{ "landing" , "crash" } } , "" },
		"no airport":  { models.PlaneAlertSettings{ Events: []string{ "landing" } } , "" },
		"everything":  { models.PlaneAlertSettings{ Airport: dayton , Events: []string{ "near" , "landing" , "near" } } , "DAY" },
		"some":        { models.PlaneAlertSettings{ Airport: dayton , Events: []string{ "near" } , Types: []string{ "c17" } , ZoneID: "z" } , "DAY: C17" },
		"military":    { models.PlaneAlertSettings{ Airport: dayton , Events: []string{ "near" } , MilitaryOnly: true } , "DAY: military" },
	} {
		err := each.settings.Check()
		if ( err == nil ) != ( each.name != "" ) || ( err == nil && each.settings.Name != each.name ) { t.Errorf( "%s: %v %q" , name , err , each.settings.Name ) }
		if name == "everything" && slices.Equal( each.settings.Events , []string{ "landing" , "near" } ) == false { t.Errorf( "%v" , each.settings.Events ) }
		if name == "some" && each.settings.ZoneID != "" { t.Error( "it is about a zone too" ) }
	}
}
