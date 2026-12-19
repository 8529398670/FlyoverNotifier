package routes

import (
	errors "errors"
	strings "strings"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	apidoc "flyovernotifier/server/apidoc"
	geo "flyovernotifier/server/geo"
	models "flyovernotifier/server/models"
	places "flyovernotifier/server/places"
	security "flyovernotifier/server/security"
)

// The map's search. Everything that says what someone looks for is a POST's
// body, so that it is in no address, and so in no log.

type placeSearchRequest struct {
	Query string `json:"query" jsonschema:"minLength=1,maxLength=200" jsonschema_description:"A country, city, address or landmark." error:"type 1-200 characters to search for"`
	Near  *geo.Point `json:"near,omitempty" jsonschema_description:"Where to prefer places around, such as the middle of the map. It is rounded to about 10 km before a service is told, and Google is not told."`
}

type placeRow struct {
	Name   string          `json:"name"`
	Label  string          `json:"label" jsonschema_description:"The full name, with the region and country it is in."`
	Center geo.Point       `json:"center"`
	View   models.PlaceBox `json:"view" jsonschema_description:"The part of the map that shows it, in degrees. East can be past 180, or west below -180."`
}

func ( placeRow ) APIName() ( name string ) { name = "Place"; return }

type placesReply struct {
	Places []placeRow `json:"places" jsonschema_description:"Up to 5, best match first."`
	Past   bool       `json:"past" jsonschema_description:"You searched for this before, and nobody was asked again."`
}

// suggestionRow is a place, or only the names of one with an id to look it up
// with.
type suggestionRow struct {
	ID     string           `json:"id,omitempty" jsonschema_description:"Send it to POST /api/places/resolve to learn where this is. Empty when center says it."`
	Name   string           `json:"name"`
	Label  string           `json:"label"`
	Center *geo.Point       `json:"center,omitempty"`
	View   *models.PlaceBox `json:"view,omitempty"`
}

func ( suggestionRow ) APIName() ( name string ) { name = "PlaceSuggestion"; return }

type suggestionsReply struct {
	Places []suggestionRow `json:"places" jsonschema_description:"Up to 5, best match first."`
}

func foundPlace( place places.Place ) ( found models.FoundPlace ) {
	found = models.FoundPlace{ Name: place.Name , Label: place.Label , Center: place.Center , View: models.PlaceBox( place.View ) }
	return
}

// placeRefusal answers the ways a provider can fail. Nothing says more than
// that: the cause is about a key or an address with the search in it.
func placeRefusal( provider *places.Provider , cause error ) ( err error ) {
	switch {
	case errors.Is( cause , places.ErrKeyRefused ):
		err = refuse( fiber.StatusConflict , provider.Label + " refused the key: check it under Address search" )
	case errors.Is( cause , places.ErrNoAnswer ) , errors.Is( cause , places.ErrBusy ):
		err = refuse( fiber.StatusNotFound , "the place search is not answering, try again in a moment" )
	default:
		err = cause
	}
	return
}

// askPlaces is who to ask, and the question with the key to ask it with.
func ( handlers *Handlers ) askPlaces( c fiber.Ctx , in *placeSearchRequest ) ( provider *places.Provider , key placeKey , question places.Question , err error ) {
	if security.InControl( c ) == false { provider , err = handlers.placeProvider( c ) }
	if err != nil { return }
	if provider == nil {
		err = refuse( fiber.StatusNotFound , "searching for places is switched off" )
		return
	}
	if key , err = handlers.keyForPlaces( c , security.UserFrom( c ).ID , provider ); err != nil { return }
	if provider.NeedsKey && key.key == "" {
		err = refuse( fiber.StatusConflict , provider.Label + " needs a key: add one, or choose another, under Address search" )
		return
	}
	question = places.Question{ Query: strings.Clone( in.Query ) , Language: handlers.placeLanguage( c ) , Key: key.key }
	if in.Near != nil {
		if in.Near.Valid() == false {
			err = refuse( fiber.StatusBadRequest , "near is not a place on the map" )
			return
		}
		rounded := places.RoundNear( *in.Near )
		question.Near = &rounded
	}
	return
}

func ( handlers *Handlers ) placeLanguage( c fiber.Ctx ) ( language string ) {
	language = strings.Clone( c.Get( fiber.HeaderAcceptLanguage ) )
	if len( language ) > 200 { language = "" }
	return
}

func placeExpiry( provider *places.Provider ) ( expires time.Time ) {
	if provider.Keep > 0 { expires = time.Now().UTC().Add( provider.Keep ) }
	return
}

// @route("POST /api/places/search", summary="Find a place by name",
//     tag="Flyovers", errors=(404,409),
//     description="Where a country, city or address is, for a zone. Asks the service you chose (GET /api/places/providers), unless you searched for the same before, around the same place: then its answer from that time is given.",
//     mcp="places_search", read_only=True,
// )
func ( handlers *Handlers ) searchPlaces( c fiber.Ctx , in *placeSearchRequest ) ( reply *placesReply , err error ) {
	provider , key , question , err := handlers.askPlaces( c , in )
	if err != nil { return }
	if strings.TrimSpace( question.Query ) == "" {
		err = refuse( fiber.StatusBadRequest , "type 1-200 characters to search for" )
		return
	}
	user_id := security.UserFrom( c ).ID
	remembered := models.PlaceSearch{ Provider: provider.Name , Query: question.Query , Around: question.Around( provider ) , ExpiresAt: placeExpiry( provider ) }
	past , err := models.FindPlaceSearch( handlers.store( c ) , user_id , provider.Name , question.Query , remembered.Around )
	if err != nil { return }
	if past != nil {
		// Used again, and no younger: it is forgotten when it would have been.
		remembered.Places , remembered.ExpiresAt = past.Places , past.ExpiresAt
	} else {
		if handlers.Places.Held( handlers.cfg().Flyover , provider , false , question ) == false {
			if err = handlers.spendPlaces( provider , key , placeUseSearch , 1 ); err != nil { return }
		}
		found , find_err := handlers.Places.Search( handlers.cfg().Flyover , provider , question )
		if find_err != nil {
			err = placeRefusal( provider , find_err )
			return
		}
		for _ , each := range found { remembered.Places = append( remembered.Places , foundPlace( each ) ) }
	}
	if err = models.RememberPlaceSearch( handlers.store( c ) , user_id , remembered ); err != nil { return }
	reply = &placesReply{ Places: []placeRow{} , Past: past != nil }
	for _ , each := range remembered.Places { reply.Places = append( reply.Places , placeRow( each ) ) }
	return
}

// @route("POST /api/places/suggest", summary="Suggest places while someone types",
//     tag="Flyovers", errors=(404,409),
//     description="Like a search, for a query that is not finished. Empty when the service you chose does not allow that, as Nominatim does not. Nothing is remembered until one is picked (POST /api/places/resolve).",
//     mcp="places_suggest", read_only=True,
// )
func ( handlers *Handlers ) suggestPlaces( c fiber.Ctx , in *placeSearchRequest ) ( reply *suggestionsReply , err error ) {
	provider , key , question , err := handlers.askPlaces( c , in )
	if err != nil { return }
	reply = &suggestionsReply{ Places: []suggestionRow{} }
	if provider.Suggests( handlers.cfg().Flyover ) == false || strings.TrimSpace( question.Query ) == "" { return }
	if handlers.Places.Held( handlers.cfg().Flyover , provider , true , question ) == false {
		if err = handlers.spendPlaces( provider , key , placeUseSuggest , 1 ); err != nil { return }
	}
	found , find_err := handlers.Places.Suggest( handlers.cfg().Flyover , provider , question )
	if find_err != nil {
		err = placeRefusal( provider , find_err )
		return
	}
	for _ , each := range found {
		row := suggestionRow{ ID: each.ID , Name: each.Name , Label: each.Label }
		if each.ID == "" {
			place := foundPlace( each )
			row.Center , row.View = &place.Center , &place.View
		}
		reply.Places = append( reply.Places , row )
	}
	return
}

type resolvePlaceRequest struct {
	placeSearchRequest
	ID    string    `json:"id,omitempty" jsonschema:"maxLength=400" jsonschema_description:"The suggestion's id, when it had one."`
	Place *placeRow `json:"place,omitempty" jsonschema_description:"The suggestion itself, when it said where it is."`
}

// resolvePlace is the one time a suggestion is remembered: it was picked.
//
// @route("POST /api/places/resolve", summary="Pick a suggested place",
//     tag="Flyovers", errors=(404,409),
//     description="Answers where a suggestion is, and remembers it with your past searches. query is what was typed. Send the suggestion's id, or the suggestion as place when it had none.",
//     mcp="places_resolve",
// )
func ( handlers *Handlers ) resolvePlace( c fiber.Ctx , in *resolvePlaceRequest ) ( reply *placeRow , err error ) {
	provider , key , question , err := handlers.askPlaces( c , &in.placeSearchRequest )
	if err != nil { return }
	var found models.FoundPlace
	switch {
	case in.ID != "":
		question.ID = strings.Clone( in.ID )
		if err = handlers.spendPlaces( provider , key , placeUseSearch , 1 ); err != nil { return }
		place , resolve_err := handlers.Places.Resolve( handlers.cfg().Flyover , provider , question )
		if resolve_err != nil {
			err = placeRefusal( provider , resolve_err )
			return
		}
		found = foundPlace( place )
	// What a private provider found only ever comes from it.
	case in.Place != nil && provider.Private == false:
		found = models.FoundPlace( *in.Place )
		view := found.View
		if found.Center.Valid() == false || found.Name == "" || found.Label == "" || len( found.Name ) > models.PlaceTextMax || len( found.Label ) > models.PlaceTextMax ||
			( view.South < view.North && view.West < view.East && view.South >= -90 && view.North <= 90 && view.West >= -540 && view.East <= 540 ) == false {
			err = refuse( fiber.StatusBadRequest , "that is not a place" )
			return
		}
		found.Name , found.Label = strings.Clone( found.Name ) , strings.Clone( found.Label )
	default:
		err = refuse( fiber.StatusBadRequest , "send the suggestion's id, or the suggestion" )
		return
	}
	search := models.PlaceSearch{ Provider: provider.Name , Query: question.Query , Places: []models.FoundPlace{ found } , Picked: true , ExpiresAt: placeExpiry( provider ) }
	if err = models.RememberPlaceSearch( handlers.store( c ) , security.UserFrom( c ).ID , search ); err != nil { return }
	row := placeRow( found )
	reply = &row
	return
}

type pastSearchRow struct {
	Query  string     `json:"query"`
	Places []placeRow `json:"places"`
	UsedAt time.Time  `json:"used_at"`
}

func ( pastSearchRow ) APIName() ( name string ) { name = "PastSearch"; return }

type pastSearchesReply struct {
	Searches []pastSearchRow `json:"searches" jsonschema_description:"The last used first, at most 200."`
}

// @route("GET /api/places/history", summary="Your past searches",
//     tag="Flyovers",
//     description="What you searched the map for with the service you use now, and what was found. Nobody else can see them, not even through a view link.",
//     mcp="places_history", read_only=True,
// )
func ( handlers *Handlers ) listPastSearches( c fiber.Ctx , in *apidoc.None ) ( reply *pastSearchesReply , err error ) {
	reply = &pastSearchesReply{ Searches: []pastSearchRow{} }
	if security.InControl( c ) || security.ActorFrom( c ).Viewing() { return }
	provider , err := handlers.placeProvider( c )
	if err != nil || provider == nil { return }
	searches , err := models.PlaceSearches( handlers.store( c ) , security.UserFrom( c ).ID , provider.Name )
	if err != nil { return }
	for _ , each := range searches {
		row := pastSearchRow{ Query: each.Query , Places: []placeRow{} , UsedAt: each.UsedAt }
		for _ , place := range each.Places { row.Places = append( row.Places , placeRow( place ) ) }
		reply.Searches = append( reply.Searches , row )
	}
	return
}

// @route("POST /api/places/history/clear", summary="Forget your past searches",
//     tag="Flyovers",
//     description="All of them, with every service. They cannot be put back.",
//     mcp="places_history_clear", destructive=True,
// )
func ( handlers *Handlers ) clearPastSearches( c fiber.Ctx , in *apidoc.None ) ( reply *okReply , err error ) {
	if err = models.ClearPlaceSearches( handlers.store( c ) , security.UserFrom( c ).ID ); err != nil { return }
	handlers.zonesChanged( c )
	reply = &okReply{ Ok: true }
	return
}
