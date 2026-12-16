package places

import (
	bytes "bytes"
	json "encoding/json"
	http "net/http"
	url "net/url"
	strings "strings"

	geo "flyovernotifier/server/geo"
)

// Suggestions are from Places Autocomplete (New), and may not be kept. The
// place itself is always from the Geocoding API, whose results may be.

const suggestFields = "suggestions.placePrediction.placeId,suggestions.placePrediction.text.text,suggestions.placePrediction.structuredFormat.mainText.text"

type googleText struct {
	Text string `json:"text"`
}

func suggestGoogle( finder *Finder , base string , question Question ) ( places []Place , err error ) {
	body , _ := json.Marshal( map[ string ]string{ "input": question.Query , "languageCode": firstLanguage( question.Language ) } )
	request , request_err := http.NewRequest( http.MethodPost , strings.TrimRight( base , "/" ) + "/places:autocomplete" , bytes.NewReader( body ) )
	if request_err != nil {
		err = ErrNoAnswer
		return
	}
	request.Header.Set( "Content-Type" , "application/json" )
	request.Header.Set( "X-Goog-Api-Key" , question.Key )
	request.Header.Set( "X-Goog-FieldMask" , suggestFields )
	answered := struct {
		Suggestions []struct {
			Place struct {
				ID     string     `json:"placeId"`
				Text   googleText `json:"text"`
				Format struct {
					Main googleText `json:"mainText"`
				} `json:"structuredFormat"`
			} `json:"placePrediction"`
		} `json:"suggestions"`
	}{}
	if err = finder.fetch( request , question.Language , &answered ); err != nil { return }
	places = []Place{}
	for _ , each := range answered.Suggestions {
		if each.Place.ID == "" || each.Place.Text.Text == "" || len( places ) == placesMost { continue }
		name := each.Place.Format.Main.Text
		if name == "" { name = each.Place.Text.Text }
		places = append( places , Place{ ID: each.Place.ID , Name: name , Label: each.Place.Text.Text } )
	}
	return
}

// geocodeGoogle finds what was typed, or the place a suggestion names. Google
// answers 200 to a key it refuses, and says so in status.
func geocodeGoogle( finder *Finder , base string , question Question ) ( places []Place , err error ) {
	type corner struct {
		Lat float64 `json:"lat"`
		Lng float64 `json:"lng"`
	}
	answered := struct {
		Status  string `json:"status"`
		Results []struct {
			Address  string `json:"formatted_address"`
			Geometry struct {
				Location corner `json:"location"`
				Viewport struct {
					Northeast corner `json:"northeast"`
					Southwest corner `json:"southwest"`
				} `json:"viewport"`
			} `json:"geometry"`
		} `json:"results"`
	}{}
	wanted := url.Values{ "key": { question.Key } , "language": { firstLanguage( question.Language ) } }
	if question.ID != "" {
		wanted.Set( "place_id" , question.ID )
	} else {
		wanted.Set( "address" , question.Query )
	}
	if err = finder.get( strings.TrimRight( base , "/" ) , wanted , question.Language , &answered ); err != nil { return }
	switch answered.Status {
	case "OK" , "ZERO_RESULTS":
	case "REQUEST_DENIED":
		err = ErrKeyRefused
	case "OVER_QUERY_LIMIT" , "OVER_DAILY_LIMIT":
		err = ErrBusy
	default:
		err = ErrNoAnswer
	}
	if err != nil { return }
	places = []Place{}
	for _ , each := range answered.Results {
		if len( places ) == placesMost { break }
		place := Place{ Label: each.Address , Center: geo.Point{ Lat: each.Geometry.Location.Lat , Lon: each.Geometry.Location.Lng } }
		place.Name , _ , _ = strings.Cut( each.Address , "," )
		if place.Name == "" || place.Center.Valid() == false { continue }
		low , high := each.Geometry.Viewport.Southwest , each.Geometry.Viewport.Northeast
		place.View = around( place.Center , "" )
		if high.Lat > low.Lat {
			// One that crosses the 180th meridian ends west of where it starts.
			if high.Lng < low.Lng { high.Lng += 360 }
			if place.Center.Lon < low.Lng { low.Lng , high.Lng = low.Lng - 360 , high.Lng - 360 }
			place.View = viewOf( place.Center , Box{ South: low.Lat , North: high.Lat , West: low.Lng , East: high.Lng } )
		}
		places = append( places , place )
	}
	return
}
