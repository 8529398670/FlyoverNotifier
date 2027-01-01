package flyover

import (
	testing "testing"
	time "time"

	geo "flyovernotifier/server/geo"
	models "flyovernotifier/server/models"
)

// walk is someone with zones that wait for them, and what they are at.
type walk struct {
	t        *testing.T
	arrivals *Arrivals
	zones    []*models.Zone
	now      time.Time
}

func newWalk( t *testing.T , zones ...*models.Zone ) ( walker *walk ) {
	walker = &walk{ t: t , arrivals: NewArrivals() , zones: zones , now: time.Date( 2026 , 3 , 2 , 15 , 0 , 0 , 0 , time.UTC ) }
	return
}

func there( id string , center geo.Point , radius_m float64 , on string ) ( zone *models.Zone ) {
	zone = &models.Zone{ ID: id , UserID: 1 , ZoneSettings: models.ZoneSettings{ Shape: models.ShapeCircle , Center: center , RadiusM: radius_m , Enabled: true , AlertWhen: models.WhenThere , ThereOn: on , ThereDistanceM: 61 , ThereSeconds: 10 } }
	return
}

// says sends a position that many meters east of home, and does what
// models.MoveArrivals does.
func ( walker *walk ) says( device string , east_m float64 , accuracy_m float64 , after time.Duration ) ( move Move ) {
	walker.now = walker.now.Add( after )
	move = walker.arrivals.Look( "s" , 1 , device , geo.Move( home , 90 , east_m ) , accuracy_m , walker.zones , walker.now )
	if move.Changed == false { return }
	for _ , zone := range walker.zones {
		kept := []models.Arrival{}
		here := move.At == zone
		for _ , each := range zone.Arrivals {
			if each.DeviceID == device && here || each.DeviceID != device && move.Silent( each.DeviceID ) == false { kept = append( kept , each ) }
		}
		zone.Arrivals = kept
		if here && zone.HasArrived( device ) == false { zone.Arrivals = append( zone.Arrivals , models.Arrival{ UserID: 1 , DeviceID: device , At: walker.now } ) }
	}
	return
}

func ( walker *walk ) at( step string , want string ) {
	walker.t.Helper()
	found := ""
	for _ , zone := range walker.zones {
		if len( zone.Arrivals ) > 0 { found += zone.ID }
	}
	if found != want { walker.t.Fatalf( "%s: at %q, not %q" , step , found , want ) }
}

func TestCrossingIntoAZoneIsArriving( t *testing.T ) {
	walker := newWalk( t , there( "h" , home , 1000 , models.ThereEnter ) )
	walker.says( "phone" , 1200 , 10 , 0 )
	walker.at( "outside" , "" )
	if move := walker.says( "phone" , 990 , 10 , 10 * time.Second ); move.Arrived == false || move.At.ID != "h" { t.Fatalf( "%+v" , move ) }
	walker.at( "inside" , "h" )
	if move := walker.says( "phone" , 500 , 10 , 10 * time.Second ); move.Arrived || move.Changed || move.At == nil { t.Fatalf( "%+v" , move ) }
	walker.says( "phone" , 1040 , 10 , 10 * time.Second )
	walker.at( "just over the border" , "h" )
	walker.says( "phone" , 1100 , 150 , 10 * time.Second )
	walker.at( "maybe outside" , "h" )
	if move := walker.says( "phone" , 5000 , 900 , 10 * time.Second ); move.At == nil { t.Fatal( "it is still there" ) }
	walker.at( "a position worth nothing" , "h" )
	walker.says( "phone" , 1100 , 10 , 10 * time.Second )
	walker.at( "gone" , "" )
	walker.says( "phone" , 900 , 10 , 10 * time.Second )
	walker.at( "back" , "h" )
}

func TestArrivingTakesAWhileNearTheMiddle( t *testing.T ) {
	zone := there( "h" , home , 1000 , models.ThereArrive )
	walker := newWalk( t , zone )
	walker.says( "phone" , 100 , 10 , 0 )
	walker.says( "phone" , 100 , 10 , time.Minute )
	walker.at( "not near enough" , "" )
	walker.says( "phone" , 50 , 10 , 5 * time.Second )
	walker.says( "phone" , 0 , 10 , 5 * time.Second )
	walker.at( "too short" , "" )
	walker.says( "phone" , -100 , 10 , 5 * time.Second )
	walker.at( "drove through" , "" )
	walker.says( "phone" , -20 , 10 , 5 * time.Second )
	walker.at( "starts again" , "" )
	walker.says( "phone" , -20 , 10 , 10 * time.Second )
	walker.at( "stayed" , "h" )
	walker.says( "phone" , 800 , 10 , time.Minute )
	walker.at( "elsewhere in the zone" , "h" )

	// A zone smaller than that distance is not left while near its middle.
	small := there( "s" , home , 50 , models.ThereArrive )
	small.ThereDistanceM , small.ThereSeconds = 200 , 0
	walker = newWalk( t , small )
	walker.says( "phone" , 190 , 10 , 0 )
	walker.at( "no wait" , "s" )
	walker.says( "phone" , 240 , 10 , 5 * time.Second )
	walker.at( "still near" , "s" )
	walker.says( "phone" , 260 , 10 , 5 * time.Second )
	walker.at( "gone" , "" )
}

func TestOneZoneFollowsAnother( t *testing.T ) {
	work := there( "w" , geo.Move( home , 90 , 5000 ) , 1000 , models.ThereEnter )
	walker := newWalk( t , there( "h" , home , 1000 , models.ThereEnter ) , work )
	walker.says( "phone" , 0 , 10 , 0 )
	walker.at( "opened at home" , "h" )
	// The page was closed on the way.
	walker.says( "phone" , 5000 , 10 , time.Hour )
	walker.at( "opened at work" , "w" )
	walker.says( "phone" , 2500 , 10 , time.Hour )
	walker.at( "opened on the way" , "" )
}

func TestTheZoneReachedLastWins( t *testing.T ) {
	walker := newWalk( t , there( "a" , home , 1000 , models.ThereEnter ) , there( "b" , geo.Move( home , 90 , 900 ) , 500 , models.ThereEnter ) )
	walker.says( "phone" , 0 , 10 , 0 )
	walker.at( "first" , "a" )
	walker.says( "phone" , 500 , 10 , 10 * time.Second )
	walker.at( "into the second" , "b" )
	walker.says( "phone" , 510 , 10 , 10 * time.Second )
	walker.at( "still in both" , "b" )
	walker.says( "phone" , 500 , 10 , time.Hour )
	walker.at( "opened again in both" , "b" )
	walker.says( "phone" , 500 , 10 , time.Minute )
	walker.at( "and stays" , "b" )
	// Both at once: the nearer middle.
	both := newWalk( t , there( "a" , home , 1000 , models.ThereEnter ) , there( "b" , geo.Move( home , 90 , 900 ) , 500 , models.ThereEnter ) )
	both.says( "phone" , 800 , 10 , 0 )
	both.at( "both at once" , "b" )
}

func TestLeavingByHandLasts( t *testing.T ) {
	zone := there( "h" , home , 1000 , models.ThereEnter )
	walker := newWalk( t , zone )
	walker.says( "phone" , 0 , 10 , 0 )
	zone.Arrivals = nil
	walker.says( "phone" , 0 , 10 , time.Minute )
	walker.at( "said to have left" , "" )
	// What counts was changed, so it is judged again.
	zone.ThereSetAt = walker.now
	walker.says( "phone" , 0 , 10 , time.Minute )
	walker.at( "changed" , "h" )
	zone.Arrivals = nil
	walker.says( "phone" , 3000 , 10 , time.Minute )
	walker.says( "phone" , 0 , 10 , time.Minute )
	walker.at( "left and came back" , "h" )
	zone.Enabled , zone.Arrivals = false , nil
	walker.says( "phone" , 3000 , 10 , time.Minute )
	walker.says( "phone" , 0 , 10 , time.Minute )
	walker.at( "switched off" , "" )
}

func TestTwoDevicesAreInTwoPlaces( t *testing.T ) {
	walker := newWalk( t , there( "h" , home , 1000 , models.ThereEnter ) )
	walker.says( "phone" , 0 , 10 , 0 )
	walker.says( "laptop" , 0 , 10 , time.Second )
	walker.says( "phone" , 3000 , 10 , time.Minute )
	walker.at( "the laptop is still there" , "h" )
	// Closed at home, it does not hold the zone.
	walker.says( "phone" , 3000 , 10 , LiveFor + time.Minute )
	walker.at( "the laptop is silent" , "" )
}

func TestADrawnZoneIsArrivedAt( t *testing.T ) {
	corners := []geo.Point{}
	for _ , heading := range []float64{ 45 , 135 , 225 , 315 } { corners = append( corners , geo.Move( home , heading , 1000 ) ) }
	drawn := there( "d" , geo.Point{} , 0 , models.ThereEnter )
	drawn.Shape , drawn.Points = models.ShapePolygon , corners
	walker := newWalk( t , drawn )
	walker.says( "phone" , 800 , 10 , 0 )
	walker.at( "outside" , "" )
	walker.says( "phone" , 600 , 10 , time.Second )
	walker.at( "inside" , "d" )
	walker.says( "phone" , 800 , 10 , time.Second )
	walker.at( "gone" , "" )
}
