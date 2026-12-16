package adsb

import (
	math "math"
	sort "sort"

	geo "flyovernotifier/server/geo"
)

const (
	// MaxRadiusNm is the largest circle the services answer for.
	MaxRadiusNm = 250
	// mergeRadiusNm is how large a circle may grow to take in another place:
	// one bigger question costs less of a quota than two.
	mergeRadiusNm = 150
	// centerGrid is what a center is rounded to, in degrees: about 5.5 km, so
	// the services are not told where anyone lives. gridSlackNm makes up for
	// the move.
	centerGrid  = 0.05
	gridSlackNm = 3
)

// Area is one question: every aircraft within RadiusNm of a point.
type Area struct {
	Lat      float64
	Lon      float64
	RadiusNm int
}

// Plan covers the wanted circles with as few areas as it easily can. The same
// circles give the same areas, whatever order they come in.
func Plan( wanted []Area ) ( areas []Area ) {
	areas = []Area{}
	sorted := append( []Area{} , wanted... )
	sort.Slice( sorted , func( i int , j int ) bool {
		a , b := sorted[ i ] , sorted[ j ]
		if a.RadiusNm != b.RadiusNm { return a.RadiusNm > b.RadiusNm }
		if a.Lat != b.Lat { return a.Lat < b.Lat }
		return a.Lon < b.Lon
	} )
	for _ , each := range sorted {
		area := coarse( each )
		placed := false
		for index := range areas {
			joined := enclose( areas[ index ] , area )
			if joined.RadiusNm > max( mergeRadiusNm , areas[ index ].RadiusNm ) { continue }
			areas[ index ] = joined
			placed = true
			break
		}
		if placed == false { areas = append( areas , area ) }
	}
	return
}

func coarse( area Area ) ( result Area ) {
	result = Area{
		Lat:      math.Round( area.Lat / centerGrid ) * centerGrid,
		Lon:      math.Round( area.Lon / centerGrid ) * centerGrid,
		RadiusNm: min( area.RadiusNm + gridSlackNm , MaxRadiusNm ),
	}
	return
}

// enclose is the circle around both: one of them when it holds the other,
// else a coarse circle around the two.
func enclose( a Area , b Area ) ( result Area ) {
	apart := geo.Distance( geo.Point{ Lat: a.Lat , Lon: a.Lon } , geo.Point{ Lat: b.Lat , Lon: b.Lon } ) / geo.MetersPerNm
	if apart + float64( b.RadiusNm ) <= float64( a.RadiusNm ) {
		result = a
		return
	}
	if apart + float64( a.RadiusNm ) <= float64( b.RadiusNm ) {
		result = b
		return
	}
	radius := ( apart + float64( a.RadiusNm ) + float64( b.RadiusNm ) ) / 2
	toward := geo.Bearing( geo.Point{ Lat: a.Lat , Lon: a.Lon } , geo.Point{ Lat: b.Lat , Lon: b.Lon } )
	center := geo.Move( geo.Point{ Lat: a.Lat , Lon: a.Lon } , toward , ( radius - float64( a.RadiusNm ) ) * geo.MetersPerNm )
	result = coarse( Area{ Lat: center.Lat , Lon: center.Lon , RadiusNm: int( math.Ceil( radius ) ) } )
	// coarse caps at MaxRadiusNm; a circle that would need more is not a merge.
	if radius + gridSlackNm > MaxRadiusNm { result.RadiusNm = MaxRadiusNm + 1 }
	return
}
