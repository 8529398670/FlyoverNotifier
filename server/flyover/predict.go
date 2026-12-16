package flyover

import (
	math "math"
	time "time"

	adsb "flyovernotifier/server/adsb"
	geo "flyovernotifier/server/geo"
)

const (
	step = 2 * time.Second
	// beyond is how far past the warning time the flight is followed, so the
	// closest point of a pass that starts in time is still found.
	beyond = 3 * time.Minute
	// turnFor is how long a turn is assumed to go on before straightening.
	turnFor = 60 * time.Second
	// climbFor is how long a climb or descent is.
	climbFor = 2 * time.Minute
	// steadyDps: less turn than this is a straight line with noise in it.
	steadyDps = 0.15
	// hoverMps: slower than this is staying put, not leaving.
	hoverMps = 15
	// pathEvery thins the path kept for the map.
	pathEvery = 5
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
	Lead          time.Duration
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
	}
	// The flat map's north leans away from true north off to the side.
	ahead := plane.Flatten( geo.Move( geo.Point{ Lat: aircraft.Lat , Lon: aircraft.Lon } , aircraft.TrackDeg , 1000 ) )
	moving.heading = geo.Normalize( math.Atan2( ahead.X - moving.spot.X , ahead.Y - moving.spot.Y ) * 180 / math.Pi )
	if math.Abs( moving.turn ) < steadyDps { moving.turn = 0 }
	if age := now.Sub( aircraft.SeenAt ); age > 0 { moving.forward( age ) }
	ok = true
	return
}

// forward flies for that long, in pieces short enough to follow a turn.
func ( moving *flight ) forward( length time.Duration ) {
	for length > 0 {
		piece := min( length , step )
		length -= piece
		seconds := piece.Seconds()
		turned := 0.0
		if moving.flown < turnFor { turned = moving.turn * seconds }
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
	// Too far to get there in time, whatever it does.
	horizon := wanted.Lead + beyond
	away := math.Hypot( moving.spot.X , moving.spot.Y ) - wanted.Shape.ReachM
	if away > moving.speed * horizon.Seconds() + audibleMostM { return }

	kind := KindOf( aircraft )
	began := moving.spot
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
		through := math.Hypot( aside , above )
		loud := Loudness( kind , through )
		counts := aside == 0
		if wanted.Overhead == false { counts = loud >= wanted.HeardAboveDb }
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

// audibleMostM is past where the loudest aircraft can be heard at the highest
// sensitivity.
const audibleMostM = 25000

// Path is where an aircraft is expected to be over the next while, for the
// map: a point every ten seconds.
func Path( aircraft *adsb.Aircraft , length time.Duration , now time.Time ) ( points []geo.Point ) {
	plane := geo.Plane{ Origin: geo.Point{ Lat: aircraft.Lat , Lon: aircraft.Lon } }
	points = []geo.Point{}
	moving , ok := takeOff( aircraft , plane , now )
	if ok == false { return }
	for at := time.Duration( 0 ); at <= length; at += step * pathEvery {
		if at > 0 { moving.forward( step * pathEvery ) }
		points = append( points , plane.Unflatten( moving.spot ) )
	}
	return
}
