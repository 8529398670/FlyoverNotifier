package routes

import (
	sha256 "crypto/sha256"
	hex "encoding/hex"
	json "encoding/json"
	errors "errors"
	slices "slices"
	strconv "strconv"
	sync "sync"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	db "flyovernotifier/server/db"
	flyover "flyovernotifier/server/flyover"
	geo "flyovernotifier/server/geo"
	instances "flyovernotifier/server/instances"
	models "flyovernotifier/server/models"
	security "flyovernotifier/server/security"
)

// What a visitor sees of someone's saved map, at the address its owner gave
// out. It is read-only, and its replies are types of their own, filled in
// field by field: a field added to a zone or an aircraft later is not shown
// here until someone adds it here.
//
// Never shown: whose map it is, how and when its owner is alerted, whether a
// zone is on, what a plane alert looks for, and any zone that follows its
// owner, which would say where they are.

// sharedLookFor is how long one answer about the aircraft on a shared map
// serves everybody watching it.
const sharedLookFor = 5 * time.Second

type sharedMapPath struct {
	Ending string `json:"ending" path:"ending" jsonschema:"maxLength=40" jsonschema_description:"The end of the map's address."`
}

type sharedZoneRow struct {
	ID      string      `json:"id" jsonschema_description:"Its place in this list, and nothing else."`
	Name    string      `json:"name"`
	Shape   string      `json:"shape" jsonschema:"enum=circle,enum=polygon"`
	Center  geo.Point   `json:"center"`
	RadiusM float64     `json:"radius_m"`
	Points  []geo.Point `json:"points"`
}

func ( sharedZoneRow ) APIName() ( name string ) { name = "SharedZone"; return }

type sharedMapReply struct {
	Name     string          `json:"name"`
	View     models.MapView  `json:"view"`
	Zones    []sharedZoneRow `json:"zones"`
	Airports []airportRow    `json:"airports"`
	Version  string          `json:"version" jsonschema_description:"Changes when anything above does. GET /api/shared-maps/{ending}/aircraft has it too."`
}

type sharedPassRow struct {
	ZoneID          string  `json:"zone_id"`
	ZoneName        string  `json:"zone_name"`
	StartsInSeconds int     `json:"starts_in_seconds"`
	PassInSeconds   int     `json:"pass_in_seconds"`
	DistanceM       float64 `json:"distance_m"`
	AltitudeFt      float64 `json:"altitude_ft"`
	Overhead        bool    `json:"overhead"`
}

func ( sharedPassRow ) APIName() ( name string ) { name = "SharedPass"; return }

type sharedCrossingRow struct {
	geo.Point
	ZoneID     string  `json:"zone_id"`
	ZoneName   string  `json:"zone_name"`
	InSeconds  int     `json:"in_seconds"`
	AltitudeFt float64 `json:"altitude_ft"`
	Entering   bool    `json:"entering"`
}

func ( sharedCrossingRow ) APIName() ( name string ) { name = "SharedCrossing"; return }

type sharedAircraftRow struct {
	Hex          string              `json:"hex"`
	Name         string              `json:"name"`
	Registration string              `json:"registration"`
	Type         string              `json:"type"`
	Description  string              `json:"description"`
	Kind         string              `json:"kind"`
	Icon         string              `json:"icon"`
	Military     bool                `json:"military"`
	Lat          float64             `json:"lat"`
	Lon          float64             `json:"lon"`
	AltitudeFt   *float64            `json:"altitude_ft"`
	OnGround     bool                `json:"on_ground"`
	SpeedKt      float64             `json:"speed_kt"`
	TrackDeg     float64             `json:"track_deg"`
	RateFpm      float64             `json:"rate_fpm"`
	AgeSeconds   int                 `json:"age_seconds"`
	Passes       []sharedPassRow     `json:"passes" jsonschema_description:"The map's zones it is predicted to pass."`
	Path         []geo.Point         `json:"path"`
	Crossings    []sharedCrossingRow `json:"crossings"`
	Chosen       bool                `json:"chosen" jsonschema_description:"True for one the map picks out."`
}

func ( sharedAircraftRow ) APIName() ( name string ) { name = "SharedAircraft"; return }

type sharedAircraftReply struct {
	Aircraft []sharedAircraftRow `json:"aircraft"`
	Complete bool                `json:"complete"`
	Looking  bool                `json:"looking"`
	Credits  []creditRow         `json:"credits"`
	Working  bool                `json:"working"`
	Version  string              `json:"version"`
}

// openedMap is a saved map someone may see, and its owner's database, which
// the caller gives back with release.
type openedMap struct {
	scope   string
	store   *db.Store
	saved   *models.SavedMap
	release func()
}

func noSuchMap() ( err error ) { err = refuse( fiber.StatusNotFound , "no such map" ); return }

// openShared finds the map at an ending for whoever asks. A map that is not
// there, or not for them, answers the same.
func ( handlers *Handlers ) openShared( c fiber.Ctx , ending string ) ( opened *openedMap , err error ) {
	scope , map_id , err := models.MapAt( handlers.Instances.Control() , ending )
	if err != nil { return }
	if map_id == "" {
		err = noSuchMap()
		return
	}
	store , release , open_err := handlers.Instances.Acquire( scope )
	defer func() { if opened == nil { release() } }()
	if open_err != nil {
		err = open_err
		if errors.Is( open_err , instances.ErrUnknown ) || errors.Is( open_err , instances.ErrOffline ) { err = noSuchMap() }
		return
	}
	saved , get_err := models.GetSavedMap( store , map_id )
	var link models.MapLink
	if get_err == nil { link , get_err = models.MapLinkOf( store , saved ) }
	var owner *models.User
	if get_err == nil { owner , get_err = models.GetUser( store , saved.UserID ) }
	switch {
	case errors.Is( get_err , db.ErrNotFound ):
		err = noSuchMap()
	case get_err != nil:
		err = get_err
	case link.Ending != ending , owner.Disabled() , maySee( c , scope , saved , link.Access ) == false:
		err = noSuchMap()
	default:
		opened = &openedMap{ scope: scope , store: store , saved: saved , release: release }
	}
	return
}

// maySee is whether whoever asks can open a map. Someone looking through a view
// link is not signed in, except to what that link shows.
func maySee( c fiber.Ctx , scope string , saved *models.SavedMap , access string ) ( ok bool ) {
	actor := security.ActorFrom( c )
	if actor != nil && security.ScopeFrom( c ) == scope && actor.User.ID == saved.UserID {
		ok = true
		return
	}
	switch access {
	case models.MapAnyone:
		ok = true
	case models.MapSignedIn:
		ok = actor != nil && actor.Viewing() == false
	}
	return
}

// zonesOn and planeAlertsOn are those of a person's that are on a map.
func zonesOn( saved *models.SavedMap , zones []*models.Zone ) ( on []*models.Zone ) {
	for _ , zone := range zones {
		if slices.Contains( saved.ZoneIDs , zone.ID ) { on = append( on , zone ) }
	}
	return
}

func planeAlertsOn( saved *models.SavedMap , alerts []*models.PlaneAlert ) ( on []*models.PlaneAlert ) {
	for _ , alert := range alerts {
		if slices.Contains( saved.PlaneAlertIDs , alert.ID ) { on = append( on , alert ) }
	}
	return
}

// shownZones is what a visitor sees of the zones: none that follows someone,
// each named by its place in the list, and all as if they were on.
func shownZones( store *db.Store , saved *models.SavedMap ) ( zones []*models.Zone , err error ) {
	all , err := models.ListZones( store , saved.UserID )
	if err != nil { return }
	for _ , zone := range zonesOn( saved , all ) {
		if zone.Shape != models.ShapeCircle && zone.Shape != models.ShapePolygon { continue }
		shown := *zone
		shown.ID = strconv.Itoa( len( zones ) )
		shown.Enabled = true
		zones = append( zones , &shown )
	}
	return
}

func newSharedMapReply( opened *openedMap , zones []*models.Zone , alerts []*models.PlaneAlert ) ( reply *sharedMapReply , err error ) {
	reply = &sharedMapReply{ Name: opened.saved.Name , View: opened.saved.View , Zones: []sharedZoneRow{} , Airports: []airportRow{} }
	for _ , zone := range zones {
		row := sharedZoneRow{ ID: zone.ID , Name: zone.Name , Shape: zone.Shape , Points: []geo.Point{} }
		if zone.Shape == models.ShapePolygon { row.Points = zone.Points } else { row.Center , row.RadiusM = zone.Center , zone.RadiusM }
		reply.Zones = append( reply.Zones , row )
	}
	for _ , alert := range alerts {
		if alert.Airport == nil { continue }
		row := airportRow{ Point: alert.Airport.Center , Code: alert.Airport.Code , Name: alert.Airport.Name , City: alert.Airport.City }
		if slices.Contains( reply.Airports , row ) == false { reply.Airports = append( reply.Airports , row ) }
	}
	text , err := json.Marshal( reply )
	if err != nil { return }
	sum := sha256.Sum256( text )
	reply.Version = hex.EncodeToString( sum[ :8 ] )
	return
}

// contents is what is on an opened map, as a visitor sees it.
func ( opened *openedMap ) contents() ( reply *sharedMapReply , zones []*models.Zone , alerts []*models.PlaneAlert , err error ) {
	if zones , err = shownZones( opened.store , opened.saved ); err != nil { return }
	all , err := models.ListPlaneAlerts( opened.store , opened.saved.UserID )
	if err != nil { return }
	alerts = planeAlertsOn( opened.saved , all )
	reply , err = newSharedMapReply( opened , zones , alerts )
	return
}

type sharedMapRequest struct {
	sharedMapPath
}

// getSharedMap needs no sign-in for a map its owner opened to anyone.
//
// @route("GET /api/shared-maps/{ending}", summary="A map someone shared",
//     tag="Maps", access=PUBLIC, errors=(404,),
//     description="Its zones and where it opens. A map that is not there and one you may not see answer the same.",
// )
func ( handlers *Handlers ) getSharedMap( c fiber.Ctx , in *sharedMapRequest ) ( reply *sharedMapReply , err error ) {
	opened , err := handlers.openShared( c , in.Ending )
	if err != nil { return }
	defer opened.release()
	reply , _ , _ , err = opened.contents()
	return
}

// sharedLooks keeps the last answer about each shared map, so that however
// many people watch one, it is worked out once.
type sharedLooks struct {
	lock  sync.Mutex
	looks map[ string ]*sharedLook
}

type sharedLook struct {
	lock  sync.Mutex
	at    time.Time
	reply *sharedAircraftReply
}

// of is the look at one map, and forgets those nobody asks about any more.
func ( looks *sharedLooks ) of( key string ) ( look *sharedLook ) {
	looks.lock.Lock()
	defer looks.lock.Unlock()
	if looks.looks == nil { looks.looks = map[ string ]*sharedLook{} }
	look = looks.looks[ key ]
	if look != nil { return }
	for other , each := range looks.looks {
		if each.lock.TryLock() == false { continue }
		old := time.Since( each.at ) > time.Minute
		each.lock.Unlock()
		if old { delete( looks.looks , other ) }
	}
	look = &sharedLook{}
	looks.looks[ key ] = look
	return
}

// getSharedAircraft looks only where the map's owner set it to open, however
// the visitor moves it, and with the owner's sources.
//
// @route("GET /api/shared-maps/{ending}/aircraft", summary="Aircraft on a map someone shared",
//     tag="Maps", access=PUBLIC, errors=(404,),
//     description="Every aircraft in the part of the world the map opens on, and any on its way to one of its zones. One answer serves everybody for 5 seconds.",
// )
func ( handlers *Handlers ) getSharedAircraft( c fiber.Ctx , in *sharedMapRequest ) ( reply *sharedAircraftReply , err error ) {
	opened , err := handlers.openShared( c , in.Ending )
	if err != nil { return }
	defer opened.release()
	look := handlers.sharedLooks.of( opened.scope + "/" + opened.saved.ID )
	look.lock.Lock()
	defer look.lock.Unlock()
	if look.reply == nil || time.Since( look.at ) >= sharedLookFor {
		fresh , look_err := handlers.lookAtShared( opened )
		if look_err != nil {
			err = look_err
			return
		}
		look.reply , look.at = fresh , time.Now()
	}
	reply = look.reply
	return
}

func ( handlers *Handlers ) lookAtShared( opened *openedMap ) ( reply *sharedAircraftReply , err error ) {
	shown , zones , alerts , err := opened.contents()
	if err != nil { return }
	prefs , err := models.GetFlyoverPrefs( opened.store , opened.saved.UserID )
	if err != nil { return }
	view := opened.saved.View
	look := aircraftLook{ box: &flyover.Box{ South: view.South , West: view.West , North: view.North , East: view.East } , choice: flyover.ChoiceOf( prefs ) , anytime: true }
	for _ , zone := range zones { look.watch( zone , flyover.Spot{} , false ) }
	areas , _ := look.box.Areas()
	handlers.Views.LookShared( opened.scope , opened.saved.UserID , opened.saved.ID , areas )
	found := handlers.aircraftIn( &look )
	picks := picksOf( alerts )
	reply = &sharedAircraftReply{ Aircraft: []sharedAircraftRow{} , Complete: found.Complete , Looking: found.Looking , Credits: found.Credits , Working: found.Working , Version: shown.Version }
	for _ , row := range found.Aircraft {
		each := sharedAircraftRow{
			Hex: row.Hex , Name: row.Name , Registration: row.Registration , Type: row.Type , Description: row.Description , Kind: row.Kind , Icon: row.Icon , Military: row.Military,
			Lat: row.Lat , Lon: row.Lon , AltitudeFt: row.AltitudeFt , OnGround: row.OnGround , SpeedKt: row.SpeedKt , TrackDeg: row.TrackDeg , RateFpm: row.RateFpm , AgeSeconds: row.AgeSeconds,
			Passes: []sharedPassRow{} , Path: row.Path , Crossings: []sharedCrossingRow{},
			Chosen: len( picks.of( &row.aircraft ) ) > 0,
		}
		for _ , pass := range row.Passes {
			each.Passes = append( each.Passes , sharedPassRow{ ZoneID: pass.ZoneID , ZoneName: pass.ZoneName , StartsInSeconds: pass.StartsInSeconds , PassInSeconds: pass.PassInSeconds , DistanceM: pass.DistanceM , AltitudeFt: pass.AltitudeFt , Overhead: pass.Overhead } )
		}
		for _ , crossing := range row.Crossings {
			each.Crossings = append( each.Crossings , sharedCrossingRow{ Point: crossing.Point , ZoneID: crossing.ZoneID , ZoneName: crossing.ZoneName , InSeconds: crossing.InSeconds , AltitudeFt: crossing.AltitudeFt , Entering: crossing.Entering } )
		}
		reply.Aircraft = append( reply.Aircraft , each )
	}
	return
}

// copySharedMap gives the caller zones like those on the map, in the same
// places, and nothing about how its owner has them alert.
//
// @route("POST /api/shared-maps/{ending}/copy", summary="Copy a shared map to your own",
//     tag="Maps", status=201, errors=(404,409,),
//     description="You get a private map with zones in the same places, switched off, with the usual settings. Plane alerts are not copied.",
//     mcp="shared_maps_copy",
// )
func ( handlers *Handlers ) copySharedMap( c fiber.Ctx , in *sharedMapRequest ) ( reply *savedMapRow , err error ) {
	// The owner's own session has no instance to put a copy in.
	if security.InControl( c ) {
		err = noSuchMap()
		return
	}
	opened , err := handlers.openShared( c , in.Ending )
	if err != nil { return }
	defer opened.release()
	zones , err := shownZones( opened.store , opened.saved )
	if err != nil { return }
	copies := []models.ZoneSettings{}
	for _ , zone := range zones {
		copies = append( copies , models.ZoneSettings{
			Name: zone.Name , Shape: zone.Shape , Center: zone.Center , RadiusM: zone.RadiusM , Points: zone.Points , ElevationFt: zone.ElevationFt,
			Mode: models.ModeHearing , Sensitivity: models.SensitivityDefault , LeadMinutes: 3 , Push: true,
		} )
	}
	saved , copy_err := models.CreateMapWithZones( handlers.store( c ) , security.UserFrom( c ).ID , opened.saved.Name , opened.saved.View , copies )
	if copy_err == nil { handlers.zonesChanged( c ) }
	reply , err = handlers.savedMapDone( c , saved , copy_err )
	return
}

// ShowMapPage answers a visit to a map's address with the app page, whether or
// not there is one: the page asks. The address is not told to other sites.
func ( handlers *Handlers ) ShowMapPage( c fiber.Ctx ) ( err error ) {
	c.Set( fiber.HeaderReferrerPolicy , "no-referrer" )
	c.Set( "X-Robots-Tag" , "noindex" )
	err = handlers.Static.ServeIndex( c )
	return
}
