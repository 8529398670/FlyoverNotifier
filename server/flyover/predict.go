package flyover

import (
	math "math"
	time "time"

	adsb "flyovernotifier/server/adsb"
	geo "flyovernotifier/server/geo"
)

// turnEnds are the other ways a turn might go: it straightens now, or goes on
// for this long. Those up to Wanted.TurnsFor are tried, and that itself.
var turnEnds = []time.Duration{ 0 , 10 * time.Second , 20 * time.Second , 40 * time.Second , 90 * time.Second , 130 * time.Second }

const (
	step = 2 * time.Second
	// beyond is how far past the warning time the flight is followed, so the
	// closest point of a pass that starts in time is still found.
	beyond = 3 * time.Minute
	// turnFor is how long a turn is assumed to go on before straightening.
	turnFor = 60 * time.Second
	// assuredLate is how much later than the warning time a pass may start when
	// a turn ends another way than assumed: a longer way round still comes.
	assuredLate = time.Minute
	// climbFor is how long a climb or descent is.
	climbFor = 2 * time.Minute
	// steadyDps: less turn than this is a straight line with noise in it.
	steadyDps = 0.15
	// hoverMps: slower than this is staying put, not leaving.
	hoverMps = 15
	// pathEvery is how far apart the points of a straight path are.
	pathEvery = time.Minute
	// nearbyM is how close to a person an aircraft's nearest point is worth
	// marking.
	nearbyM = 5000
	metersPerSecondPerKt = geo.MetersPerNm / 3600
)

// Wanted is what counts as a pass.
type Wanted struct {
	Shape *Shape
	// ElevationFt is the ground's height there.
	ElevationFt float64
	// Overhead asks for a path across the shape; otherwise the aircraft has
	// to be heard at its nearest edge, at HeardAboveDb or more.
	Overhead     bool
	HeardAboveDb float64
	// MaxAltitudeFt leaves out anything higher as it passes; 0 is no limit.
	MaxAltitudeFt float64
	// MilitaryOverhead counts a military aircraft that crosses the shape,
	// however quiet.
	MilitaryOverhead bool
	// IgnoreHeight judges how loud an aircraft is by its distance to the side.
	IgnoreHeight bool
	Lead         time.Duration
	// Steady leaves out an aircraft that is turning, unless it passes however
	// its turn ends (turnEnds), from now to TurnsFor on.
	Steady   bool
	TurnsFor time.Duration
	// AnywayWithin is how soon a pass has to start for Steady not to matter.
	// 0 is never.
	AnywayWithin time.Duration
}

// overheadCounts is whether crossing the shape is enough for this aircraft.
func ( wanted *Wanted ) overheadCounts( military bool ) ( result bool ) {
	result = wanted.Overhead || ( wanted.MilitaryOverhead && military )
	return
}

// Pass is a predicted pass. Times are from now.
type Pass struct {
	// StartsIn is when it first counts (crosses the edge, or can be heard),
	// ClosestIn when it is nearest.
	StartsIn  time.Duration
	ClosestIn time.Duration
	// DistanceM is how far to the side it is at its closest, 0 for over the
	// shape, and AltitudeFt its height above the sea then.
	DistanceM  float64
	AltitudeFt float64
	// LoudestDb is the estimated peak at the shape's nearest edge.
	LoudestDb float64
	// FromDeg is the direction it comes from, as seen from the shape's middle.
	FromDeg float64
}

// Overhead is whether it goes over the shape itself.
func ( pass *Pass ) Overhead() ( result bool ) {
	result = pass.DistanceM == 0
	return
}

// flight is an aircraft being moved forward on a shape's flat map.
type flight struct {
	spot     geo.XY
	heading  float64
	speed    float64
	altitude float64
	climb    float64
	turn     float64
	// turnFor is how long the turn goes on.
	turnFor  time.Duration
	flown    time.Duration
}

// takeOff puts the aircraft where it is now, from where it was when last
// seen. ok is false when there is nothing to predict from.
func takeOff( aircraft *adsb.Aircraft , plane geo.Plane , now time.Time ) ( moving *flight , ok bool ) {
	if aircraft.OnGround || aircraft.HasVector == false || aircraft.HasAltitude == false { return }
	moving = &flight{
		spot:     plane.Flatten( geo.Point{ Lat: aircraft.Lat , Lon: aircraft.Lon } ),
		heading:  aircraft.TrackDeg,
		speed:    aircraft.SpeedKt * metersPerSecondPerKt,
		altitude: aircraft.AltitudeFt,
		climb:    aircraft.RateFpm / 60,
		turn:     aircraft.TurnDps,
		turnFor:  turnFor,
	}
	// The flat map's north leans away from true north off to the side.
	ahead := plane.Flatten( geo.Move( geo.Point{ Lat: aircraft.Lat , Lon: aircraft.Lon } , aircraft.TrackDeg , 1000 ) )
	moving.heading = geo.Normalize( math.Atan2( ahead.X - moving.spot.X , ahead.Y - moving.spot.Y ) * 180 / math.Pi )
	if math.Abs( moving.turn ) < steadyDps { moving.turn = 0 }
	if age := now.Sub( aircraft.SeenAt ); age > 0 { moving.forward( age ) }
	ok = true
	return
}

// endTurn has the turn go on for that long from here.
func ( moving *flight ) endTurn( after time.Duration ) { moving.turnFor = moving.flown + after }

// forward flies for that long, in pieces short enough to follow a turn.
func ( moving *flight ) forward( length time.Duration ) {
	for length > 0 {
		piece := min( length , step )
		length -= piece
		seconds := piece.Seconds()
		turned := 0.0
		if moving.flown < moving.turnFor { turned = moving.turn * seconds }
		heading := ( moving.heading + turned / 2 ) * math.Pi / 180
		moving.spot.X += moving.speed * seconds * math.Sin( heading )
		moving.spot.Y += moving.speed * seconds * math.Cos( heading )
		moving.heading = geo.Normalize( moving.heading + turned )
		if moving.flown < climbFor { moving.altitude += moving.climb * seconds }
		moving.flown += piece
	}
}

// Predict follows an aircraft past a shape. found is false when nothing that
// is wanted starts within the warning time, or the aircraft is already past.
func Predict( aircraft *adsb.Aircraft , wanted Wanted , now time.Time ) ( pass Pass , found bool ) {
	moving , ok := takeOff( aircraft , wanted.Shape.Plane , now )
	if ok == false { return }
	began := *moving
	pass , found = moving.past( KindOf( aircraft ) , aircraft.Military , wanted )
	if found == false || wanted.Steady == false || began.turn == 0 { return }
	if wanted.AnywayWithin > 0 && pass.StartsIn <= wanted.AnywayWithin { return }
	// Far out the ways a turn can end lead to different places. Close in they
	// all lead past the shape, and waiting longer would only lose the warning.
	wanted.Lead += assuredLate
	for _ , after := range turnEnds {
		if after >= wanted.TurnsFor { break }
		if found = began.passesAfter( after , KindOf( aircraft ) , aircraft.Military , wanted ); found == false { return }
	}
	found = began.passesAfter( wanted.TurnsFor , KindOf( aircraft ) , aircraft.Military , wanted )
	return
}

// passesAfter is whether it passes the shape when its turn goes on for that
// long. The flight itself stays where it is.
func ( moving flight ) passesAfter( after time.Duration , kind string , military bool , wanted Wanted ) ( found bool ) {
	moving.endTurn( after )
	_ , found = moving.past( kind , military , wanted )
	return
}

// past flies on and finds how that passes the shape.
func ( moving *flight ) past( kind string , military bool , wanted Wanted ) ( pass Pass , found bool ) {
	// Too far to get there in time, whatever it does.
	horizon := wanted.Lead + beyond
	away := math.Hypot( moving.spot.X , moving.spot.Y ) - wanted.Shape.ReachM
	if away > moving.speed * horizon.Seconds() + audibleMostM { return }

	began := moving.spot
	previous , previous_aside := moving.spot , 0.0
	closest := math.Inf( 1 )
	pass.LoudestDb = math.Inf( -1 )
	for at := time.Duration( 0 ); at <= horizon; at += step {
		if at > 0 { moving.forward( step ) }
		above := ( moving.altitude - wanted.ElevationFt ) * geo.MetersPerFt
		// It has landed, or flown into the ground on this guess.
		if above < 0 && moving.climb < 0 {
			if at > 0 { break }
			above = 0
		}
		aside := wanted.Shape.Distance( moving.spot )
		// A small shape can be crossed whole between two steps.
		over := aside > 0 && previous_aside > 0 && len( wanted.Shape.meets( previous , moving.spot ) ) > 0
		previous , previous_aside = moving.spot , aside
		if over { aside = 0 }
		through := math.Hypot( aside , above )
		loud := Loudness( kind , through )
		counts := aside == 0 && wanted.overheadCounts( military )
		if wanted.Overhead == false && counts == false { counts = wanted.level( kind , aside , above ) >= wanted.HeardAboveDb }
		if wanted.MaxAltitudeFt > 0 && moving.altitude > wanted.MaxAltitudeFt { counts = false }
		if counts && found == false {
			if at > wanted.Lead { break }
			found , pass.StartsIn = true , at
		}
		if found && counts == false { break }
		// Over a large shape the middle is what it is closest to.
		center := math.Hypot( moving.spot.X , moving.spot.Y )
		if found && through + center / 1e6 < closest {
			closest = through + center / 1e6
			pass.ClosestIn , pass.DistanceM , pass.AltitudeFt = at , aside , moving.altitude
		}
		if found { pass.LoudestDb = math.Max( pass.LoudestDb , loud ) }
	}
	// Already past and leaving: nothing is coming, however loud it still is.
	if found && pass.ClosestIn == 0 && pass.DistanceM > 0 && moving.speed > hoverMps { found = false }
	if found { pass.FromDeg = geo.Normalize( math.Atan2( began.X , began.Y ) * 180 / math.Pi ) }
	return
}

// audibleMostM is past where the loudest aircraft can be heard at the lowest
// level a zone can ask for.
const audibleMostM = 25000

// turning is whether it is still in the turn it was seen in.
func ( moving *flight ) turning() ( result bool ) {
	result = moving.turn != 0 && moving.flown < moving.turnFor
	return
}

// landed is whether it has come down to sea level on this guess, where its
// path ends: the ground's height is only known at a zone.
func ( moving *flight ) landed() ( result bool ) {
	result = moving.climb < 0 && moving.altitude <= 0
	return
}

// Path is where an aircraft is expected to be over the next while, for the
// map: a point every minute, and every step of a turn.
func Path( aircraft *adsb.Aircraft , length time.Duration , now time.Time ) ( points []geo.Point ) {
	plane := geo.Plane{ Origin: geo.Point{ Lat: aircraft.Lat , Lon: aircraft.Lon } }
	points = []geo.Point{}
	moving , ok := takeOff( aircraft , plane , now )
	if ok == false || moving.speed == 0 { return }
	points = append( points , plane.Unflatten( moving.spot ) )
	for at := step; at <= length; at += step {
		turning := moving.turning()
		moving.forward( step )
		if turning || at % pathEvery == 0 || at == length || moving.landed() { points = append( points , plane.Unflatten( moving.spot ) ) }
		if moving.landed() { break }
	}
	return
}

// Moment is one point of a path.
type Moment struct {
	Point      geo.Point
	In         time.Duration
	AltitudeFt float64
	// DistanceM is how far from the person Nearest is about.
	DistanceM float64
	// Entering is a Crossings moment going into the shape rather than out.
	Entering bool
}

// leg is one step of a flight on a flat map.
type leg struct {
	from , to           geo.XY
	from_feet , to_feet float64
	at                  time.Duration
}

func ( each *leg ) spot( part float64 ) ( spot geo.XY ) {
	spot = geo.XY{ X: each.from.X + part * ( each.to.X - each.from.X ) , Y: each.from.Y + part * ( each.to.Y - each.from.Y ) }
	return
}

func ( each *leg ) moment( plane geo.Plane , part float64 ) ( moment Moment ) {
	moment = Moment{
		Point:      plane.Unflatten( each.spot( part ) ),
		In:         each.at + time.Duration( part * float64( step ) ),
		AltitudeFt: each.from_feet + part * ( each.to_feet - each.from_feet ),
	}
	return
}

// legs flies an aircraft on until it lands, one step at a time.
func ( moving *flight ) legs( length time.Duration , visit func( each *leg ) ) {
	for at := time.Duration( 0 ); at < length && moving.landed() == false; at += step {
		each := &leg{ from: moving.spot , from_feet: moving.altitude , at: at }
		moving.forward( step )
		each.to , each.to_feet = moving.spot , moving.altitude
		visit( each )
	}
}

// Crossings is every place the expected path meets the shape's outline, in
// order. Whether the pass would alert does not matter here.
func Crossings( aircraft *adsb.Aircraft , shape *Shape , length time.Duration , now time.Time ) ( moments []Moment ) {
	moving , ok := takeOff( aircraft , shape.Plane , now )
	if ok == false || math.Hypot( moving.spot.X , moving.spot.Y ) - shape.ReachM > moving.speed * length.Seconds() { return }
	inside := shape.Distance( moving.spot ) == 0
	moving.legs( length , func( each *leg ) {
		parts := shape.meets( each.from , each.to )
		if len( parts ) == 0 { return }
		// Which side each piece between two meetings is on, so that touching
		// a corner, or meeting two edges at one, is not a crossing.
		for index , part := range parts {
			end := 1.0
			if index + 1 < len( parts ) { end = parts[ index + 1 ] }
			if end - part < 1e-9 && index + 1 < len( parts ) { continue }
			now_inside := shape.Distance( each.spot( ( part + end ) / 2 ) ) == 0
			if now_inside == inside { continue }
			inside = now_inside
			moment := each.moment( shape.Plane , part )
			moment.Entering = inside
			moments = append( moments , moment )
		}
	} )
	return
}

// Nearest is where the expected path comes closest to a person. found is false
// when that is behind it, further on than length, or not near.
func Nearest( aircraft *adsb.Aircraft , person geo.Point , length time.Duration , now time.Time ) ( moment Moment , found bool ) {
	plane := geo.Plane{ Origin: person }
	moving , ok := takeOff( aircraft , plane , now )
	if ok == false || math.Hypot( moving.spot.X , moving.spot.Y ) - nearbyM > moving.speed * length.Seconds() { return }
	closest := math.Inf( 1 )
	moving.legs( length , func( each *leg ) {
		way := geo.XY{ X: each.to.X - each.from.X , Y: each.to.Y - each.from.Y }
		part , squared := 0.0 , way.X * way.X + way.Y * way.Y
		if squared > 0 { part = math.Max( 0 , math.Min( 1 , -( each.from.X * way.X + each.from.Y * way.Y ) / squared ) ) }
		spot := each.spot( part )
		if away := math.Hypot( spot.X , spot.Y ); away < closest {
			closest = away
			moment = each.moment( plane , part )
			moment.DistanceM = away
		}
	} )
	found = closest <= nearbyM && moment.In > 0 && moment.In < length
	return
}
