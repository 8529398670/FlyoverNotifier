package routes

import (
	errors "errors"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	db "flyovernotifier/server/db"
	models "flyovernotifier/server/models"
	security "flyovernotifier/server/security"
)

// Saved maps: named views that pick some of a person's zones and plane alerts
// (models/saved_map.go). Everyone has their own, and someone else's answers
// 404 here. What others see of one is in shared_maps.go.

const savedMapTopic = "saved_maps"

type savedMapIDPath struct {
	MapID string `json:"map_id" path:"map_id" jsonschema_description:"The map's id, from GET /api/saved-maps (saved_maps_list over MCP)."`
}

type savedMapFields struct {
	Name          string         `json:"name" jsonschema:"minLength=1,maxLength=80" error:"a map needs a name of 1-80 characters"`
	View          models.MapView `json:"view" jsonschema_description:"The part of the world it opens on. West is more than east when it crosses the 180th meridian."`
	ZoneIDs       []string       `json:"zone_ids,omitempty" jsonschema:"maxItems=100" jsonschema_description:"Your zones that are on it, from GET /api/zones (zones_list over MCP). A zone can be on several maps."`
	PlaneAlertIDs []string       `json:"plane_alert_ids,omitempty" jsonschema:"maxItems=50" jsonschema_description:"Your plane alerts that are on it, from GET /api/plane-alerts (plane_alerts_list over MCP)."`
}

func ( fields *savedMapFields ) settings() ( settings models.SavedMapSettings , err error ) {
	settings = models.SavedMapSettings{ Name: fields.Name , View: fields.View , ZoneIDs: fields.ZoneIDs , PlaneAlertIDs: fields.PlaneAlertIDs }
	if check_err := settings.Check(); check_err != nil { err = refuse( fiber.StatusBadRequest , check_err.Error() ) }
	return
}

type savedMapRow struct {
	ID            string         `json:"id"`
	Name          string         `json:"name"`
	View          models.MapView `json:"view"`
	ZoneIDs       []string       `json:"zone_ids"`
	PlaneAlertIDs []string       `json:"plane_alert_ids"`
	Access        string         `json:"access" jsonschema:"enum=private,enum=signed_in,enum=anyone" jsonschema_description:"Who can open it besides you, and never change it: nobody, anyone signed in on this server, or anyone with its address."`
	Ending        string         `json:"ending" jsonschema_description:"The end of its address."`
	Path          string         `json:"path" jsonschema_description:"Its address on this server."`
	CreatedAt     time.Time      `json:"created_at"`
}

func ( savedMapRow ) APIName() ( name string ) { name = "SavedMap"; return }

// savedMapRows leaves what was deleted out of the lists.
func ( handlers *Handlers ) savedMapRows( c fiber.Ctx , maps []*models.SavedMap ) ( rows []savedMapRow , err error ) {
	rows = []savedMapRow{}
	if len( maps ) == 0 { return }
	store , user_id := handlers.store( c ) , security.UserFrom( c ).ID
	zones , err := models.ListZones( store , user_id )
	if err != nil { return }
	alerts , err := models.ListPlaneAlerts( store , user_id )
	if err != nil { return }
	for _ , saved := range maps {
		link , link_err := models.MapLinkOf( store , saved )
		if link_err != nil {
			err = link_err
			return
		}
		row := savedMapRow{
			ID: saved.ID , Name: saved.Name , View: saved.View , ZoneIDs: []string{} , PlaneAlertIDs: []string{},
			Access: link.Access , Ending: link.Ending , Path: "/m/" + link.Ending , CreatedAt: saved.CreatedAt,
		}
		for _ , zone := range zonesOn( saved , zones ) { row.ZoneIDs = append( row.ZoneIDs , zone.ID ) }
		for _ , alert := range planeAlertsOn( saved , alerts ) { row.PlaneAlertIDs = append( row.PlaneAlertIDs , alert.ID ) }
		rows = append( rows , row )
	}
	return
}

func ( handlers *Handlers ) savedMapReply( c fiber.Ctx , saved *models.SavedMap ) ( reply *savedMapRow , err error ) {
	rows , err := handlers.savedMapRows( c , []*models.SavedMap{ saved } )
	if err == nil { reply = &rows[ 0 ] }
	return
}

func savedMapRefusal( cause error ) ( err error ) {
	switch {
	case errors.Is( cause , db.ErrNotFound ):
		err = refuse( fiber.StatusNotFound , "no such map" )
	case errors.Is( cause , models.ErrSavedMapItem ):
		err = refuse( fiber.StatusNotFound , cause.Error() )
	case errors.Is( cause , models.ErrSavedMapLimit ) , errors.Is( cause , models.ErrZoneLimit ) , errors.Is( cause , models.ErrMapTaken ):
		err = refuse( fiber.StatusConflict , cause.Error() )
	default:
		err = cause
	}
	return
}

func ( handlers *Handlers ) savedMapsChanged( c fiber.Ctx ) {
	handlers.Changes.Tell( security.ScopeFrom( c ) , savedMapTopic )
}

// savedMapDone answers a change to one map.
func ( handlers *Handlers ) savedMapDone( c fiber.Ctx , saved *models.SavedMap , cause error ) ( reply *savedMapRow , err error ) {
	if cause != nil {
		err = savedMapRefusal( cause )
		return
	}
	handlers.savedMapsChanged( c )
	reply , err = handlers.savedMapReply( c , saved )
	return
}

type savedMapsReply struct {
	Maps []savedMapRow `json:"maps"`
	Max  int           `json:"max" jsonschema_description:"The most one person may have."`
	Paged
}

// @route("GET /api/saved-maps", summary="List your maps",
//     tag="Maps",
//     description="Each shows some of your zones and plane alerts. A map changes nothing about what alerts you.",
//     mcp="saved_maps_list", read_only=True,
// )
func ( handlers *Handlers ) listSavedMaps( c fiber.Ctx , in *Page ) ( reply *savedMapsReply , err error ) {
	maps , err := models.ListSavedMaps( handlers.store( c ) , security.UserFrom( c ).ID )
	if err != nil { return }
	rows , err := handlers.savedMapRows( c , maps )
	if err != nil { return }
	reply = &savedMapsReply{ Max: models.MaxSavedMapsPerUser }
	reply.Maps , reply.Paged = cutPage( rows , *in )
	return
}

type createSavedMapRequest struct {
	savedMapFields
}

// @route("POST /api/saved-maps", summary="Create a map",
//     tag="Maps", status=201, errors=(404,409,),
//     description="It starts private.",
//     mcp="saved_maps_create",
// )
func ( handlers *Handlers ) createSavedMap( c fiber.Ctx , in *createSavedMapRequest ) ( reply *savedMapRow , err error ) {
	settings , err := in.settings()
	if err != nil { return }
	saved , create_err := models.CreateSavedMap( handlers.store( c ) , security.UserFrom( c ).ID , settings )
	reply , err = handlers.savedMapDone( c , saved , create_err )
	return
}

type updateSavedMapRequest struct {
	savedMapIDPath
	savedMapFields
}

// @route("POST /api/saved-maps/{map_id}", summary="Change a map",
//     tag="Maps", errors=(404,),
//     description="Replaces its name, its view and both lists, so send them all.",
//     mcp="saved_maps_update",
// )
func ( handlers *Handlers ) updateSavedMap( c fiber.Ctx , in *updateSavedMapRequest ) ( reply *savedMapRow , err error ) {
	settings , err := in.settings()
	if err != nil { return }
	saved , update_err := models.UpdateSavedMap( handlers.store( c ) , security.UserFrom( c ).ID , in.MapID , settings )
	reply , err = handlers.savedMapDone( c , saved , update_err )
	return
}

type savedMapItemRequest struct {
	savedMapIDPath
	ZoneID       string `json:"zone_id,omitempty" jsonschema:"maxLength=64" jsonschema_description:"One of your zones. Give this or plane_alert_id."`
	PlaneAlertID string `json:"plane_alert_id,omitempty" jsonschema:"maxLength=64" jsonschema_description:"One of your plane alerts."`
	On           bool   `json:"on" jsonschema_description:"True to put it on the map, false to take it off."`
}

// @route("POST /api/saved-maps/{map_id}/items", summary="Put a zone or plane alert on a map, or take it off",
//     tag="Maps", errors=(404,),
//     description="The zone or plane alert itself stays as it is, on the map or off it.",
//     mcp="saved_maps_set_item",
// )
func ( handlers *Handlers ) setSavedMapItem( c fiber.Ctx , in *savedMapItemRequest ) ( reply *savedMapRow , err error ) {
	if ( in.ZoneID == "" ) == ( in.PlaneAlertID == "" ) {
		err = refuse( fiber.StatusBadRequest , "give either zone_id or plane_alert_id" )
		return
	}
	saved , item_err := models.PutOnSavedMap( handlers.store( c ) , security.UserFrom( c ).ID , in.MapID , models.SavedMapItem{ ZoneID: in.ZoneID , PlaneAlertID: in.PlaneAlertID } , in.On )
	reply , err = handlers.savedMapDone( c , saved , item_err )
	return
}

type savedMapLinkRequest struct {
	savedMapIDPath
	Access string  `json:"access" jsonschema:"enum=private,enum=signed_in,enum=anyone" jsonschema_description:"Who can open it besides you, and never change it. They see the names and places of the zones on it, except those that follow you, and the aircraft there. They are never told whose map it is or how you are alerted."`
	Ending *string `json:"ending,omitempty" jsonschema:"maxLength=40" jsonschema_description:"The end of its address: 3-40 lowercase letters, digits and dashes, or empty for a new random one. A simple one can be guessed. Left out, it stays. The address it had stops working at once."`
}

// @route("POST /api/saved-maps/{map_id}/link", summary="Say who can open a map, and at what address",
//     tag="Maps", errors=(404,409,),
//     description="Whoever opens it can look and change nothing. They see the names and places of its zones, so a zone named after an address shows it.",
//     mcp="saved_maps_share",
// )
func ( handlers *Handlers ) setSavedMapLink( c fiber.Ctx , in *savedMapLinkRequest ) ( reply *savedMapRow , err error ) {
	if models.ValidMapAccess( in.Access ) == false {
		err = refuse( fiber.StatusBadRequest , models.ErrMapAccess.Error() )
		return
	}
	store , scope , user_id := handlers.store( c ) , security.ScopeFrom( c ) , security.UserFrom( c ).ID
	// An ending is claimed in control.db and used in the instance's database,
	// which cannot change together: one claim at a time.
	handlers.mapLinks.Lock()
	defer handlers.mapLinks.Unlock()
	saved , get_err := models.GetSavedMap( store , in.MapID )
	if get_err == nil && saved.UserID != user_id { get_err = db.ErrNotFound }
	if get_err != nil {
		err = savedMapRefusal( get_err )
		return
	}
	link , err := models.MapLinkOf( store , saved )
	if err != nil { return }
	before := link.Ending
	link.Access = in.Access
	switch {
	case in.Ending == nil , *in.Ending == before:
	case *in.Ending == "":
		link.Ending = models.NewMapEnding()
	default:
		ending , check_err := models.CheckMapEnding( *in.Ending )
		if check_err != nil {
			err = refuse( fiber.StatusBadRequest , check_err.Error() )
			return
		}
		link.Ending = ending
	}
	control := handlers.Instances.Control()
	taken , err := handlers.mapEndingTaken( link.Ending , scope , saved.ID )
	if err != nil { return }
	if taken {
		err = savedMapRefusal( models.ErrMapTaken )
		return
	}
	if err = models.SetMapAt( control , link.Ending , scope , saved.ID ); err != nil { return }
	if save_err := models.SaveMapLink( store , link ); save_err != nil {
		err = savedMapRefusal( save_err )
		return
	}
	if before != link.Ending {
		held_scope , held_id , at_err := models.MapAt( control , before )
		if at_err != nil {
			err = at_err
			return
		}
		if held_scope == scope && held_id == saved.ID { err = models.DropMapAt( control , before ) }
		if err != nil { return }
	}
	reply , err = handlers.savedMapDone( c , saved , nil )
	return
}

// mapEndingTaken is whether another map uses an ending. An entry its own map
// does not agree with is left over from a map that is gone or was renamed.
func ( handlers *Handlers ) mapEndingTaken( ending string , scope string , map_id string ) ( taken bool , err error ) {
	held_scope , held_id , err := models.MapAt( handlers.Instances.Control() , ending )
	if err != nil || held_id == "" || ( held_scope == scope && held_id == map_id ) { return }
	if _ , known := handlers.Instances.Get( held_scope ); known == false { return }
	store , release , open_err := handlers.Instances.Acquire( held_scope )
	defer release()
	if open_err != nil {
		// Archived or being restored: it may come back, and its maps with it.
		taken = true
		return
	}
	used , err := models.MapUses( store , held_id , ending )
	taken = used
	return
}

type savedMapIDRequest struct {
	savedMapIDPath
}

// @route("POST /api/saved-maps/{map_id}/delete", summary="Delete a map",
//     tag="Maps", errors=(404,),
//     description="Its zones and plane alerts stay as they are. It can be put back for 10 minutes.",
//     mcp="saved_maps_delete", destructive=True,
// )
func ( handlers *Handlers ) deleteSavedMap( c fiber.Ctx , in *savedMapIDRequest ) ( reply *okReply , err error ) {
	if delete_err := models.DeleteSavedMap( handlers.store( c ) , security.UserFrom( c ).ID , in.MapID ); delete_err != nil {
		err = savedMapRefusal( delete_err )
		return
	}
	handlers.savedMapsChanged( c )
	reply = &okReply{ Ok: true }
	return
}

// @route("POST /api/saved-maps/{map_id}/restore", summary="Put a deleted map back",
//     tag="Maps", errors=(403,404,409),
//     description="Undoes a delete from the last 10 minutes. Its address and who can open it are as they were.",
//     mcp="saved_maps_restore",
// )
func ( handlers *Handlers ) restoreSavedMap( c fiber.Ctx , in *savedMapIDRequest ) ( reply *okReply , err error ) {
	restore_err := models.RestoreSavedMap( handlers.store( c ) , security.UserFrom( c ).ID , in.MapID )
	switch {
	case restore_err == nil:
		handlers.savedMapsChanged( c )
		reply = &okReply{ Ok: true }
	case errors.Is( restore_err , models.ErrSavedMapLimit ) , errors.Is( restore_err , db.ErrNotFound ):
		err = savedMapRefusal( restore_err )
	default:
		err = restoreRefusal( restore_err )
	}
	return
}
