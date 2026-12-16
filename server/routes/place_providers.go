package routes

import (
	errors "errors"
	strings "strings"
	sync "sync"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	apidoc "flyovernotifier/server/apidoc"
	db "flyovernotifier/server/db"
	logs "flyovernotifier/server/logs"
	models "flyovernotifier/server/models"
	places "flyovernotifier/server/places"
	security "flyovernotifier/server/security"
)

// Who finds the places people search the map for (server/places). Each person
// picks one. The keys work like the aircraft sources' (source_keys.go): the
// person's own, else their instance's, else the server's.

// placeKey is the key a search uses, and whose.
type placeKey struct {
	key string
	// store and userID are where the key is kept, and its use is counted.
	store  *db.Store
	userID uint64
	from   string
}

// What a key is used for, each counted on its own row.
const (
	placeUseSearch  = ""
	placeUseSuggest = "-suggest"
	placeUseTiles   = "-tiles"
)

func placeRowName( provider *places.Provider , use string ) ( name string ) {
	name = models.PlaceRowPrefix + provider.Name + use
	return
}

// keyForPlaces is the nearest key one person has, from nobody when there is
// none.
func ( handlers *Handlers ) keyForPlaces( c fiber.Ctx , user_id uint64 , provider *places.Provider ) ( found placeKey , err error ) {
	found.from = keyFromNobody
	if provider.NeedsKey == false { return }
	control := handlers.Instances.Control()
	levels := []placeKey{ { store: handlers.store( c ) , from: keyFromInstance } , { store: control , from: keyFromServer } }
	if user_id != 0 { levels = append( []placeKey{ { store: handlers.store( c ) , userID: user_id , from: keyFromYou } } , levels... ) }
	for _ , level := range levels {
		record , get_err := models.GetSource( level.store , level.userID , placeRowName( provider , placeUseSearch ) )
		if get_err != nil {
			err = get_err
			return
		}
		if record.Key == "" { continue }
		if level.key , err = record.OpenKey( level.store ); err != nil { return }
		found = level
		return
	}
	return
}

// spendPlaces counts one use against the day's limit for the key, or refuses.
func ( handlers *Handlers ) spendPlaces( provider *places.Provider , key placeKey , use string , cost int ) ( err error ) {
	daily := provider.Daily
	switch {
	case use == placeUseTiles:
		daily = provider.DailyTiles
	case use == placeUseSuggest && provider.DailySuggest > 0:
		daily = provider.DailySuggest
	case use == placeUseSuggest:
		use = placeUseSearch
	}
	if daily == 0 || key.key == "" { return }
	ok , err := models.SpendSource( key.store , key.userID , placeRowName( provider , use ) , cost , daily , time.Now() )
	if err == nil && ok == false { err = refuse( fiber.StatusConflict , "today's requests to " + provider.Label + " are used up; they start again at midnight UTC" ) }
	return
}

// placeProvider is who the signed-in person searches with: their choice while
// it is on, else the default. nil when searching is off.
func ( handlers *Handlers ) placeProvider( c fiber.Ctx ) ( provider *places.Provider , err error ) {
	settings := handlers.cfg().Flyover
	prefs , err := models.GetFlyoverPrefs( handlers.store( c ) , security.UserFrom( c ).ID )
	if err != nil { return }
	provider = places.FindProvider( prefs.PlaceProvider )
	if provider == nil || provider.On( settings ) == false { provider = places.Default( settings ) }
	return
}

// tileMeter counts pieces of the map in batches: each count is a write to the
// database, and a screen is thirty pieces.
type tileMeter struct {
	lock sync.Mutex
	left map[ string ]int
	day  string
}

const tileBatch = 50

func ( meter *tileMeter ) take( holder string , spend func() error ) ( err error ) {
	meter.lock.Lock()
	defer meter.lock.Unlock()
	if today := time.Now().UTC().Format( time.DateOnly ); meter.day != today { meter.day , meter.left = today , map[ string ]int{} }
	if meter.left[ holder ] == 0 {
		if err = spend(); err != nil { return }
		meter.left[ holder ] = tileBatch
	}
	meter.left[ holder ]--
	return
}

type placeProviderRow struct {
	Name     string `json:"name"`
	Label    string `json:"label"`
	Website  string `json:"website"`
	Chosen   bool   `json:"chosen" jsonschema_description:"You search with this one. Always false in the admin and owner lists."`
	Enabled  bool   `json:"enabled" jsonschema_description:"False when the server's owner switched it off for everyone."`
	Suggests bool   `json:"suggests" jsonschema_description:"It suggests places while you type. The others answer only a finished search."`
	NeedsKey bool   `json:"needs_key"`
	KeySet   bool   `json:"key_set" jsonschema_description:"The key this list is about is saved: yours, your instance's in the admin list, or the server's in the owner's."`
	KeyFrom  string `json:"key_from" jsonschema:"enum=you,enum=instance,enum=server,enum=none" jsonschema_description:"Whose key is used: yours, else your instance's, else the server's."`
	// The rest is about the key in use, for your own list, or the one the
	// list is about.
	Used         int `json:"used" jsonschema_description:"Searches with the key this UTC day."`
	Daily        int `json:"daily" jsonschema_description:"The most of those in one UTC day. 0 for no limit of ours."`
	UsedSuggest  int `json:"used_suggest" jsonschema_description:"Suggestions asked for while typing, when they are counted on their own."`
	DailySuggest int `json:"daily_suggest"`
	UsedTiles    int `json:"used_tiles" jsonschema_description:"Pieces of the provider's own map, counted 50 at a time."`
	DailyTiles   int `json:"daily_tiles"`
}

func ( placeProviderRow ) APIName() ( name string ) { name = "PlaceProvider"; return }

type placeProvidersReply struct {
	Providers []placeProviderRow `json:"providers"`
}

// placeProviderRows is every provider as one person sees them, or the ones
// that take a key as that key's holder does when mine is false.
func ( handlers *Handlers ) placeProviderRows( c fiber.Ctx , mine bool , control bool ) ( reply *placeProvidersReply , err error ) {
	settings := handlers.cfg().Flyover
	reply = &placeProvidersReply{ Providers: []placeProviderRow{} }
	user_id := uint64( 0 )
	var chosen *places.Provider
	if mine {
		user_id = security.UserFrom( c ).ID
		if chosen , err = handlers.placeProvider( c ); err != nil { return }
	}
	for _ , provider := range places.Providers {
		if mine == false && provider.NeedsKey == false { continue }
		key := placeKey{ from: keyFromNobody }
		holder := placeKey{ store: handlers.store( c ) , userID: user_id }
		if control { holder.store = handlers.Instances.Control() }
		row := placeProviderRow{
			Name: provider.Name , Label: provider.Label , Website: provider.Website , Chosen: chosen != nil && provider == chosen,
			Enabled: provider.On( settings ) , Suggests: provider.Suggests( settings ) , NeedsKey: provider.NeedsKey,
			Daily: provider.Daily , DailySuggest: provider.DailySuggest , DailyTiles: provider.DailyTiles,
		}
		if provider.NeedsKey {
			record , get_err := models.GetSource( holder.store , holder.userID , placeRowName( provider , placeUseSearch ) )
			if get_err != nil {
				err = get_err
				return
			}
			row.KeySet = record.Key != ""
			if control {
				if row.KeySet { key = placeKey{ store: holder.store , from: keyFromServer } }
			} else if key , err = handlers.keyForPlaces( c , user_id , provider ); err != nil {
				return
			}
			if key.store != nil {
				for use , into := range map[ string ]*int{ placeUseSearch: &row.Used , placeUseSuggest: &row.UsedSuggest , placeUseTiles: &row.UsedTiles } {
					counted , count_err := models.GetSource( key.store , key.userID , placeRowName( provider , use ) )
					if count_err != nil {
						err = count_err
						return
					}
					*into = counted.UsedToday( time.Now() )
				}
			}
		}
		row.KeyFrom = key.from
		reply.Providers = append( reply.Providers , row )
	}
	return
}

// @route("GET /api/places/providers", summary="Who finds places for you",
//     tag="Flyovers",
//     description="Every service that can find an address for the map's search, which one you chose, and whose key it uses: yours, else your instance's, else the server's. A key itself is never shown.",
//     mcp="places_providers", read_only=True, errors=(404,),
// )
func ( handlers *Handlers ) listPlaceProviders( c fiber.Ctx , in *apidoc.None ) ( reply *placeProvidersReply , err error ) {
	if security.InControl( c ) {
		err = refuse( fiber.StatusNotFound , "not found" )
		return
	}
	reply , err = handlers.placeProviderRows( c , true , false )
	return
}

type choosePlaceProviderRequest struct {
	Name string `json:"name" jsonschema:"maxLength=40" jsonschema_description:"The provider's name, from GET /api/places/providers."`
}

// @route("POST /api/places/provider", summary="Choose who finds places for you",
//     tag="Flyovers", errors=(404,409),
//     description="Your map's search asks this service from now on. With google your map is Google's too, because its results may not be shown on another. One that needs a key is refused until there is one you can use.",
//     mcp="places_set_provider",
// )
func ( handlers *Handlers ) choosePlaceProvider( c fiber.Ctx , in *choosePlaceProviderRequest ) ( reply *okReply , err error ) {
	provider := places.FindProvider( in.Name )
	if security.InControl( c ) || provider == nil || provider.On( handlers.cfg().Flyover ) == false {
		err = refuse( fiber.StatusNotFound , "no such provider" )
		return
	}
	user_id := security.UserFrom( c ).ID
	key , err := handlers.keyForPlaces( c , user_id , provider )
	if err != nil { return }
	if provider.NeedsKey && key.key == "" {
		err = refuse( fiber.StatusConflict , provider.Label + " needs a key: add one first" )
		return
	}
	if err = models.SetPlaceProvider( handlers.store( c ) , user_id , provider.Name ); err != nil { return }
	handlers.zonesChanged( c )
	reply = &okReply{ Ok: true }
	return
}

type placeProviderPath struct {
	Name string `json:"name" path:"name" jsonschema_description:"The provider's name, as the list of providers gives it."`
}

type placeKeyRequest struct {
	placeProviderPath
	Key string `json:"key" jsonschema:"maxLength=512" jsonschema_description:"Stored encrypted and never shown again. Empty removes it." error:"a key is at most 512 characters, with no spaces or line breaks"`
}

func ( handlers *Handlers ) savePlaceKey( c fiber.Ctx , store *db.Store , user_id uint64 , whose string , in *placeKeyRequest ) ( reply *okReply , err error ) {
	provider := places.FindProvider( in.Name )
	if provider == nil || provider.NeedsKey == false {
		err = refuse( fiber.StatusNotFound , "no such provider" )
		return
	}
	set_err := models.SetSourceKey( store , user_id , placeRowName( provider , placeUseSearch ) , strings.Clone( in.Key ) )
	if errors.Is( set_err , models.ErrSourceKey ) {
		err = refuse( fiber.StatusBadRequest , set_err.Error() )
		return
	}
	if set_err != nil {
		err = set_err
		return
	}
	handlers.audit( c , logs.KindAdmin , "address search key set" , fiber.Map{ "provider": provider.Name , "for": whose , "removed": strings.TrimSpace( in.Key ) == "" } )
	reply = &okReply{ Ok: true }
	return
}

// @route("POST /api/places/providers/{name}/key", summary="Set your own key for an address search",
//     tag="Flyovers", errors=(404,),
//     description="Your searches use it instead of a shared one. It is stored encrypted and never shown again. An empty key removes it.",
//     mcp="places_set_key",
// )
func ( handlers *Handlers ) setMyPlaceKey( c fiber.Ctx , in *placeKeyRequest ) ( reply *okReply , err error ) {
	if security.InControl( c ) {
		err = refuse( fiber.StatusNotFound , "not found" )
		return
	}
	reply , err = handlers.savePlaceKey( c , handlers.store( c ) , security.UserFrom( c ).ID , keyFromYou , in )
	return
}

// @route("GET /api/admin/place-providers", summary="The instance's keys for address search",
//     tag="Flyovers", role=ADMIN, errors=(404,),
//     description="The address searches that take a key, and whether this instance has one for everyone in it. A key itself is never shown.",
//     mcp="admin_place_providers_list", read_only=True,
// )
func ( handlers *Handlers ) listInstancePlaceProviders( c fiber.Ctx , in *apidoc.None ) ( reply *placeProvidersReply , err error ) {
	if security.InControl( c ) {
		err = refuse( fiber.StatusNotFound , "not found" )
		return
	}
	reply , err = handlers.placeProviderRows( c , false , false )
	return
}

// @route("POST /api/admin/place-providers/{name}/key", summary="Set the instance's key for an address search",
//     tag="Flyovers", role=ADMIN, errors=(404,),
//     description="Used for everyone in this instance who has no key of their own, in place of the server's. It is stored encrypted and never shown again. An empty key removes it.",
//     mcp="admin_place_providers_set_key",
// )
func ( handlers *Handlers ) setInstancePlaceKey( c fiber.Ctx , in *placeKeyRequest ) ( reply *okReply , err error ) {
	if security.InControl( c ) {
		err = refuse( fiber.StatusNotFound , "not found" )
		return
	}
	reply , err = handlers.savePlaceKey( c , handlers.store( c ) , 0 , keyFromInstance , in )
	return
}

// @route("GET /api/owner/place-providers", summary="The server's keys for address search", tag="Owner", role=OWNER)
func ( handlers *Handlers ) listServerPlaceProviders( c fiber.Ctx , in *apidoc.None ) ( reply *placeProvidersReply , err error ) {
	reply , err = handlers.placeProviderRows( c , false , true )
	return
}

// @route("POST /api/owner/place-providers/{name}/key", summary="Set the server's key for an address search",
//     tag="Owner", role=OWNER, errors=(404,),
// )
func ( handlers *Handlers ) setServerPlaceKey( c fiber.Ctx , in *placeKeyRequest ) ( reply *okReply , err error ) {
	reply , err = handlers.savePlaceKey( c , handlers.Instances.Control() , 0 , keyFromServer , in )
	return
}
