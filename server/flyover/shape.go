// Package flyover works out which aircraft are about to pass over, or within
// earshot of, the places people watch, and says so in time.
//
//   - shape.go is a watched place on a flat map;
//   - predict.go moves an aircraft forward and finds how it passes the place;
//   - hearing.go estimates how loud it will be there;
//   - live.go holds where people are, for zones that follow them;
//   - traffic.go keeps what flies near each zone, for server/analysis;
//   - overhead.go is what is over a place now, and what has just been;
//   - replay.go records the flight behind each alert, to play it again;
//   - engine.go puts it together every few seconds and decides who to tell;
//   - message.go is the words.
package flyover

import (
	math "math"
	sort "sort"

	geo "flyovernotifier/server/geo"
)

// Shape is a watched place: a circle around a point, or a polygon.
type Shape struct {
	Plane   geo.Plane
	RadiusM float64
	// Polygon is empty for a circle, whose center is the plane's origin.
	Polygon []geo.XY
	// ReachM is how far the shape goes from the plane's origin.
	ReachM float64
}

func NewCircle( center geo.Point , radius_m float64 ) ( shape *Shape ) {
	shape = &Shape{ Plane: geo.Plane{ Origin: center } , RadiusM: radius_m , ReachM: radius_m }
	return
}

// NewPolygon takes the corners in order, without repeating the first.
func NewPolygon( points []geo.Point ) ( shape *Shape ) {
	middle := geo.Point{}
	for _ , point := range points {
		middle.Lat += point.Lat / float64( len( points ) )
		middle.Lon += point.Lon / float64( len( points ) )
	}
	shape = &Shape{ Plane: geo.Plane{ Origin: middle } }
	for _ , point := range points {
		spot := shape.Plane.Flatten( point )
		shape.Polygon = append( shape.Polygon , spot )
		shape.ReachM = math.Max( shape.ReachM , math.Hypot( spot.X , spot.Y ) )
	}
	return
}

// Distance is the meters from a spot to the shape's nearest edge, 0 inside.
func ( shape *Shape ) Distance( spot geo.XY ) ( meters float64 ) {
	if len( shape.Polygon ) == 0 {
		meters = math.Max( 0 , math.Hypot( spot.X , spot.Y ) - shape.RadiusM )
		return
	}
	inside := false
	meters = math.Inf( 1 )
	previous := shape.Polygon[ len( shape.Polygon ) - 1 ]
	for _ , corner := range shape.Polygon {
		if ( corner.Y > spot.Y ) != ( previous.Y > spot.Y ) &&
			spot.X < ( previous.X - corner.X ) * ( spot.Y - corner.Y ) / ( previous.Y - corner.Y ) + corner.X {
			inside = inside == false
		}
		meters = math.Min( meters , toSegment( spot , previous , corner ) )
		previous = corner
	}
	if inside { meters = 0 }
	return
}

// outlineCorners is how many corners a Grown outline has.
const outlineCorners = 120

// Grown is the outline of everywhere within that many meters of the shape, as
// seen from the middle of it: a hollow that cannot be seen from there is
// filled in.
func ( shape *Shape ) Grown( meters float64 ) ( outline []geo.Point ) {
	for corner := 0; corner < outlineCorners; corner++ {
		angle := 2 * math.Pi * float64( corner ) / outlineCorners
		away := shape.ReachM + meters
		// Nothing is nearer than Distance says, so stepping in by that much
		// never goes past the edge.
		for away > 0 {
			over := shape.Distance( geo.XY{ X: away * math.Sin( angle ) , Y: away * math.Cos( angle ) } ) - meters
			if over <= 0 { break }
			away -= math.Max( over , 1 )
		}
		away = math.Max( away , 0 )
		outline = append( outline , shape.Plane.Unflatten( geo.XY{ X: away * math.Sin( angle ) , Y: away * math.Cos( angle ) } ) )
	}
	return
}

// toSegment is the distance from a spot to the line between two others.
func toSegment( spot geo.XY , a geo.XY , b geo.XY ) ( meters float64 ) {
	along := geo.XY{ X: b.X - a.X , Y: b.Y - a.Y }
	length := along.X * along.X + along.Y * along.Y
	part := 0.0
	if length > 0 { part = math.Max( 0 , math.Min( 1 , ( ( spot.X - a.X ) * along.X + ( spot.Y - a.Y ) * along.Y ) / length ) ) }
	meters = math.Hypot( spot.X - a.X - part * along.X , spot.Y - a.Y - part * along.Y )
	return
}

// meets is where the line between two spots meets the shape's outline, as
// parts of the way from a to b, in order.
func ( shape *Shape ) meets( a geo.XY , b geo.XY ) ( parts []float64 ) {
	way := geo.XY{ X: b.X - a.X , Y: b.Y - a.Y }
	length := math.Hypot( way.X , way.Y )
	if length == 0 || math.Hypot( a.X , a.Y ) > shape.ReachM + length { return }
	// A little over on each side, so that rounding loses no meeting right at a
	// corner or between one step and the next.
	within := func( part float64 ) ( ok bool ) {
		ok = part > -1e-9 && part < 1 + 1e-9
		return
	}
	add := func( part float64 ) {
		if within( part ) { parts = append( parts , math.Max( 0 , math.Min( 1 , part ) ) ) }
	}
	if len( shape.Polygon ) == 0 {
		// |a + part * way| = radius
		half := ( a.X * way.X + a.Y * way.Y ) / ( length * length )
		rest := ( a.X * a.X + a.Y * a.Y - shape.RadiusM * shape.RadiusM ) / ( length * length )
		if under := half * half - rest; under > 0 {
			add( -half - math.Sqrt( under ) )
			add( -half + math.Sqrt( under ) )
		}
		return
	}
	previous := shape.Polygon[ len( shape.Polygon ) - 1 ]
	for _ , corner := range shape.Polygon {
		edge := geo.XY{ X: corner.X - previous.X , Y: corner.Y - previous.Y }
		to := geo.XY{ X: previous.X - a.X , Y: previous.Y - a.Y }
		// 0 is parallel: the edges beside this one are met instead.
		if across := way.X * edge.Y - way.Y * edge.X; across != 0 {
			if along := ( to.X * way.Y - to.Y * way.X ) / across; within( along ) { add( ( to.X * edge.Y - to.Y * edge.X ) / across ) }
		}
		previous = corner
	}
	sort.Float64s( parts )
	return
}
