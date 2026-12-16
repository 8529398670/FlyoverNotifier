package brand

import (
	math "math"
)

// The app's mark: an airliner climbing to the upper right, with the sound it
// leaves behind it. The plane is drawn nose up around 0 , 0 and then turned.
const (
	markTurn    = 45.0 // degrees clockwise from nose up
	markCenterX = 585
	markCenterY = 415
	// smallMark is the largest icon, in pixels, that leaves the sound waves
	// out: at those they blur into the tail.
	smallMark = 32
)

// planeHalf is the right-hand side of the plane, nose to tail, mirrored for
// the left. Two numbers are a straight line to there, four a curve.
var planeHalf = [][]float32{
	{ 0 , -375 } , { 56 , -375 , 56 , -235 } , { 56 , -105 },
	{ 335 , 85 } , { 350 , 98 , 350 , 118 } , { 350 , 158 } , { 56 , 78 },
	{ 44 , 225 } , { 138 , 292 } , { 145 , 298 , 145 , 308 } , { 145 , 345 } , { 0 , 308 },
}

// waves are the sound's arcs: radius from the plane's center, and half the
// angle each one spans.
var waves = []struct{ radius , half float64 }{ { 435 , 17 } , { 535 , 20 } }

const waveWidth = 48

// mark is the app's mark in the canvas's units. small is for the sizes that
// show the plane alone, larger and centered.
func mark( small bool ) ( result path ) {
	center_x , center_y , scale := float64( markCenterX ) , float64( markCenterY ) , 0.9
	if small { center_x , center_y , scale = 490 , 510 , 1.18 }
	sin , cos := math.Sincos( markTurn * math.Pi / 180 )
	add := func( op byte , points ...float32 ) {
		turned := make( []float32 , 0 , len( points ) )
		for at := 0 ; at < len( points ) ; at += 2 {
			x , y := float64( points[ at ] ) * scale , float64( points[ at + 1 ] ) * scale
			turned = append( turned , float32( center_x + x * cos - y * sin ) , float32( center_y + x * sin + y * cos ) )
		}
		result = append( result , step{ op , turned } )
	}

	add( 'M' , planeHalf[ 0 ]... )
	for _ , to := range planeHalf[ 1: ] {
		if len( to ) == 4 { add( 'Q' , to... ) } else { add( 'L' , to... ) }
	}
	for index := len( planeHalf ) - 1 ; index > 0 ; index-- {
		from , to := planeHalf[ index ] , planeHalf[ index - 1 ]
		x , y := -to[ len( to ) - 2 ] , to[ len( to ) - 1 ]
		if len( from ) == 4 { add( 'Q' , -from[ 0 ] , from[ 1 ] , x , y ) } else { add( 'L' , x , y ) }
	}
	if small { return }

	// Each wave is a band around straight down, the way the tail points,
	// with rounded ends.
	for _ , wave := range waves {
		half := wave.half * math.Pi / 180
		outer , inner := wave.radius + waveWidth / 2 , wave.radius - waveWidth / 2
		at := func( radius float64 , angle float64 , along float64 ) ( x float32 , y float32 ) {
			x = float32( radius * math.Sin( angle ) + along * math.Cos( angle ) )
			y = float32( radius * math.Cos( angle ) - along * math.Sin( angle ) )
			return
		}
		curve := func( a_radius , a_angle , a_along , b_radius , b_angle , b_along float64 ) {
			x1 , y1 := at( a_radius , a_angle , a_along )
			x2 , y2 := at( b_radius , b_angle , b_along )
			x3 , y3 := at( b_radius , b_angle , 0 )
			add( 'C' , x1 , y1 , x2 , y2 , x3 , y3 )
		}
		bend := 4.0 / 3 * math.Tan( half / 2 ) // an arc of 2 * half as a cubic
		round := waveWidth * 2.0 / 3           // a half circle as a cubic
		x , y := at( outer , -half , 0 )
		add( 'M' , x , y )
		curve( outer , -half , outer * bend , outer , half , -outer * bend )
		curve( outer , half , round , inner , half , round )
		curve( inner , half , -inner * bend , inner , -half , inner * bend )
		curve( inner , -half , -round , outer , -half , -round )
	}
	return
}
