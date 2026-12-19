package places

import (
	math "math"
	url "net/url"
	strconv "strconv"
	strings "strings"

	geo "flyovernotifier/server/geo"
)

// photonFeature is one result, as GeoJSON: https://github.com/komoot/photon
type photonFeature struct {
	Geometry struct {
		Coordinates []float64 `json:"coordinates"`
	} `json:"geometry"`
	Properties struct {
		Name        string    `json:"name"`
		HouseNumber string    `json:"housenumber"`
		Street      string    `json:"street"`
		District    string    `json:"district"`
		City        string    `json:"city"`
		County      string    `json:"county"`
		State       string    `json:"state"`
		Country     string    `json:"country"`
		Type        string    `json:"type"`
		Extent      []float64 `json:"extent"`
	} `json:"properties"`
}

// How much being near counts. Photon's own choice, or a smaller zoom, puts
// Paris, Kentucky before Paris, France.
const (
	nearZoom  = "11"
	nearScale = "0.5"
)

func askPhoton( finder *Finder , base string , question Question ) ( places []Place , err error ) {
	answered := struct{ Features []photonFeature `json:"features"` }{}
	// More than are shown: some differ only in what is not.
	wanted := url.Values{ "q": { question.Query } , "limit": { strconv.Itoa( placesMost * 2 ) } }
	if question.Near != nil {
		wanted.Set( "lat" , degrees( question.Near.Lat ) )
		wanted.Set( "lon" , degrees( question.Near.Lon ) )
		wanted.Set( "zoom" , nearZoom )
		wanted.Set( "location_bias_scale" , nearScale )
	}
	if err = finder.get( strings.TrimRight( base , "/" ) + "/api" , wanted , question.Language , &answered ); err != nil { return }
	places = []Place{}
	seen := map[ string ]bool{}
	for _ , each := range answered.Features {
		place , ok := each.place()
		if ok == false || seen[ place.Label ] || len( places ) == placesMost { continue }
		seen[ place.Label ] = true
		places = append( places , place )
	}
	return
}

func ( found photonFeature ) place() ( place Place , ok bool ) {
	if len( found.Geometry.Coordinates ) != 2 { return }
	from := found.Properties
	street := strings.TrimSpace( from.HouseNumber + " " + from.Street )
	if from.Street == "" { street = "" }
	parts := []string{}
	for _ , part := range []string{ from.Name , street , from.District , from.City , from.County , from.State , from.Country } {
		if part != "" && ( len( parts ) == 0 || parts[ len( parts ) - 1 ] != part ) { parts = append( parts , part ) }
	}
	if len( parts ) == 0 { return }
	place = Place{ Name: parts[ 0 ] , Label: strings.Join( parts , ", " ) , Center: geo.Point{ Lat: found.Geometry.Coordinates[ 1 ] , Lon: found.Geometry.Coordinates[ 0 ] } }
	place.View = around( place.Center , from.Type )
	// Two corners, longitude first. Which corner comes first is not
	// documented.
	if box := from.Extent; len( box ) == 4 {
		place.View = viewOf( place.Center , Box{ South: math.Min( box[ 1 ] , box[ 3 ] ) , North: math.Max( box[ 1 ] , box[ 3 ] ) , West: math.Min( box[ 0 ] , box[ 2 ] ) , East: math.Max( box[ 0 ] , box[ 2 ] ) } )
	}
	ok = place.Center.Valid()
	return
}
