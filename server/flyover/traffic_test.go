package flyover

import (
	math "math"
	testing "testing"
	time "time"

	adsb "flyovernotifier/server/adsb"
	geo "flyovernotifier/server/geo"
	models "flyovernotifier/server/models"
)

// One aircraft flying past 2 km to the side, reported every 15 seconds.
func TestTrafficKeepsTheClosestPoint( t *testing.T ) {
	zone := &models.Zone{ ID: "z" , ZoneSettings: models.ZoneSettings{ Shape: models.ShapeCircle , Center: home , RadiusM: 500 } }
	learned := newTraffic()
	start := time.Date( 2026 , 6 , 1 , 10 , 0 , 0 , 0 , time.UTC )
	plane := geo.Plane{ Origin: home }
	for seconds := 0; seconds <= 600; seconds += 5 {
		// It is nearest at 273 seconds.
		passed := learned.passed( trafficZone{ "s" , "z" , zone.TrafficPlace() } )
		if ( seconds <= 270 && len( passed ) != 0 ) || ( seconds > 290 && len( passed ) != 1 ) { t.Fatalf( "%d seconds in, %d have passed" , seconds , len( passed ) ) }
		now := start.Add( time.Duration( seconds ) * time.Second )
		reported := seconds - seconds % 15
		at := plane.Unflatten( geo.XY{ X: -30000 + 110 * float64( reported ) , Y: 2000 } )
		seen := []adsb.Aircraft{
			{ Hex: "a" , Flight: "ONE" , Lat: at.Lat , Lon: at.Lon , AltitudeFt: 4000 , HasAltitude: true , TrackDeg: 90 , SeenAt: start.Add( time.Duration( reported ) * time.Second ) },
			{ Hex: "b" , Lat: home.Lat , Lon: home.Lon , OnGround: true , HasAltitude: true , SeenAt: now },
		}
		// No source answers for the first minute.
		learned.observe( "s" , zone , seen , seconds >= 60 , now )
	}
	over := start.Add( 10 * time.Minute )
	if ended := learned.end( "s" , false , over ); ended != 0 { t.Fatal( "ended while it was near" ) }
	if ended := learned.end( "s" , false , over.Add( leftAfter ) ); ended != 1 { t.Fatalf( "ended %d" , ended ) }
	hours := learned.taken( "s" , over )
	if len( hours ) != 1 || len( hours[ 0 ].Visits ) != 1 { t.Fatalf( "%+v" , hours ) }
	visit := hours[ 0 ].Visits[ 0 ]
	// 30 km at 110 m/s.
	if math.Abs( visit.AwayM - 2000 ) > 20 || visit.At.Sub( start.Add( 273 * time.Second ) ).Abs() > 3 * time.Second { t.Fatalf( "%+v" , visit ) }
	if hours[ 0 ].WatchedSeconds != 540 { t.Fatalf( "watched %v" , hours[ 0 ].WatchedSeconds ) }
	if learned.observe( "s" , &models.Zone{ ID: "f" , ZoneSettings: models.ZoneSettings{ Shape: models.ShapeFollow } } , nil , true , over ); len( learned.unsaved ) != 0 { t.Fatal( "a zone that follows was kept" ) }
}
