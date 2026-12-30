package models

import (
	errors "errors"
	slices "slices"
)

var ErrZoneFilterMany = errors.New( "each field of the filter takes up to 20 entries" )

// ZoneFilter is which aircraft a zone alerts about. Any one entry of any field
// is enough, unlike in PlaneAlertSettings, and with none at all every aircraft
// is. It narrows what Mode already counts. The entries are as in
// PlaneAlertSettings. SkipMedical is apart from those: it leaves out air
// ambulances, also ones that an entry matches. With it, SkipHiddenOwner also
// leaves out helicopters whose registered owner does not say who flies them.
type ZoneFilter struct {
	Military        bool     `json:"military,omitempty"`
	Classes         []string `json:"classes,omitempty"`
	Types           []string `json:"types,omitempty"`
	Callsigns       []string `json:"callsigns,omitempty"`
	Registrations   []string `json:"registrations,omitempty"`
	SkipMedical     bool     `json:"skip_medical,omitempty"`
	SkipHiddenOwner bool     `json:"skip_hidden_owner,omitempty"`
}

// Empty is whether it has no entries, so that only SkipMedical leaves any out.
func ( filter *ZoneFilter ) Empty() ( result bool ) {
	result = filter.Military == false && filter.nothingElse()
	return
}

// OnlyMilitary is whether it lets through military aircraft and no others.
func ( filter *ZoneFilter ) OnlyMilitary() ( result bool ) {
	result = filter.Military && filter.nothingElse()
	return
}

// nothingElse is whether no field but Military says anything.
func ( filter *ZoneFilter ) nothingElse() ( result bool ) {
	result = len( filter.Classes ) + len( filter.Types ) + len( filter.Callsigns ) + len( filter.Registrations ) == 0
	return
}

// Check cleans the entries and says what is wrong with them. Whether the
// classes exist is for the caller, who knows them.
func ( filter *ZoneFilter ) Check() ( err error ) {
	for _ , field := range []*[]string{ &filter.Types , &filter.Callsigns , &filter.Registrations } {
		if *field , err = cleanPatterns( *field ); err != nil {
			if errors.Is( err , ErrPlaneAlertMany ) { err = ErrZoneFilterMany }
			return
		}
	}
	var classes []string
	for _ , class := range filter.Classes {
		if slices.Contains( classes , class ) == false { classes = append( classes , class ) }
	}
	filter.Classes = classes
	return
}
