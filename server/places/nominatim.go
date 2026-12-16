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

func askNominatim( finder *Finder , base string , question Question ) ( places []Place , err error ) {
	matches := []match{}
	wanted := url.Values{ "q": { question.Query } , "format": { "jsonv2" } , "limit": { strconv.Itoa( placesMost ) } }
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
	// A street address has no name of its own.
	if place.Name == "" { place.Name , _ , _ = strings.Cut( found.Label , "," ) }
	place.View = viewOf( place.Center , Box{ South: numbers[ 2 ] , North: numbers[ 3 ] , West: numbers[ 4 ] , East: numbers[ 5 ] } )
	ok = place.Center.Valid() && place.Name != ""
	return
}
