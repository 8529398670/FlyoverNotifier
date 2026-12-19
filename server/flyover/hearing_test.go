package flyover

import (
	math "math"
	testing "testing"
	time "time"

	geo "flyovernotifier/server/geo"
	models "flyovernotifier/server/models"
)

func TestReachIsWhereItIsJustHeard( t *testing.T ) {
	if len( Kinds ) != len( levels ) { t.Fatalf( "%d kinds, %d levels" , len( Kinds ) , len( levels ) ) }
	for kind := range levels {
		for sensitivity := SensitivityMin; sensitivity <= SensitivityMax; sensitivity++ {
			least := HeardAbove( sensitivity )
			for _ , above := range []float64{ 0 , 300 , 1000 , 3000 , 12000 } {
				aside , ok := Reach( kind , above , least )
				if ok == false {
					if Loudness( kind , above ) > least + 0.01 { t.Fatalf( "%s at %.0f m is heard below it" , kind , above ) }
					continue
				}
				if level := Loudness( kind , math.Hypot( aside , above ) ); math.Abs( level - least ) > 0.2 { t.Fatalf( "%s at %.0f m: %.2f dB at its reach, not %.0f" , kind , above , level , least ) }
			}
		}
	}
	for kind := range levels {
		if reach , _ := Reach( kind , 0 , HeardAbove( SensitivityMax ) ); reach > audibleMostM { t.Fatalf( "%s is heard from %.0f m, further than anything is looked for" , kind , reach ) }
	}
}

// A regional jet 2.35 miles from the edge at 3,976 feet, which was alerted
// about and looked as if it should not have been.
func TestJudgeAgreesWithTheAlert( t *testing.T ) {
	zone := &models.ReplayZone{ Shape: models.ShapeCircle , Center: home , RadiusM: 805 }
	alert := &models.FlyoverAlert{ Type: "CRJ9" }
	rule := RuleOf( alert , &models.ZoneSettings{ Shape: models.ShapeCircle , Mode: models.ModeHearing , Sensitivity: 3 , ElevationFt: 984 } )
	judge := func( aside float64 , feet float64 ) ( heard Hearing ) {
		heard , known := Judge( zone , rule , models.ReplayFix{ Point: geo.Move( home , 90 , 805 + aside ) , AltitudeFt: &feet } )
		if known == false { t.Fatal( "not judged" ) }
		return
	}
	heard := judge( 3788 , 3976 )
	if math.Round( heard.Db ) != 49 || heard.Counts == false || heard.ReachM < 3788 || heard.ReachM > 4200 { t.Fatalf( "%+v" , heard ) }
	if further := judge( heard.ReachM + 100 , 3976 ); further.Counts { t.Fatalf( "%+v" , further ) }
	if high := judge( 0 , 30000 ); high.Audible || high.Counts { t.Fatalf( "%+v" , high ) }
	if higher := judge( 3788 , 8000 ); higher.ReachM >= heard.ReachM || higher.Counts { t.Fatalf( "%+v" , higher ) }
	rule.Mode = models.ModeOverhead
	if judge( 10 , 3976 ).Counts || judge( -10 , 3976 ).Counts == false { t.Fatal( "overhead is over the zone" ) }

	// Where the person was is not given away by the ground's height there.
	if following := RuleOf( alert , &models.ZoneSettings{ Shape: models.ShapeFollow , ElevationFt: 984 } ); following.ElevationFt != 0 { t.Fatalf( "%+v" , following ) }
}

// What is drawn as hearable is what Predict alerts about.
func TestTheAreaIsWhereAlertsComeFrom( t *testing.T ) {
	now := time.Now()
	wanted := Wanted{ Shape: NewCircle( home , 800 ) , HeardAboveDb: 48 , Lead: 3 * time.Minute }
	for _ , test := range []struct {
		beyond float64
		want   bool
	}{ { -150 , true } , { 150 , false } } {
		aircraft := flying( now , 90 , -12000 , 90 )
		aircraft.Type = "CRJ9"
		reach , _ := Reach( KindOf( aircraft ) , aircraft.AltitudeFt * geo.MetersPerFt , wanted.HeardAboveDb )
		start := geo.Move( geo.Point{ Lat: aircraft.Lat , Lon: aircraft.Lon } , 0 , 800 + reach + test.beyond )
		aircraft.Lat , aircraft.Lon = start.Lat , start.Lon
		if _ , found := Predict( aircraft , wanted , now ); found != test.want { t.Fatalf( "%.0f m past the area: %v" , test.beyond , found ) }
	}
}

func TestGrownKeepsItsDistance( t *testing.T ) {
	corner := func( degrees float64 , meters float64 ) geo.Point { return geo.Move( home , degrees , meters ) }
	for name , shape := range map[ string ]*Shape{
		"circle":  NewCircle( home , 800 ),
		"square":  NewPolygon( []geo.Point{ corner( 45 , 2000 ) , corner( 135 , 2000 ) , corner( 225 , 2000 ) , corner( 315 , 2000 ) } ),
		"sliver":  NewPolygon( []geo.Point{ corner( 90 , 30000 ) , corner( 180 , 300 ) , corner( 270 , 30000 ) , corner( 0 , 300 ) } ),
	} {
		for _ , meters := range []float64{ 0 , 4000 } {
			outline := shape.Grown( meters )
			if len( outline ) != outlineCorners { t.Fatalf( "%s: %d corners" , name , len( outline ) ) }
			for _ , point := range outline {
				if away := shape.Distance( shape.Plane.Flatten( point ) ); math.Abs( away - meters ) > 2 { t.Fatalf( "%s: %.1f m away, not %.0f" , name , away , meters ) }
			}
		}
	}
}
