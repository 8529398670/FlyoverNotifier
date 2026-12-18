package routes

import (
	errors "errors"
	strings "strings"

	fiber "github.com/gofiber/fiber/v3"

	db "flyovernotifier/server/db"
	geo "flyovernotifier/server/geo"
	instances "flyovernotifier/server/instances"
	models "flyovernotifier/server/models"
	security "flyovernotifier/server/security"
)

// Shared maps: every saved map has an address, /maps/{instance}.{map id},
// and once its owner shares it, anyone signed in on this server can open it
// there. This is the one place a request reads another instance's database,
// and it reads one shared map and nothing else.
//
// What a visitor gets is picked by hand below: never whose map it is, how it
// alerts, or which of its zones are switched on.

// mapAddress is a map's address within the server.
func mapAddress( scope string , map_id string ) ( address string ) {
	address = scope + "." + map_id
	return
}

type mapAddressPath struct {
	Address string `json:"address" path:"address" jsonschema:"maxLength=100" jsonschema_description:"The part of the map's link after /maps/, which is also its address in GET /api/maps."`
}

type mapAddressRequest struct {
	mapAddressPath
}

type sharedZoneRow struct {
	Name          string      `json:"name"`
	Shape         string      `json:"shape" jsonschema:"enum=circle,enum=polygon,enum=follow" jsonschema_description:"follow is a zone around whoever has it. Where that is for the map's owner is not said."`
	Center        *geo.Point  `json:"center,omitempty"`
	RadiusM       float64     `json:"radius_m"`
	Points        []geo.Point `json:"points"`
	Mode          string      `json:"mode" jsonschema:"enum=hearing,enum=overhead,enum=military"`
	Sensitivity   int         `json:"sensitivity"`
	LeadMinutes   int         `json:"lead_minutes"`
	MaxAltitudeFt float64     `json:"max_altitude_ft"`
	ElevationFt   float64     `json:"elevation_ft"`
}

func ( sharedZoneRow ) APIName() ( name string ) { name = "SharedZone"; return }

type sharedMapReply struct {
	Name   string          `json:"name"`
	Center geo.Point       `json:"center"`
	Zoom   float64         `json:"zoom"`
	Zones  []sharedZoneRow `json:"zones"`
}

// openSharedMap reads the map from whichever instance it is in, and gives
// that instance's database back before it returns. Every way it can be
// missing gets the same answer.
func ( handlers *Handlers ) openSharedMap( c fiber.Ctx , address string ) ( found *models.SavedMap , zones []*models.Zone , err error ) {
	missing := refuse( fiber.StatusNotFound , "this map does not exist, or is no longer shared" )
	iid , map_id , ok := strings.Cut( strings.Clone( address ) , "." )
	if security.InControl( c ) || security.ActorFrom( c ).Viewing() || ok == false || instances.ValidIID( iid ) == false || map_id == "" {
		err = missing
		return
	}
	store , release , acquire_err := handlers.Instances.Acquire( iid )
	defer release()
	switch {
	case errors.Is( acquire_err , instances.ErrUnknown ) , errors.Is( acquire_err , instances.ErrOffline ):
		err = missing
	case acquire_err != nil:
		err = acquire_err
	}
	if err != nil { return }
	found , zones , err = models.OpenSharedMap( store , map_id )
	if errors.Is( err , models.ErrNoMap ) { err = missing }
	return
}

// @route("GET /api/shared-maps/{address}", summary="Open a map someone shared",
//     tag="Flyovers", errors=(404,),
//     description="A shared map and its zones as they are now, from any instance on this server. Not whose it is, or how it alerts. Not for someone looking through a view link.",
//     mcp="shared_maps_get", read_only=True,
// )
func ( handlers *Handlers ) getSharedMap( c fiber.Ctx , in *mapAddressRequest ) ( reply *sharedMapReply , err error ) {
	found , zones , err := handlers.openSharedMap( c , in.Address )
	if err != nil { return }
	reply = &sharedMapReply{ Name: found.Name , Center: found.Center , Zoom: found.Zoom , Zones: []sharedZoneRow{} }
	for _ , zone := range zones {
		row := sharedZoneRow{
			Name: zone.Name , Shape: zone.Shape , RadiusM: zone.RadiusM , Points: zone.Points,
			Mode: zone.Mode , Sensitivity: zone.Sensitivity , LeadMinutes: zone.LeadMinutes,
			MaxAltitudeFt: zone.MaxAltitudeFt , ElevationFt: zone.ElevationFt,
		}
		if zone.Shape == models.ShapeCircle {
			center := zone.Center
			row.Center = &center
		}
		if row.Points == nil { row.Points = []geo.Point{} }
		reply.Zones = append( reply.Zones , row )
	}
	return
}

// @route("POST /api/shared-maps/{address}/import", summary="Copy a shared map to your own",
//     tag="Flyovers", status=201, errors=(404,409),
//     description="Makes a saved map of yours with the same view and zones. It alerts you from then on, on your own devices and through Pushover and iPB if you use them. Later changes to either one do not reach the other.",
//     mcp="shared_maps_import",
// )
func ( handlers *Handlers ) importSharedMap( c fiber.Ctx , in *mapAddressRequest ) ( reply *mapRow , err error ) {
	found , zones , err := handlers.openSharedMap( c , in.Address )
	if err != nil { return }
	user_id := security.UserFrom( c ).ID
	prefs , err := models.GetFlyoverPrefs( handlers.store( c ) , user_id )
	if err != nil { return }
	settings := models.MapSettings{ Name: found.Name , Center: found.Center , Zoom: found.Zoom , Alerts: true , Push: true , IPB: prefs.IPBKey != "" , Pushover: prefs.PushoverKey != "" }
	copies := []models.ZoneSettings{}
	for _ , zone := range zones {
		copies = append( copies , models.ZoneSettings{
			Name: zone.Name , Shape: zone.Shape , Center: zone.Center , RadiusM: zone.RadiusM , Points: zone.Points,
			Mode: zone.Mode , Sensitivity: zone.Sensitivity , LeadMinutes: zone.LeadMinutes,
			MaxAltitudeFt: zone.MaxAltitudeFt , ElevationFt: zone.ElevationFt,
			Enabled: true , Push: settings.Push , IPB: settings.IPB , Pushover: settings.Pushover,
		} )
	}
	made , import_err := models.ImportMap( handlers.store( c ) , user_id , settings , copies )
	if import_err != nil {
		err = mapRefusal( import_err )
		return
	}
	handlers.zonesChanged( c )
	row := newMapRow( made , security.ScopeFrom( c ) , false )
	reply = &row
	return
}

type shareMapRequest struct {
	mapIDPath
	Shared bool `json:"shared"`
}

// @route("POST /api/maps/{map_id}/share", summary="Share a saved map, or stop",
//     tag="Flyovers", errors=(404,),
//     description="Shared, anyone signed in on this server who has its address can see its name, view and zones, in any instance, and copy them. That can show where you live. Not shared, nobody else can open it; copies already made stay with whoever made them.",
//     mcp="maps_share",
// )
func ( handlers *Handlers ) shareMap( c fiber.Ctx , in *shareMapRequest ) ( reply *mapRow , err error ) {
	found , share_err := models.SetMapShared( handlers.store( c ) , security.UserFrom( c ).ID , in.MapID , in.Shared )
	if errors.Is( share_err , db.ErrNotFound ) { share_err = models.ErrNoMap }
	if share_err != nil {
		err = mapRefusal( share_err )
		return
	}
	handlers.zonesChanged( c )
	row := newMapRow( found , security.ScopeFrom( c ) , in.Shared )
	reply = &row
	return
}

// ShowMapPage is what a map's address opens: the app, whose script reads the
// path (static/js/maps.js).
func ( handlers *Handlers ) ShowMapPage( c fiber.Ctx ) ( err error ) {
	err = handlers.Static.ServeIndex( c )
	return
}
