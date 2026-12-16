package routes

import (
	errors "errors"
	strconv "strconv"
	strings "strings"

	fiber "github.com/gofiber/fiber/v3"

	places "flyovernotifier/server/places"
	security "flyovernotifier/server/security"
)

// Google's map, for the people who search with Google (server/places,
// google_tiles.go). Only they may ask: every piece is counted on a key.

func ( handlers *Handlers ) googleMap( c fiber.Ctx ) ( key placeKey , provider *places.Provider , err error ) {
	if security.InControl( c ) == false { provider , err = handlers.placeProvider( c ) }
	if err != nil { return }
	if provider == nil || provider.Name != places.Google {
		err = refuse( fiber.StatusNotFound , "not found" )
		return
	}
	key , err = handlers.keyForPlaces( c , security.UserFrom( c ).ID , provider )
	if err == nil && key.key == "" { err = refuse( fiber.StatusConflict , "Google needs a key: add one, or choose another, under Address search" ) }
	return
}

func tileRefusal( provider *places.Provider , cause error ) ( err error ) {
	err = placeRefusal( provider , cause )
	if errors.Is( cause , places.ErrNoTile ) { err = refuse( fiber.StatusNotFound , cause.Error() ) }
	return
}

type mapTileRequest struct {
	Zoom int `json:"zoom" path:"zoom" jsonschema:"minimum=0,maximum=22"`
	X    int `json:"x" path:"x" jsonschema:"minimum=0"`
	Y    int `json:"y" path:"y" jsonschema:"minimum=0"`
}

// @route("GET /api/map-tiles/google/{zoom}/{x}/{y}", summary="A piece of Google's map",
//     tag="Flyovers", access=SESSION_ONLY, reply_type="image/png", errors=(404,409),
//     description="For someone who searches with Google. Fetched from Google with the key in use and not kept here.",
//     reply_description="The picture",
// )
func ( handlers *Handlers ) googleTile( c fiber.Ctx , in *mapTileRequest ) ( err error ) {
	key , provider , err := handlers.googleMap( c )
	if err != nil { return }
	if places.ValidTile( in.Zoom , in.X , in.Y ) == false {
		err = refuse( fiber.StatusNotFound , places.ErrNoTile.Error() )
		return
	}
	holder := key.store.Scope() + "/" + strconv.FormatUint( key.userID , 10 )
	if err = handlers.tileMeter.take( holder , func() error { return handlers.spendPlaces( provider , key , placeUseTiles , tileBatch ) } ); err != nil { return }
	tile , tile_err := handlers.Tiles.Get( handlers.cfg().Flyover.GoogleTilesURL , key.key , handlers.placeLanguage( c ) , in.Zoom , in.X , in.Y )
	if tile_err != nil {
		err = tileRefusal( provider , tile_err )
		return
	}
	c.Set( fiber.HeaderContentType , tile.ContentType )
	// As Google says, but only in this person's browser.
	if control := browserOnly( tile.CacheControl ); control != "" { c.Set( fiber.HeaderCacheControl , control ) }
	err = c.Send( tile.Body )
	return
}

type mapCreditRequest struct {
	Zoom  int     `json:"zoom" query:"zoom" jsonschema:"minimum=0,maximum=22"`
	South float64 `json:"south" query:"south" jsonschema:"minimum=-90,maximum=90"`
	North float64 `json:"north" query:"north" jsonschema:"minimum=-90,maximum=90"`
	West  float64 `json:"west" query:"west" jsonschema:"minimum=-180,maximum=180"`
	East  float64 `json:"east" query:"east" jsonschema:"minimum=-180,maximum=180"`
}

type mapCreditReply struct {
	Copyright string `json:"copyright"`
}

// @route("GET /api/map-tiles/google/attribution", summary="Whose data Google's map shows",
//     tag="Flyovers", access=SESSION_ONLY, errors=(404,409),
//     description="The text Google wants beside its map for the part in view.",
// )
func ( handlers *Handlers ) googleMapCredit( c fiber.Ctx , in *mapCreditRequest ) ( reply *mapCreditReply , err error ) {
	key , provider , err := handlers.googleMap( c )
	if err != nil { return }
	text , credit_err := handlers.Tiles.Copyright( handlers.cfg().Flyover.GoogleTilesURL , key.key , handlers.placeLanguage( c ) , in.Zoom , places.Box{ South: in.South , North: in.North , West: in.West , East: in.East } )
	if credit_err != nil {
		err = tileRefusal( provider , credit_err )
		return
	}
	reply = &mapCreditReply{ Copyright: text }
	return
}

// browserOnly is a Cache-Control with what would let a proxy between here and
// the browser keep the answer taken out. "" leaves it uncacheable.
func browserOnly( header string ) ( control string ) {
	kept := []string{ "private" }
	for _ , part := range strings.Split( header , "," ) {
		part = strings.ToLower( strings.TrimSpace( part ) )
		switch {
		case part == "no-store":
			return
		case strings.HasPrefix( part , "max-age=" ) , strings.HasPrefix( part , "stale-while-revalidate=" ) , part == "must-revalidate" , part == "no-cache":
			kept = append( kept , part )
		}
	}
	if len( kept ) > 1 { control = strings.Join( kept , ", " ) }
	return
}
