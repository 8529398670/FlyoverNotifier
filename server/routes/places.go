package routes

import (
	strings "strings"

	fiber "github.com/gofiber/fiber/v3"

	geo "flyovernotifier/server/geo"
	places "flyovernotifier/server/places"
)

type placeSearchRequest struct {
	Query string `json:"query" jsonschema:"minLength=1,maxLength=200" jsonschema_description:"A country, city, address or landmark." error:"type 1-200 characters to search for"`
}

type placeRow struct {
	Name   string     `json:"name"`
	Label  string     `json:"label" jsonschema_description:"The full name, with the region and country it is in."`
	Center geo.Point  `json:"center"`
	View   places.Box `json:"view" jsonschema_description:"The part of the map that shows it, in degrees. East can be past 180, or west below -180."`
}

func ( placeRow ) APIName() ( name string ) { name = "Place"; return }

type placesReply struct {
	Places []placeRow `json:"places" jsonschema_description:"Up to 5, best match first."`
}

// searchPlaces is a POST so that what someone looks for is in no address, and
// so in no log.
//
// @route("POST /api/places/search", summary="Find a place by name",
//     tag="Flyovers", errors=(404,),
//     description="Where a country, city or address is, for a map's center or a zone. Asks the service in flyover.places_url, at most once a second.",
//     mcp="places_search", read_only=True,
// )
func ( handlers *Handlers ) searchPlaces( c fiber.Ctx , in *placeSearchRequest ) ( reply *placesReply , err error ) {
	address := handlers.cfg().Flyover.PlacesURL
	if address == "" {
		err = refuse( fiber.StatusNotFound , "searching for places is switched off" )
		return
	}
	if strings.TrimSpace( in.Query ) == "" {
		err = refuse( fiber.StatusBadRequest , "type 1-200 characters to search for" )
		return
	}
	language := strings.Clone( c.Get( fiber.HeaderAcceptLanguage ) )
	if len( language ) > 200 { language = "" }
	found , find_err := handlers.Places.Find( address , in.Query , language )
	if find_err != nil {
		err = refuse( fiber.StatusNotFound , "the place search is not answering, try again in a moment" )
		return
	}
	reply = &placesReply{ Places: []placeRow{} }
	for _ , each := range found { reply.Places = append( reply.Places , placeRow{ Name: each.Name , Label: each.Label , Center: each.Center , View: each.View } ) }
	return
}
