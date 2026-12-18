package models

import (
	errors "errors"
)

// SoundMax is the longest name Pushover gives a sound, with room to spare.
const SoundMax = 64

var ErrSound = errors.New( "a sound is one of the names from GET /api/notifications/pushover/sounds" )

// CheckSound is whether text could name a Pushover sound. Whether there is one
// is not asked: they come and go on pushover.net, and Pushover plays the
// person's usual one for a name it does not know. Empty is the usual one.
func CheckSound( text string ) ( err error ) {
	if len( text ) > SoundMax { err = ErrSound }
	for _ , each := range text {
		letter := ( each >= 'a' && each <= 'z' ) || ( each >= 'A' && each <= 'Z' ) || ( each >= '0' && each <= '9' )
		if letter == false && each != '_' && each != '-' { err = ErrSound }
	}
	return
}
