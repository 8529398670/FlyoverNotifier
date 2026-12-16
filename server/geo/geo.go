// Package geo is the little geometry the app needs: distances and bearings on
// the globe, and a flat local map in meters around a point for everything
// that happens within a few hundred kilometers of it.
package geo

import (
	math "math"
)

const (
	earthRadiusM = 6371008.8
	MetersPerNm  = 1852.0
	MetersPerFt  = 0.3048
)

// Point is a place, in degrees.
type Point struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

// Valid is a real latitude and longitude.
func ( point Point ) Valid() ( ok bool ) {
	ok = math.Abs( point.Lat ) <= 90 && math.Abs( point.Lon ) <= 180
	return
}

func radians( degrees float64 ) ( result float64 ) {
	result = degrees * math.Pi / 180
	return
}

// Normalize brings an angle into 0 to 360.
func Normalize( degrees float64 ) ( result float64 ) {
	result = math.Mod( degrees , 360 )
	if result < 0 { result += 360 }
	return
}

// Turn is the shortest way from one heading to another, -180 to 180.
func Turn( from float64 , to float64 ) ( result float64 ) {
	result = Normalize( to - from )
	if result > 180 { result -= 360 }
	return
}

// Distance is the meters between two places.
func Distance( a Point , b Point ) ( meters float64 ) {
	lat := radians( b.Lat - a.Lat ) / 2
	lon := radians( b.Lon - a.Lon ) / 2
	h := math.Sin( lat ) * math.Sin( lat ) + math.Cos( radians( a.Lat ) ) * math.Cos( radians( b.Lat ) ) * math.Sin( lon ) * math.Sin( lon )
	meters = 2 * earthRadiusM * math.Asin( math.Min( 1 , math.Sqrt( h ) ) )
	return
}

// Bearing is the heading from a to b.
func Bearing( a Point , b Point ) ( degrees float64 ) {
	lon := radians( b.Lon - a.Lon )
	y := math.Sin( lon ) * math.Cos( radians( b.Lat ) )
	x := math.Cos( radians( a.Lat ) ) * math.Sin( radians( b.Lat ) ) - math.Sin( radians( a.Lat ) ) * math.Cos( radians( b.Lat ) ) * math.Cos( lon )
	degrees = Normalize( math.Atan2( y , x ) * 180 / math.Pi )
	return
}

// Move is the place that many meters from start on a heading.
func Move( start Point , degrees float64 , meters float64 ) ( end Point ) {
	angle := meters / earthRadiusM
	lat , heading := radians( start.Lat ) , radians( degrees )
	end_lat := math.Asin( math.Sin( lat ) * math.Cos( angle ) + math.Cos( lat ) * math.Sin( angle ) * math.Cos( heading ) )
	end_lon := radians( start.Lon ) + math.Atan2( math.Sin( heading ) * math.Sin( angle ) * math.Cos( lat ) , math.Cos( angle ) - math.Sin( lat ) * math.Sin( end_lat ) )
	end = Point{ Lat: end_lat * 180 / math.Pi , Lon: Normalize( end_lon * 180 / math.Pi + 180 ) - 180 }
	return
}

// XY is a spot on a Plane, meters east and north of its origin.
type XY struct {
	X float64
	Y float64
}

// Plane is a flat map around Origin, true in distance and heading from it.
type Plane struct {
	Origin Point
}

func ( plane Plane ) Flatten( point Point ) ( spot XY ) {
	distance := Distance( plane.Origin , point )
	if distance == 0 { return }
	heading := radians( Bearing( plane.Origin , point ) )
	spot = XY{ X: distance * math.Sin( heading ) , Y: distance * math.Cos( heading ) }
	return
}

func ( plane Plane ) Unflatten( spot XY ) ( point Point ) {
	point = Move( plane.Origin , math.Atan2( spot.X , spot.Y ) * 180 / math.Pi , math.Hypot( spot.X , spot.Y ) )
	return
}
