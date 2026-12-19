package places

import (
	math "math"
	url "net/url"
	strconv "strconv"
	strings "strings"

	geo "flyovernotifier/server/geo"
)

// match is one result as Nominatim's jsonv2 gives it, with its numbers as
// text. Box is south, north, west, east.
type match struct {
	Name  string   `json:"name"`
	Label string   `json:"display_name"`
	Lat   string   `json:"lat"`
	Lon   string   `json:"lon"`
	Box   []string `json:"boundingbox"`
}

// nearHalf is half the size, in degrees, of the box preferred around the map.
const nearHalf = 1.0

func askNominatim( finder *Finder , base string , question Question ) ( places []Place , err error ) {
	matches := []match{}
	wanted := url.Values{ "q": { withoutUnit( question.Query ) } , "format": { "jsonv2" } , "limit": { strconv.Itoa( placesMost ) } }
	if question.Near != nil && strings.ContainsAny( question.Query , "0123456789" ) {
		// Only a preference: places outside it are found too. Not for a name:
		// it would put Paris, Kentucky before Paris, France.
		west , east := math.Max( question.Near.Lon - nearHalf , -180 ) , math.Min( question.Near.Lon + nearHalf , 180 )
		south , north := math.Max( question.Near.Lat - nearHalf , -90 ) , math.Min( question.Near.Lat + nearHalf , 90 )
		wanted.Set( "viewbox" , strings.Join( []string{ degrees( west ) , degrees( north ) , degrees( east ) , degrees( south ) } , "," ) )
	}
	if err = finder.get( strings.TrimRight( base , "/" ) + "/search" , wanted , question.Language , &matches ); err != nil { return }
	places = []Place{}
	for _ , each := range matches {
		if place , ok := each.place(); ok { places = append( places , place ) }
	}
	return
}

func ( found match ) place() ( place Place , ok bool ) {
	if len( found.Box ) != 4 { return }
	numbers := [ 6 ]float64{}
	for index , text := range append( []string{ found.Lat , found.Lon } , found.Box... ) {
		number , err := strconv.ParseFloat( text , 64 )
		if err != nil || math.IsNaN( number ) || math.IsInf( number , 0 ) { return }
		numbers[ index ] = number
	}
	place = Place{ Name: found.Name , Label: found.Label , Center: geo.Point{ Lat: numbers[ 0 ] , Lon: numbers[ 1 ] } }
	// A street address has no name of its own, and its label starts with the
	// number: "12, Main Street, Jordan".
	if place.Name == "" {
		first , rest , _ := strings.Cut( found.Label , "," )
		street , _ , _ := strings.Cut( rest , "," )
		place.Name = first
		if len( houseNumbers( first + " x" ) ) > 0 { place.Name = strings.TrimSpace( first + " " + strings.TrimSpace( street ) ) }
	}
	place.View = viewOf( place.Center , Box{ South: numbers[ 2 ] , North: numbers[ 3 ] , West: numbers[ 4 ] , East: numbers[ 5 ] } )
	ok = place.Center.Valid() && place.Name != ""
	return
}
