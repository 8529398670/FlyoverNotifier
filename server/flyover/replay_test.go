package flyover

import (
	math "math"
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

// One aircraft flies over a circle and past a person, and is followed for
// as long as it is heard.
func TestAnAlertsFlightIsRecorded( t *testing.T ) {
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
	settings := models.ZoneSettings{ Name: "Home" , Shape: models.ShapeCircle , Center: home , RadiusM: 1000 , Mode: models.ModeOverhead , Sensitivity: 3 , LeadMinutes: 3 , Enabled: true }
	if _ , err = models.CreateZone( store , user.ID , settings , models.ZoneDevice{} ); err != nil { t.Fatal( err ) }
	settings.Name , settings.Shape , settings.Center = "Me" , models.ShapeFollow , geo.Point{}
	if _ , err = models.CreateZone( store , user.ID , settings , models.ZoneDevice{} ); err != nil { t.Fatal( err ) }
	live := NewLive()
	live.Set( instance.IID , user.ID , "" , Spot{ Point: home , At: time.Now() } )
	holder := config.NewStaticHolder( cfg )
	engine := NewEngine( manager , holder , adsb.New( manager.Control() , holder ) , live , NewViews() , func( string , *models.FlyoverAlert , models.AlertWays ) {} )

	// 12 km out at 100 m/s: over the middle after two minutes.
	start := time.Now()
	for seconds := 0; seconds <= 300; seconds += 5 {
		now := start.Add( time.Duration( seconds ) * time.Second )
		at := func( adsb.Choice ) []adsb.Aircraft { return []adsb.Aircraft{ *flying( now , 90 , -12000 + 100 * float64( seconds ) , 90 ) } }
		if _ , err = engine.lookAt( instance.IID , store , at , now ); err != nil { t.Fatal( err ) }
	}
	if len( engine.recordings ) != 2 { t.Fatalf( "%d recording" , len( engine.recordings ) ) }
	// It stays in the air for another ten minutes, and is kept less often.
	for seconds := 305; seconds <= 900; seconds += 5 {
		now := start.Add( time.Duration( seconds ) * time.Second )
		at := func( adsb.Choice ) []adsb.Aircraft { return []adsb.Aircraft{ *flying( now , 90 , -12000 + 100 * float64( seconds ) , 90 ) } }
		engine.follow( instance.IID , store , at , now )
	}
	engine.follow( instance.IID , store , func( adsb.Choice ) []adsb.Aircraft { return nil } , start.Add( 900 * time.Second + replayLost + time.Second ) )
	if len( engine.recordings ) != 0 { t.Fatalf( "%d still recording" , len( engine.recordings ) ) }
	alerts , err := models.ListFlyoverAlerts( store , user.ID )
	if err != nil || len( alerts ) != 2 { t.Fatalf( "%v %v" , alerts , err ) }
	for _ , alert := range alerts {
		replay , replay_err := models.GetAlertReplay( store , alert.ID )
		if replay_err != nil || alert.Recorded == false || replay.Done == false { t.Fatalf( "%s: %+v %v" , alert.ZoneName , replay , replay_err ) }
		if len( replay.Flown ) < 40 || len( replay.Predicted ) < 10 { t.Fatalf( "%s: %d flown, %d predicted" , alert.ZoneName , len( replay.Flown ) , len( replay.Predicted ) ) }
		if alert.ZoneName == "Me" {
			if replay.Zone != nil { t.Fatal( "where a person was is written down" ) }
			continue
		}
		around := AroundPass( alert , replay.Flown )
		if later := len( replay.Flown ) - len( around ); later < 25 || later > 35 { t.Fatalf( "%d kept after the pass" , later ) }
		if last := replay.Flown[ len( replay.Flown ) - 1 ].At.Sub( start ); last < 14 * time.Minute { t.Fatalf( "it ends after %v" , last ) }
		nearest , distance_m , found := Closest( replay.Zone , replay.Flown )
		if found == false || distance_m != 0 || geo.Distance( nearest.Point , home ) > 100 || nearest.At.Sub( start.Add( 2 * time.Minute ) ).Abs() > 2 * time.Second { t.Fatalf( "%+v %.0f %v" , nearest , distance_m , found ) }
		for _ , fix := range replay.Predicted {
			want := geo.Move( home , 90 , -12000 + 100 * fix.At.Sub( start ).Seconds() )
			if away := geo.Distance( fix.Point , want ); away > 150 { t.Fatalf( "predicted %.0f m off at %v" , away , fix.At.Sub( start ) ) }
		}
		if _ , _ , found = Closest( replay.Zone , replay.Flown[ :10 ] ); found { t.Fatal( "it was still coming" ) }
	}

	// What there is of one is kept as the server stops.
	later := start.Add( time.Hour )
	coming := func( adsb.Choice ) []adsb.Aircraft { return []adsb.Aircraft{ *flying( later , 270 , 11000 - 100 * later.Sub( start.Add( time.Hour ) ).Seconds() , 90 ) } }
	live.Set( instance.IID , user.ID , "" , Spot{ Point: home , At: time.Now() } )
	for range 5 {
		if _ , err = engine.lookAt( instance.IID , store , coming , later ); err != nil { t.Fatal( err ) }
		later = later.Add( 5 * time.Second )
	}
	if len( engine.recordings ) == 0 { t.Fatal( "nothing is being recorded" ) }
	id := engine.recordings[ 0 ].replay.AlertID
	engine.keepReplays()
	if replay , kept_err := models.GetAlertReplay( store , id ); kept_err != nil || replay.Done == false { t.Fatalf( "%+v %v" , replay , kept_err ) }

	if _ , err = models.PurgeFlyover( store , -2 * time.Hour ); err != nil { t.Fatal( err ) }
	if _ , err = models.GetAlertReplay( store , id ); err == nil { t.Fatal( "a replay outlived its alert" ) }
}

func TestAnEstimateGoesThroughThePass( t *testing.T ) {
	plane := geo.Plane{ Origin: home }
	away := func( line []geo.Point ) ( spot geo.XY ) { spot = plane.Flatten( line[ 1 ] ); return }
	circle := &models.ZoneSettings{ Shape: models.ShapeCircle , Center: home , RadiusM: 1000 }
	over := &models.FlyoverAlert{ Hex: "a" , PassAt: time.Now() , FromDeg: 270 , Overhead: true }
	line := Estimate( over , circle , nil )
	if len( line ) != 3 || math.Hypot( away( line ).X , away( line ).Y ) > 1 || geo.Turn( geo.Bearing( line[ 0 ] , line[ 2 ] ) , 90 ) > 1 { t.Fatalf( "%v" , line ) }

	aside := &models.FlyoverAlert{ Hex: "a" , PassAt: time.Now() , FromDeg: 290 , DistanceM: 2000 }
	if line = Estimate( aside , circle , nil ); len( line ) != 0 { t.Fatalf( "which side is not known: %v" , line ) }
	// Flying east, seen to the west-northwest: it passes to the north.
	visit := &models.Visit{ Hex: "a" , At: aside.PassAt.Add( time.Minute ) , AwayM: 3000 , TrackDeg: 90 }
	if spot := away( Estimate( aside , circle , visit ) ); math.Abs( spot.Y - 3000 ) > 5 || math.Abs( spot.X ) > 5 { t.Fatalf( "%v" , spot ) }
	aside.FromDeg = 250
	if spot := away( Estimate( aside , circle , visit ) ); math.Abs( spot.Y + 3000 ) > 5 { t.Fatalf( "%v" , spot ) }
	square := &models.ZoneSettings{ Shape: models.ShapePolygon }
	for _ , corner := range []geo.XY{ { X: -500 , Y: -500 } , { X: 500 , Y: -500 } , { X: 500 , Y: 500 } , { X: -500 , Y: 500 } } { square.Points = append( square.Points , plane.Unflatten( corner ) ) }
	if spot := away( Estimate( aside , square , visit ) ); math.Abs( spot.Y + 3500 ) > 5 { t.Fatalf( "%v" , spot ) }
	if line = Estimate( over , &models.ZoneSettings{ Shape: models.ShapeFollow } , nil ); len( line ) != 0 { t.Fatalf( "%v" , line ) }

	hours := []*models.TrafficHour{ { Visits: []models.Visit{ { Hex: "b" , At: aside.PassAt } , *visit , { Hex: "a" , At: aside.PassAt.Add( -5 * time.Minute ) } , { Hex: "a" , At: aside.PassAt.Add( time.Hour ) } } } }
	if found := VisitOf( aside , hours ); found == nil || found.At != visit.At { t.Fatalf( "%+v" , found ) }
}

func TestAFlightIsTheSameWhileItsCallsignIs( t *testing.T ) {
	for _ , each := range []struct {
		name , registration , flight string
		same bool
	}{
		{ "JIA5420" , "N123" , "JIA5420" , true },
		{ "JIA5420" , "N123" , "JIA5421" , false },
		{ "JIA5420" , "N123" , "" , true },
		{ "N123" , "N123" , "JIA5420" , true },
		{ "ABC123" , "" , "JIA5420" , true },
	} {
		alert := &models.FlyoverAlert{ Hex: "abc123" , Name: each.name , Registration: each.registration }
		if SameFlight( alert , &adsb.Aircraft{ Hex: "abc123" , Flight: each.flight } ) != each.same { t.Fatalf( "%+v" , each ) }
		if SameFlight( alert , &adsb.Aircraft{ Hex: "def456" , Flight: each.flight } ) { t.Fatalf( "another aircraft: %+v" , each ) }
	}
}
