package flyover

import (
	testing "testing"
	time "time"

	adsb "flyovernotifier/server/adsb"
	geo "flyovernotifier/server/geo"
	models "flyovernotifier/server/models"
)

// alertedAt flies an aircraft reported every 10 seconds at a 1 km circle with
// a minute's warning, and answers when the alert went out, or -1.
func alertedAt( kind string , spot func( seconds int ) ( x float64 , y float64 , track float64 ) ) ( seconds int ) {
	engine := &Engine{ sightings: map[ sightingKey ]*sighting{} }
	zone := &models.Zone{ ID: "z" , ZoneSettings: models.ZoneSettings{ Shape: models.ShapeCircle , Center: home , RadiusM: 1000 , Mode: models.ModeOverhead , LeadMinutes: 1 } }
	wanted , _ := WantedFor( zone , Spot{} , false )
	early := wanted
	early.Lead += confirmEarly
	start := time.Now()
	for seconds = 0; seconds <= 300; seconds += 10 {
		now := start.Add( time.Duration( seconds ) * time.Second )
		x , y , track := spot( seconds )
		at := geo.Plane{ Origin: home }.Unflatten( geo.XY{ X: x , Y: y } )
		aircraft := flying( now , 0 , 0 , track )
		aircraft.Lat , aircraft.Lon , aircraft.Type = at.Lat , at.Lon , kind
		pass , found := Predict( aircraft , early , now )
		if found == false {
			engine.missed( zone , aircraft )
			continue
		}
		if engine.due( zone , aircraft , &pass , wanted.Lead , now ) { return }
	}
	seconds = -1
	return
}

func TestOnlyAConfirmedPassAlerts( t *testing.T ) {
	straight := func( seconds int ) ( x float64 , y float64 , track float64 ) { return -15950 + 100 * float64( seconds ) , 0 , 90 }
	// It reaches the edge after 150 seconds: confirmed by the time there is a
	// minute left, so an airliner's warning is whole.
	if at := alertedAt( "A320" , straight ); at != 90 { t.Fatalf( "an airliner: %d" , at ) }
	if at := alertedAt( "C172" , straight ); at != 120 { t.Fatalf( "a light aircraft: %d" , at ) }

	// It points at the zone for two reports, 4 km out, and turns away.
	turning := func( seconds int ) ( x float64 , y float64 , track float64 ) {
		x , y , track = -5000 , -1000 + 100 * float64( seconds ) , 0
		if seconds == 10 || seconds == 20 { x , y , track = -5000 + 100 * float64( seconds - 10 ) , 0 , 90 }
		return
	}
	for _ , kind := range []string{ "A320" , "C172" } {
		if at := alertedAt( kind , turning ); at != -1 { t.Fatalf( "%s turned away: %d" , kind , at ) }
	}

	// First heard 5 seconds from the edge.
	late := func( seconds int ) ( x float64 , y float64 , track float64 ) { return -1500 + 100 * float64( seconds ) , 0 , 90 }
	if at := alertedAt( "A320" , late ); at != 10 { t.Fatalf( "heard late: %d" , at ) }
}

// An aircraft nobody has new reports of is not confirmed by looking again.
func TestOneReportSeenTwiceIsOne( t *testing.T ) {
	engine := &Engine{ sightings: map[ sightingKey ]*sighting{} }
	zone := &models.Zone{ ID: "z" }
	now := time.Now()
	aircraft := &adsb.Aircraft{ Hex: "a" , Type: "A320" , SeenAt: now }
	for range 10 {
		if engine.due( zone , aircraft , &Pass{ StartsIn: 5 * time.Second } , time.Minute , now ) { t.Fatal( "one report was enough" ) }
		now = now.Add( 5 * time.Second )
	}
}

func TestAnAlertLinksToItsAircraft( t *testing.T ) {
	if link := Link( &models.FlyoverAlert{ ID: "x-1" , Hex: "~28f34f" } ); link != "/map?aircraft=~28f34f&alert=x-1" { t.Fatal( link ) }
}
