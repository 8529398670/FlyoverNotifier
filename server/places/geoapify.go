package places

import (
	url "net/url"
	strconv "strconv"
	strings "strings"

	geo "flyovernotifier/server/geo"
)

// geoapifyResult is one result of format=json:
// https://apidocs.geoapify.com/docs/geocoding/address-autocomplete/
type geoapifyResult struct {
	Name      string  `json:"name"`
	First     string  `json:"address_line1"`
	Formatted string  `json:"formatted"`
	Lat       float64 `json:"lat"`
	Lon       float64 `json:"lon"`
	Type      string  `json:"result_type"`
	// Box is sent but not documented.
	Box *struct {
		West  float64 `json:"lon1"`
		South float64 `json:"lat1"`
		East  float64 `json:"lon2"`
		North float64 `json:"lat2"`
	} `json:"bbox"`
}

func askGeoapify( path string ) ( ask asker ) {
	ask = func( finder *Finder , base string , question Question ) ( places []Place , err error ) {
		answered := struct{ Results []geoapifyResult `json:"results"` }{}
		language , _ , _ := strings.Cut( firstLanguage( question.Language ) , "-" )
		wanted := url.Values{ "text": { question.Query } , "format": { "json" } , "limit": { strconv.Itoa( placesMost ) } , "lang": { language } , "apiKey": { question.Key } }
		if question.Near != nil { wanted.Set( "bias" , "proximity:" + degrees( question.Near.Lon ) + "," + degrees( question.Near.Lat ) ) }
		if err = finder.get( strings.TrimRight( base , "/" ) + path , wanted , question.Language , &answered ); err != nil { return }
		places = []Place{}
		for _ , each := range answered.Results {
			place := Place{ Name: each.Name , Label: each.Formatted , Center: geo.Point{ Lat: each.Lat , Lon: each.Lon } }
			if place.Name == "" { place.Name = each.First }
			if place.Name == "" { place.Name , _ , _ = strings.Cut( each.Formatted , "," ) }
			if place.Name == "" || place.Center.Valid() == false { continue }
			place.View = around( place.Center , each.Type )
			if box := each.Box; box != nil && box.North > box.South && box.East > box.West { place.View = viewOf( place.Center , Box{ South: box.South , North: box.North , West: box.West , East: box.East } ) }
			places = append( places , place )
		}
		return
	}
	return
}
