// Package flyover works out which aircraft are about to pass over, or within
// earshot of, the places people watch, and says so in time.
//
//   - shape.go is a watched place on a flat map;
//   - predict.go moves an aircraft forward and finds how it passes the place;
//   - hearing.go estimates how loud it will be there;
//   - live.go holds where people are, for zones that follow them;
//   - engine.go puts it together every few seconds and decides who to tell;
//   - message.go is the words.
package flyover

import (
	math "math"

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

// toSegment is the distance from a spot to the line between two others.
func toSegment( spot geo.XY , a geo.XY , b geo.XY ) ( meters float64 ) {
	along := geo.XY{ X: b.X - a.X , Y: b.Y - a.Y }
	length := along.X * along.X + along.Y * along.Y
	part := 0.0
	if length > 0 { part = math.Max( 0 , math.Min( 1 , ( ( spot.X - a.X ) * along.X + ( spot.Y - a.Y ) * along.Y ) / length ) ) }
	meters = math.Hypot( spot.X - a.X - part * along.X , spot.Y - a.Y - part * along.Y )
	return
}
