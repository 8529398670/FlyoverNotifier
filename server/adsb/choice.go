package adsb

import (
	sort "sort"
	strings "strings"
)

// Choice is which sources one person wants. The zero value is all of them,
// with the positions shared between everyone on the server. Two people who
// want the same have equal Choices, so it can be a map key.
type Choice struct {
	// off is the names of the sources not wanted, sorted, with a comma after
	// each.
	off string
	// OwnOnly leaves out positions from sources that are not wanted, which
	// were asked for someone else.
	OwnOnly bool
}

func NewChoice( off []string , own_only bool ) ( choice Choice ) {
	names := append( []string{} , off... )
	sort.Strings( names )
	for _ , name := range names { choice.off += name + "," }
	choice.OwnOnly = own_only
	return
}

// Wants is whether a source is asked about this person's places.
func ( choice Choice ) Wants( name string ) ( result bool ) {
	result = strings.Contains( "," + choice.off , "," + name + "," ) == false
	return
}

// Admits is whether this person sees a source's positions.
func ( choice Choice ) Admits( name string ) ( result bool ) {
	result = choice.OwnOnly == false || choice.Wants( name )
	return
}

// Seen is the Choice that admits the same positions, the same one for
// everybody who shares.
func ( choice Choice ) Seen() ( seen Choice ) {
	if choice.OwnOnly { seen = choice }
	return
}
