package routes

import (
	errors "errors"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	db "flyovernotifier/server/db"
	geo "flyovernotifier/server/geo"
	models "flyovernotifier/server/models"
	security "flyovernotifier/server/security"
)

// Saved maps: named views, each with its own zones and notifications. Like
// zones they are one person's, and someone else's answers 404. A change is
// told as zoneTopic, since a map and its zones are shown together.

type mapIDPath struct {
	MapID string `json:"map_id" path:"map_id" jsonschema_description:"The map's id, from GET /api/maps (maps_list over MCP)."`
}

// mapFields is a map's settings as a request gives them.
type mapFields struct {
	Name      string    `json:"name" jsonschema:"minLength=1,maxLength=80" error:"a map needs a name of 1-80 characters"`
	Center    geo.Point `json:"center" jsonschema_description:"The middle of what it shows when opened."`
	Zoom      float64   `json:"zoom" jsonschema:"minimum=3,maximum=18" jsonschema_description:"How far in it opens: 3 is a continent, 18 a street." error:"the zoom must be 3-18"`
	Alerts    bool      `json:"alerts" jsonschema_description:"False pauses the alerts of every zone in the map, except while a watch from POST /api/maps/{map_id}/watch is running."`
	Windows   []models.AlertWindow `json:"windows,omitempty" jsonschema_description:"Alert only for aircraft that reach a zone in one of these times, at most 10. Empty is any time."`
	Push      bool      `json:"push" jsonschema_description:"Send to your own devices. This, pushover, ipb, urgency, sound and the quiet hours are for the zones with use_map_alerts."`
	IPB       bool      `json:"ipb" jsonschema_description:"Send through iPB."`
	Pushover  *bool     `json:"pushover,omitempty" jsonschema_description:"Send through Pushover. Left out of a change, it stays as it was."`
	Urgency   *string   `json:"urgency,omitempty" jsonschema:"enum=quiet,enum=normal,enum=high,enum=emergency" jsonschema_description:"How hard Pushover and iPB try to be noticed. quiet makes no sound, high gets through Pushover's quiet hours, emergency repeats until you acknowledge it or the aircraft has passed. high when a new one leaves it out; left out of a change, it stays as it was."`
	Sound     *string   `json:"sound,omitempty" jsonschema:"maxLength=64" jsonschema_description:"What Pushover plays: an id from GET /api/notifications/pushover/sounds (notifications_pushover_sounds over MCP), or empty for your usual one. A quiet alert plays nothing. Left out of a change, it stays as it was."`
	QuietFrom string    `json:"quiet_from,omitempty" jsonschema_description:"HH:MM. Alerts from here to quiet_to are kept in the history and not sent."`
	QuietTo   string    `json:"quiet_to,omitempty" jsonschema_description:"HH:MM, which may be the next morning."`
	TimeZone  string    `json:"time_zone,omitempty" jsonschema_description:"The time zone of the quiet hours and windows, such as America/New_York."`
}

func ( fields *mapFields ) settings() ( settings models.MapSettings , refused *refusal ) {
	settings = models.MapSettings{
		Name: fields.Name , Center: fields.Center , Zoom: fields.Zoom,
		Alerts: fields.Alerts , Windows: fields.Windows , Push: fields.Push , IPB: fields.IPB,
		QuietFrom: fields.QuietFrom , QuietTo: fields.QuietTo , TimeZone: fields.TimeZone,
	}
	if fields.Pushover != nil { settings.Pushover = *fields.Pushover }
	if fields.Urgency != nil { settings.Urgency = *fields.Urgency }
	if fields.Sound != nil { settings.Sound = *fields.Sound }
	if check_err := settings.Check(); check_err != nil { refused = refuse( fiber.StatusBadRequest , check_err.Error() ) }
	return
}

type mapRow struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Center    geo.Point `json:"center"`
	Zoom      float64   `json:"zoom"`
	Alerts    bool      `json:"alerts"`
	Windows   []models.AlertWindow `json:"windows" jsonschema_description:"The only times it alerts. Empty is any time."`
	WatchUntil *time.Time `json:"watch_until" jsonschema_description:"When the watch that is running ends, or null for none."`
	Push      bool      `json:"push"`
	IPB       bool      `json:"ipb"`
	Pushover  bool      `json:"pushover"`
	Urgency   string    `json:"urgency" jsonschema:"enum=quiet,enum=normal,enum=high,enum=emergency"`
	Sound     string    `json:"sound" jsonschema_description:"What Pushover plays, empty for your usual one."`
	QuietFrom string    `json:"quiet_from"`
	QuietTo   string    `json:"quiet_to"`
	TimeZone  string    `json:"time_zone"`
	CreatedAt time.Time `json:"created_at"`
	Address   string    `json:"address" jsonschema_description:"Where it opens: /maps/ and this. For you alone, until it is shared."`
	Shared    bool      `json:"shared" jsonschema_description:"Anyone signed in on this server who has the address can open it. See POST /api/maps/{map_id}/share."`
}

func ( mapRow ) APIName() ( name string ) { name = "SavedMap"; return }

func newMapRow( saved *models.SavedMap , scope string , shared bool ) ( row mapRow ) {
	row = mapRow{
		ID: saved.ID , Name: saved.Name , Center: saved.Center , Zoom: saved.Zoom,
		Alerts: saved.Alerts , Push: saved.Push , IPB: saved.IPB , Pushover: saved.Pushover , Urgency: models.UrgencyOr( saved.Urgency ) , Sound: saved.Sound,
		QuietFrom: saved.QuietFrom , QuietTo: saved.QuietTo , TimeZone: saved.TimeZone , CreatedAt: saved.CreatedAt,
		Address: mapAddress( scope , saved.ID ) , Shared: shared , Windows: saved.Windows,
	}
	if row.Windows == nil { row.Windows = []models.AlertWindow{} }
	if saved.Started( time.Now() ) { row.WatchUntil = saved.WatchUntil }
	return
}

type mapsReply struct {
	Maps []mapRow `json:"maps"`
	Max  int      `json:"max" jsonschema_description:"The most maps one person may have."`
	Chosen string `json:"chosen_map_id" jsonschema_description:"The map your devices show, empty for none: then every zone shows."`
	Paged
}

// @route("GET /api/maps", summary="List your saved maps",
//     tag="Flyovers",
//     description="Your saved maps, by name. Which zones are in each is in GET /api/zones. Nobody else can see one that is not shared.",
//     mcp="maps_list", read_only=True,
// )
func ( handlers *Handlers ) listMaps( c fiber.Ctx , in *Page ) ( reply *mapsReply , err error ) {
	maps , err := models.ListMaps( handlers.store( c ) , security.UserFrom( c ).ID )
	if err != nil { return }
	shared , err := models.SharedMaps( handlers.store( c ) , security.UserFrom( c ).ID )
	if err != nil { return }
	rows := []mapRow{}
	prefs , err := models.GetFlyoverPrefs( handlers.store( c ) , security.UserFrom( c ).ID )
	if err != nil { return }
	reply = &mapsReply{ Max: models.MaxMapsPerUser }
	for _ , each := range maps {
		rows = append( rows , newMapRow( each , security.ScopeFrom( c ) , shared[ each.ID ] ) )
		if each.ID == prefs.ChosenMap { reply.Chosen = each.ID }
	}
	reply.Maps , reply.Paged = cutPage( rows , *in )
	return
}

type chooseMapRequest struct {
	MapID string `json:"map_id" jsonschema:"maxLength=64" jsonschema_description:"The map's id, from GET /api/maps (maps_list over MCP), or empty for none."`
}

// @route("POST /api/chosen-map", summary="Choose the map your devices show",
//     tag="Flyovers", errors=(404,),
//     description="Every device signed in to your account shows this saved map, with only its zones. Empty shows every zone. It changes nothing about which zones alert.",
//     mcp="maps_choose",
// )
func ( handlers *Handlers ) chooseMap( c fiber.Ctx , in *chooseMapRequest ) ( reply *okReply , err error ) {
	if choose_err := models.ChooseMap( handlers.store( c ) , security.UserFrom( c ).ID , in.MapID ); choose_err != nil {
		err = mapRefusal( choose_err )
		return
	}
	handlers.zonesChanged( c )
	reply = &okReply{ Ok: true }
	return
}

// mapRefusal answers the ways a change to a map can be refused.
func mapRefusal( cause error ) ( err error ) {
	switch {
	case errors.Is( cause , models.ErrNoMap ):
		err = refuse( fiber.StatusNotFound , cause.Error() )
	case errors.Is( cause , models.ErrMapLimit ) , errors.Is( cause , models.ErrZoneLimit ):
		err = refuse( fiber.StatusConflict , cause.Error() )
	default:
		err = cause
	}
	return
}

type createMapRequest struct {
	mapFields
	ZoneIDs []string `json:"zone_ids,omitempty" jsonschema:"maxItems=100" jsonschema_description:"Zones of yours to put in the map. They keep their own notification settings."`
}

// @route("POST /api/maps", summary="Save a map",
//     tag="Flyovers", status=201, errors=(404,409),
//     description="A named view with its own zones and notifications. Add zones to it with map_id in POST /api/zones.",
//     mcp="maps_create",
// )
func ( handlers *Handlers ) createMap( c fiber.Ctx , in *createMapRequest ) ( reply *mapRow , err error ) {
	settings , refused := in.settings()
	if refused != nil {
		err = refused
		return
	}
	saved , create_err := models.CreateMap( handlers.store( c ) , security.UserFrom( c ).ID , settings , in.ZoneIDs )
	switch {
	case errors.Is( create_err , db.ErrNotFound ):
		err = zoneRefusal( create_err )
		return
	case create_err != nil:
		err = mapRefusal( create_err )
		return
	}
	handlers.zonesChanged( c )
	row := newMapRow( saved , security.ScopeFrom( c ) , false )
	reply = &row
	return
}

type updateMapRequest struct {
	mapIDPath
	mapFields
}

// @route("POST /api/maps/{map_id}", summary="Change a saved map",
//     tag="Flyovers", errors=(404,),
//     description="Replaces its name, view and notifications, so send them all. Left out, pushover, urgency and sound stay as they were. Its zones stay.",
//     mcp="maps_update",
// )
func ( handlers *Handlers ) updateMap( c fiber.Ctx , in *updateMapRequest ) ( reply *mapRow , err error ) {
	settings , refused := in.settings()
	if refused != nil {
		err = refused
		return
	}
	saved , update_err := models.UpdateMap( handlers.store( c ) , security.UserFrom( c ).ID , in.MapID , settings , models.Keep{ Pushover: in.Pushover == nil , Urgency: in.Urgency == nil , Sound: in.Sound == nil } )
	if update_err != nil {
		err = mapRefusal( update_err )
		return
	}
	shared , err := models.SharedMaps( handlers.store( c ) , security.UserFrom( c ).ID )
	if err != nil { return }
	handlers.zonesChanged( c )
	row := newMapRow( saved , security.ScopeFrom( c ) , shared[ saved.ID ] )
	reply = &row
	return
}

type watchMapRequest struct {
	mapIDPath
	Minutes int `json:"minutes" jsonschema:"minimum=0,maximum=1440" jsonschema_description:"How long to watch from now, up to a day. 0 stops." error:"a watch lasts at most 24 hours"`
}

// @route("POST /api/maps/{map_id}/watch", summary="Watch a saved map for a while",
//     tag="Flyovers", errors=(404,),
//     description="For that long, its switched-on zones alert about every aircraft that reaches them, even outside the map's windows, in quiet hours, or with its alerts off. Then it goes back to its settings by itself. The server does the watching: no page needs to stay open, except for zones that follow you. Starting again replaces the time that was left.",
//     mcp="maps_watch",
// )
func ( handlers *Handlers ) watchMap( c fiber.Ctx , in *watchMapRequest ) ( reply *mapRow , err error ) {
	saved , watch_err := models.WatchMap( handlers.store( c ) , security.UserFrom( c ).ID , in.MapID , time.Duration( in.Minutes ) * time.Minute , time.Now() )
	if watch_err != nil {
		err = mapRefusal( watch_err )
		return
	}
	shared , err := models.SharedMaps( handlers.store( c ) , security.UserFrom( c ).ID )
	if err != nil { return }
	handlers.zonesChanged( c )
	row := newMapRow( saved , security.ScopeFrom( c ) , shared[ saved.ID ] )
	reply = &row
	return
}

type deleteMapRequest struct {
	mapIDPath
	KeepZones bool `json:"keep_zones,omitempty" jsonschema_description:"Leave its zones, in no map, instead of deleting them too."`
}

// @route("POST /api/maps/{map_id}/delete", summary="Delete a saved map",
//     tag="Flyovers", errors=(404,),
//     description="Its zones are deleted with it, unless keep_zones is true. It can be put back for 10 minutes, with the zones that were deleted.",
//     mcp="maps_delete", destructive=True,
// )
func ( handlers *Handlers ) deleteMap( c fiber.Ctx , in *deleteMapRequest ) ( reply *okReply , err error ) {
	if delete_err := models.DeleteMap( handlers.store( c ) , security.UserFrom( c ).ID , in.MapID , in.KeepZones ); delete_err != nil {
		err = mapRefusal( delete_err )
		return
	}
	handlers.zonesChanged( c )
	reply = &okReply{ Ok: true }
	return
}

type mapIDRequest struct {
	mapIDPath
}

// @route("POST /api/maps/{map_id}/restore", summary="Put a deleted map back",
//     tag="Flyovers", errors=(403,404,409),
//     description="Undoes a delete from the last 10 minutes, with the zones that were deleted along with it.",
//     mcp="maps_restore",
// )
func ( handlers *Handlers ) restoreMap( c fiber.Ctx , in *mapIDRequest ) ( reply *okReply , err error ) {
	restore_err := models.RestoreMap( handlers.store( c ) , security.UserFrom( c ).ID , in.MapID )
	switch {
	case restore_err == nil:
		handlers.zonesChanged( c )
		reply = &okReply{ Ok: true }
	case errors.Is( restore_err , db.ErrNotFound ):
		err = mapRefusal( models.ErrNoMap )
	case errors.Is( restore_err , models.ErrMapLimit ) , errors.Is( restore_err , models.ErrZoneLimit ):
		err = mapRefusal( restore_err )
	default:
		err = restoreRefusal( restore_err )
	}
	return
}
