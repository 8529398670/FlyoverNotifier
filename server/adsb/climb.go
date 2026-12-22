package adsb

import (
	time "time"
)

const (
	// An aircraft that rises climbLeastFt within ClimbWithin of being first
	// heard, without first sinking climbDipFt, was taking off.
	ClimbWithin  = 5 * time.Minute
	climbLeastFt = 700
	climbDipFt   = 200
	// ClimbingFpm: one first heard going up at least this fast was too.
	ClimbingFpm = 300
)

// ClimbedAway is whether the first reports are of a takeoff: an aircraft first
// heard low beside an airport may as well be landing there or passing by.
func ClimbedAway( heard []Heard ) ( result bool ) {
	if len( heard ) == 0 || heard[ 0 ].HasAltitude == false { return }
	for _ , each := range heard[ 1: ] {
		if each.At.Sub( heard[ 0 ].At ) > ClimbWithin { break }
		if each.HasAltitude == false { continue }
		if each.AltitudeFt < heard[ 0 ].AltitudeFt - climbDipFt { return }
		if each.AltitudeFt >= heard[ 0 ].AltitudeFt + climbLeastFt {
			result = true
			return
		}
	}
	return
}
