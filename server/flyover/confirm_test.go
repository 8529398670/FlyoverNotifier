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

// An aircraft in a turn points at places it never goes to.
func TestATurnHasToEndTowardTheZone( t *testing.T ) {
	now := time.Now()
	loose := Wanted{ Shape: NewCircle( home , 1000 ) , Overhead: true , Lead: 3 * time.Minute }
	steady := loose
	steady.Steady , steady.TurnsFor = true , 90 * time.Second
	for _ , each := range []struct {
		name       string
		bearing    float64
		meters     float64
		track      float64
		turn       float64
		old , want bool
	}{
		{ "straight at it" , 270 , 12000 , 90 , 0 , true , true },
		{ "noise in a straight line" , 270 , 12000 , 90 , 0.1 , true , true },
		// The minute's turn assumed ends at the zone.
		{ "far out, turning toward it" , 252.3 , 12593 , 0 , 1.5 , true , false },
		{ "far out, turning through it" , 270 , 12000 , 90 , 1.5 , false , false },
		{ "close, whichever way it goes" , 270 , 1500 , 90 , 1.5 , true , true },
		{ "over it already" , 270 , 0 , 90 , 1.5 , true , true },
	} {
		aircraft := flying( now , each.bearing , each.meters , each.track )
		aircraft.TurnDps = each.turn
		if _ , found := Predict( aircraft , loose , now ); found != each.old { t.Errorf( "%s, any turn: %v" , each.name , found ) }
		if _ , found := Predict( aircraft , steady , now ); found != each.want { t.Errorf( "%s: %v" , each.name , found ) }
	}
}

// The two numbers that go with waiting for a turn to end.
func TestHowLongATurnIsWaitedOut( t *testing.T ) {
	now := time.Now()
	// Pointing at the zone from 5 km: it passes if the turn ends within a few
	// seconds, and not if it goes on.
	aircraft := flying( now , 270 , 5000 , 90 )
	aircraft.TurnDps = 0.4
	wanted := Wanted{ Shape: NewCircle( home , 1000 ) , Overhead: true , Lead: 3 * time.Minute , Steady: true }
	loose := wanted
	loose.Steady = false
	pass , found := Predict( aircraft , loose , now )
	if found == false { t.Fatal( "not coming at all" ) }
	wanted.TurnsFor = 5 * time.Second
	if _ , found = Predict( aircraft , wanted , now ); found == false { t.Fatal( "a short turn still passes" ) }

	// Turning toward it from far out: only the turn going on leads there.
	aircraft = flying( now , 252.3 , 12593 , 0 )
	aircraft.TurnDps = 1.5
	if pass , found = Predict( aircraft , loose , now ); found == false { t.Fatal( "not coming at all" ) }
	wanted.TurnsFor = 90 * time.Second
	wanted.AnywayWithin = pass.StartsIn - step
	if _ , found = Predict( aircraft , wanted , now ); found { t.Fatal( "too far off to count anyway" ) }
	wanted.AnywayWithin = pass.StartsIn
	if _ , found = Predict( aircraft , wanted , now ); found == false { t.Fatal( "close enough to count anyway" ) }
}

// A zone from before there was a choice waits for turns to end.
func TestZonesWaitForTurnsUnlessToldNotTo( t *testing.T ) {
	zone := &models.Zone{ ZoneSettings: models.ZoneSettings{ Shape: models.ShapeCircle , Center: home , RadiusM: 1000 } }
	if wanted , _ := WantedFor( zone , Spot{} , false ); wanted.Steady == false || wanted.TurnsFor != 90 * time.Second || wanted.AnywayWithin != 0 { t.Fatal( "not by default" ) }
	zone.Turning = true
	if wanted , _ := WantedFor( zone , Spot{} , false ); wanted.Steady { t.Fatal( "switched off" ) }
}
