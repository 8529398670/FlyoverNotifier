package places

import (
	math "math"
	regexp "regexp"
	strings "strings"

	config "flyovernotifier/server/config"
	geo "flyovernotifier/server/geo"
)

// Photon knows few house numbers and answers with other streets instead.
// Nominatim also works numbers out from the ones around them, so a full
// search with Photon asks it too, when the query may be a street address or
// Photon had nothing.

const (
	// sameSpot is how close, in degrees, two providers' answers are when
	// they are one place: about 50 m.
	sameSpot = 0.0005
	// numberParts is how much of a label's start can hold a house number. A
	// postcode comes later.
	numberParts = 2
)

// unit is an apartment in a street address, which Nominatim finds nothing for.
var unit = regexp.MustCompile( `(?i)^(\d\S*\s.*?)[\s,]+(?:(?:apartment|apt|suite|ste|unit|room|rm)\.?\s*#?\s*|#\s*)(?:\d[\w-]*|[a-z]\d*)(\s|,|$)` )

func withoutUnit( query string ) ( result string ) {
	result = strings.TrimSpace( unit.ReplaceAllString( query , "$1$2" ) )
	return
}

// houseNumbers is the words of a query that can be a house number, none when
// it cannot be a street address.
func houseNumbers( query string ) ( numbers []string ) {
	words := strings.FieldsFunc( query , func( each rune ) bool { return each == ' ' || each == ',' } )
	for _ , word := range words {
		if word[ 0 ] >= '0' && word[ 0 ] <= '9' { numbers = append( numbers , word ) }
	}
	if len( numbers ) == len( words ) { numbers = nil }
	return
}

func ( place Place ) hasNumber( numbers []string ) ( found bool ) {
	for index , part := range strings.Split( place.Label , "," ) {
		if index == numberParts { return }
		for _ , number := range numbers {
			if strings.EqualFold( strings.TrimSpace( part ) , number ) { found = true }
		}
	}
	return
}

func ( finder *Finder ) searchPhoton( settings config.FlyoverSection , provider *Provider , question Question ) ( places []Place , err error ) {
	nominatim := FindProvider( Nominatim )
	if nominatim.On( settings ) == false {
		places , err = finder.find( "search" , settings , provider , question , provider.search )
		return
	}
	numbers := houseNumbers( question.Query )
	var others []Place
	var others_err error
	asked := make( chan struct{} )
	ask := func() {
		defer close( asked )
		others , others_err = finder.find( "search" , settings , nominatim , question , nominatim.search )
	}
	if len( numbers ) > 0 { go ask() }
	places , err = finder.find( "search" , settings , provider , question , provider.search )
	if len( numbers ) == 0 {
		if err == nil && len( places ) > 0 { return }
		ask()
	}
	<-asked
	// One answer is enough.
	if others_err != nil { return }
	err = nil
	exact , rest := []Place{} , []Place{}
	for _ , each := range others {
		if each.hasNumber( numbers ) { exact = append( exact , each ) } else { rest = append( rest , each ) }
	}
	places = combine( exact , places , rest )
	return
}

// combine is the lists after one another, without what an earlier list has.
func combine( lists ...[]Place ) ( places []Place ) {
	places = []Place{}
	for _ , list := range lists {
		before := places
		for _ , each := range list {
			known := false
			for _ , other := range before { known = known || near( each.Center , other.Center ) }
			if known == false && len( places ) < placesMost { places = append( places , each ) }
		}
	}
	return
}

func near( one geo.Point , other geo.Point ) ( result bool ) {
	result = math.Abs( one.Lat - other.Lat ) < sameSpot && math.Abs( one.Lon - other.Lon ) < sameSpot
	return
}
