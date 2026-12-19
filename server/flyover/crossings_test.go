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

var home = geo.Point{ Lat: 42.36 , Lon: -71.06 }

// flying is an aircraft that many meters from home, at 100 m/s.
func flying( now time.Time , bearing float64 , meters float64 , track float64 ) ( aircraft *adsb.Aircraft ) {
	at := geo.Move( home , bearing , meters )
	aircraft = &adsb.Aircraft{ Hex: "a" , Lat: at.Lat , Lon: at.Lon , AltitudeFt: 5000 , HasAltitude: true , SpeedKt: 100 / metersPerSecondPerKt , TrackDeg: track , HasVector: true , SeenAt: now }
	return
}

// sides is the crossings as a word, i for in and o for out.
func sides( moments []Moment ) ( word string ) {
	for _ , each := range moments {
		if each.Entering { word += "i" } else { word += "o" }
	}
	return
}

func TestAPathCrossesACircleInAndOut( t *testing.T ) {
	now := time.Now()
	circle := NewCircle( home , 1000 )
	found := Crossings( flying( now , 270 , 5000 , 90 ) , circle , 4 * time.Minute , now )
	if sides( found ) != "io" { t.Fatalf( "%v" , found ) }
	if math.Abs( found[ 0 ].In.Seconds() - 40 ) > 1 || math.Abs( found[ 1 ].In.Seconds() - 60 ) > 1 { t.Fatalf( "%v" , found ) }
	for _ , each := range found {
		if away := geo.Distance( home , each.Point ); math.Abs( away - 1000 ) > 5 { t.Fatalf( "%.0f m from the middle" , away ) }
	}
	if found = Crossings( flying( now , 0 , 100 , 90 ) , circle , 4 * time.Minute , now ); sides( found ) != "o" { t.Fatalf( "from inside: %v" , found ) }
	if found = Crossings( flying( now , 270 , 5000 , 270 ) , circle , 4 * time.Minute , now ); len( found ) != 0 { t.Fatalf( "flying away: %v" , found ) }
	if found = Crossings( flying( now , 270 , 5000 , 90 ) , circle , 30 * time.Second , now ); len( found ) != 0 { t.Fatalf( "not that soon: %v" , found ) }
}

func TestAPathCrossesEveryArmOfAShape( t *testing.T ) {
	now := time.Now()
	// A U, open to the north, crossed through both arms.
	plane := geo.Plane{ Origin: home }
	points := []geo.Point{}
	for _ , spot := range []geo.XY{ { X: -1500 , Y: 1000 } , { X: -1500 , Y: -1000 } , { X: 1500 , Y: -1000 } , { X: 1500 , Y: 1000 } , { X: 500 , Y: 1000 } , { X: 500 , Y: -500 } , { X: -500 , Y: -500 } , { X: -500 , Y: 1000 } } {
		points = append( points , plane.Unflatten( spot ) )
	}
	shape := NewPolygon( points )
	if found := Crossings( flying( now , 270 , 5000 , 90 ) , shape , 4 * time.Minute , now ); sides( found ) != "ioio" { t.Fatalf( "%v" , found ) }
}

// Between two looks at 2 seconds apart a jet goes further than the smallest
// zone is wide.
func TestATinyZoneIsNotSteppedOver( t *testing.T ) {
	now := time.Now()
	shape := NewCircle( home , 50 )
	for offset := 0.0; offset < 500; offset += 25 {
		jet := flying( now , 270 , 10000 + offset , 90 )
		jet.SpeedKt = 480
		if found := Crossings( jet , shape , 4 * time.Minute , now ); sides( found ) != "io" { t.Fatalf( "%.0f: %v" , offset , found ) }
		pass , found := Predict( jet , Wanted{ Shape: shape , Overhead: true , Lead: 3 * time.Minute } , now )
		if found == false || pass.Overhead() == false { t.Fatalf( "%.0f: no alert for a path over the zone" , offset ) }
	}
}

func TestMarksAreOnThePathInATurn( t *testing.T ) {
	now := time.Now()
	turning := flying( now , 270 , 4000 , 45 )
	turning.TurnDps = 1.5
	path := Path( turning , 4 * time.Minute , now )
	found := Crossings( turning , NewCircle( home , 2500 ) , 4 * time.Minute , now )
	if len( found ) == 0 { t.Fatal( "the turn should go through the zone" ) }
	for _ , each := range found {
		plane , least := geo.Plane{ Origin: each.Point } , math.Inf( 1 )
		for index := 1; index < len( path ); index++ {
			least = math.Min( least , toSegment( geo.XY{} , plane.Flatten( path[ index - 1 ] ) , plane.Flatten( path[ index ] ) ) )
		}
		if least > 20 { t.Fatalf( "a mark %.0f m off the line" , least ) }
	}
	if straight := Path( flying( now , 0 , 0 , 90 ) , 4 * time.Minute , now ); len( straight ) != 5 { t.Fatalf( "%d points in a straight path" , len( straight ) ) }
}

func TestAPathEndsWhereTheAircraftLands( t *testing.T ) {
	now := time.Now()
	landing := flying( now , 270 , 5000 , 90 )
	landing.AltitudeFt , landing.RateFpm = 800 , -960
	// Down after 50 seconds, 5 km on: in the middle of the zone.
	if found := Crossings( landing , NewCircle( home , 1000 ) , 4 * time.Minute , now ); sides( found ) != "i" { t.Fatalf( "%v" , found ) }
	path := Path( landing , 4 * time.Minute , now )
	if away := geo.Distance( home , path[ len( path ) - 1 ] ); away > 250 { t.Fatalf( "the line ends %.0f m away" , away ) }
}

func TestNearestIsOnlyAheadAndClose( t *testing.T ) {
	now := time.Now()
	start := geo.Move( geo.Move( home , 0 , 2000 ) , 270 , 5000 )
	passing := flying( now , 0 , 0 , 90 )
	passing.Lat , passing.Lon = start.Lat , start.Lon
	moment , found := Nearest( passing , home , 4 * time.Minute , now )
	if found == false || math.Abs( moment.DistanceM - 2000 ) > 20 || math.Abs( moment.In.Seconds() - 50 ) > 1 { t.Fatalf( "%v %v" , moment , found ) }
	if _ , found = Nearest( flying( now , 270 , 2000 , 270 ) , home , 4 * time.Minute , now ); found { t.Fatal( "it is already past" ) }
	if _ , found = Nearest( passing , home , 20 * time.Second , now ); found { t.Fatal( "it is still coming closer at the end" ) }
	if _ , found = Nearest( passing , geo.Move( home , 180 , 8000 ) , 4 * time.Minute , now ); found { t.Fatal( "too far to mark" ) }
}

func TestSomeoneWithNoZonesIsAskedForWhereTheyAre( t *testing.T ) {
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
	if err = models.SetSourceChoice( store , user.ID , []string{ adsb.SourceOpenSky } , true ); err != nil { t.Fatal( err ) }

	settings , live := config.NewStaticHolder( cfg ) , NewLive()
	engine := NewEngine( manager , settings , adsb.New( manager.Control() , settings ) , live , NewViews() , nil )
	nobody := func( adsb.Choice ) []adsb.Aircraft { return nil }
	if askers , _ := engine.lookAt( instance.IID , store , nobody , time.Now() ); len( askers ) != 0 { t.Fatalf( "%v" , askers ) }
	live.Set( instance.IID , user.ID , "" , Spot{ Point: home , At: time.Now() } )
	askers , err := engine.lookAt( instance.IID , store , nobody , time.Now() )
	if err != nil || len( askers ) != 1 || len( askers[ 0 ].Areas ) != 1 { t.Fatalf( "%v %v" , askers , err ) }
	if askers[ 0 ].Choice != adsb.NewChoice( []string{ adsb.SourceOpenSky } , true ) { t.Fatalf( "%v" , askers[ 0 ].Choice ) }
	live.Set( instance.IID , user.ID , "" , Spot{ Point: home , At: time.Now().Add( -LiveFor - time.Second ) } )
	if askers , _ = engine.lookAt( instance.IID , store , nobody , time.Now() ); len( askers ) != 0 { t.Fatal( "an old position was asked about" ) }
}
