package routes

import (
	errors "errors"
	slices "slices"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	db "flyovernotifier/server/db"
	flyover "flyovernotifier/server/flyover"
	models "flyovernotifier/server/models"
	security "flyovernotifier/server/security"
)

// Plane alerts: chosen aircraft a person is told about when one comes near
// their zones, heard there or not, or uses an airport they chose. Everyone has their own, and someone else's
// answers 404.

const planeAlertTopic = "plane_alerts"

// planeNamesMost is how many of the matching aircraft a row names.
const planeNamesMost = 5

type planeAlertIDPath struct {
	PlaneAlertID string `json:"plane_alert_id" path:"plane_alert_id" jsonschema_description:"The plane alert's id, from GET /api/plane-alerts (plane_alerts_list over MCP)."`
}

// planeAlertFields is a plane alert's settings as a request gives them.
type planeAlertFields struct {
	Name          string   `json:"name,omitempty" jsonschema:"maxLength=80" jsonschema_description:"Left out, it is named after what it matches." error:"a name is at most 80 characters"`
	Callsigns     []string `json:"callsigns,omitempty" jsonschema:"maxItems=20" jsonschema_description:"Such as JIA5420, or JIA* for an airline. * is any characters and ? any one, in any case. Here, in types and in registrations, any one entry is enough, and every field that has any must match."`
	Types         []string `json:"types,omitempty" jsonschema:"maxItems=20" jsonschema_description:"ICAO aircraft types, such as C17, B74* or CRJ?."`
	Classes       []string `json:"classes,omitempty" jsonschema:"maxItems=30" jsonschema_description:"Classes of aircraft, such as helicopter or tanker: classes in GET /api/plane-alerts has them all, and icon in GET /api/aircraft is an aircraft's."`
	Registrations []string `json:"registrations,omitempty" jsonschema:"maxItems=20" jsonschema_description:"Registrations, such as N123AB or N*PD, or aircraft addresses (hex)."`
	MilitaryOnly  bool     `json:"military_only,omitempty" jsonschema_description:"Only military aircraft. On its own, every one of them."`
	ZoneID        string   `json:"zone_id,omitempty" jsonschema_description:"The zone it has to come near, from GET /api/zones (zones_list over MCP). Left out, any that is switched on."`
	AirportID     string   `json:"airport_id,omitempty" jsonschema:"maxLength=16" jsonschema_description:"To be told about an airport in place of your zones: its id, from GET /api/airports (airports_search over MCP). No field has to say which aircraft then: with none, every one counts."`
	Events        []string `json:"events,omitempty" jsonschema:"maxItems=4" jsonschema_description:"With airport_id, what to tell about, at least one: landing (coming in to land there), takeoff (just took off from there), near (within distance_m of it), inbound (an airline flight whose published route ends there)."`
	DistanceM     float64  `json:"distance_m" jsonschema:"minimum=0,maximum=402337" jsonschema_description:"How near it has to come to the edge of the zone, or for near to the airport, in meters: 1609 to 402336 (250 miles). Large distances ask the sources about more sky." error:"the distance must be at most 250 miles"`
	QuietFrom     string   `json:"quiet_from,omitempty" jsonschema_description:"HH:MM. Alerts from here to quiet_to are kept in the history and not sent."`
	QuietTo       string   `json:"quiet_to,omitempty" jsonschema_description:"HH:MM, which may be the next morning."`
	TimeZone      string   `json:"time_zone,omitempty" jsonschema_description:"The time zone of the quiet hours, such as America/New_York."`
	Enabled       bool     `json:"enabled"`
	Push          bool     `json:"push" jsonschema_description:"Send to your own devices."`
	Pushover      bool     `json:"pushover" jsonschema_description:"Send through Pushover."`
	IPB           bool     `json:"ipb" jsonschema_description:"Send through iPB."`
	Urgency       string   `json:"urgency,omitempty" jsonschema:"enum=quiet,enum=normal,enum=high,enum=emergency" jsonschema_description:"As for a zone. high when left out."`
	Sound         string   `json:"sound,omitempty" jsonschema:"maxLength=64" jsonschema_description:"What Pushover plays, as for a zone."`
}

func ( fields *planeAlertFields ) settings() ( settings models.PlaneAlertSettings ) {
	settings = models.PlaneAlertSettings{
		Name: fields.Name , Callsigns: fields.Callsigns , Types: fields.Types , Classes: fields.Classes , Registrations: fields.Registrations,
		MilitaryOnly: fields.MilitaryOnly , ZoneID: fields.ZoneID , Events: fields.Events , DistanceM: fields.DistanceM,
		QuietFrom: fields.QuietFrom , QuietTo: fields.QuietTo , TimeZone: fields.TimeZone,
		Enabled: fields.Enabled , Push: fields.Push , Pushover: fields.Pushover , IPB: fields.IPB , Urgency: models.UrgencyOr( fields.Urgency ) , Sound: fields.Sound,
	}
	return
}

type planeAlertRow struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Callsigns     []string `json:"callsigns"`
	Types         []string `json:"types"`
	Classes       []string `json:"classes"`
	Registrations []string `json:"registrations"`
	MilitaryOnly  bool     `json:"military_only"`
	ZoneID        string   `json:"zone_id" jsonschema_description:"Empty for any zone that is switched on."`
	Airport       *alertAirportRow `json:"airport" jsonschema_description:"The airport it is about in place of any zone, else null."`
	Events        []string `json:"events" jsonschema_description:"What it tells about at the airport: landing, takeoff, near and inbound."`
	DistanceM     float64  `json:"distance_m"`
	QuietFrom     string   `json:"quiet_from"`
	QuietTo       string   `json:"quiet_to"`
	TimeZone      string   `json:"time_zone"`
	Enabled       bool     `json:"enabled"`
	Push          bool     `json:"push"`
	Pushover      bool     `json:"pushover"`
	IPB           bool     `json:"ipb"`
	Urgency       string   `json:"urgency" jsonschema:"enum=quiet,enum=normal,enum=high,enum=emergency"`
	Sound         string   `json:"sound"`
	CreatedAt     time.Time `json:"created_at"`
	InReach       int      `json:"in_reach" jsonschema_description:"How many aircraft match and are near enough right now, as far as they have been looked for. One that is switched off is not looked for."`
	Names         []string `json:"names" jsonschema_description:"The first few of those, nearest first."`
	NoPlace       bool     `json:"no_place" jsonschema_description:"True when there is nowhere to measure from: its zone is gone, no zone is switched on, or the zone follows you and does not know where you are. It tells about nothing until then."`
}

func ( planeAlertRow ) APIName() ( name string ) { name = "PlaneAlert"; return }

// listed is never null.
func listed( entries []string ) ( result []string ) {
	result = entries
	if result == nil { result = []string{} }
	return
}

// planeAlertRows adds what is in reach now to each.
func ( handlers *Handlers ) planeAlertRows( c fiber.Ctx , alerts []*models.PlaneAlert ) ( rows []planeAlertRow , err error ) {
	rows = []planeAlertRow{}
	if len( alerts ) == 0 { return }
	user_id := security.UserFrom( c ).ID
	zones , err := models.ListZones( handlers.store( c ) , user_id )
	if err != nil { return }
	prefs , err := models.GetFlyoverPrefs( handlers.store( c ) , user_id )
	if err != nil { return }
	seen := handlers.Feed.Aircraft( flyover.ChoiceOf( prefs ) )
	where := func( zone *models.Zone ) ( spot flyover.Spot , known bool ) { spot , known = handlers.Live.For( security.ScopeFrom( c ) , zone ); return }
	for _ , alert := range alerts {
		row := planeAlertRow{
			ID: alert.ID , Name: alert.Name , Callsigns: listed( alert.Callsigns ) , Types: listed( alert.Types ) , Classes: listed( alert.Classes ) , Registrations: listed( alert.Registrations ),
			MilitaryOnly: alert.MilitaryOnly , ZoneID: alert.ZoneID , Airport: newAlertAirportRow( alert.Airport ) , Events: listed( alert.Events ) , DistanceM: alert.DistanceM,
			QuietFrom: alert.QuietFrom , QuietTo: alert.QuietTo , TimeZone: alert.TimeZone,
			Enabled: alert.Enabled , Push: alert.Push , Pushover: alert.Pushover , IPB: alert.IPB , Urgency: models.UrgencyOr( alert.Urgency ) , Sound: alert.Sound,
			CreatedAt: alert.CreatedAt , Names: []string{},
		}
		places := flyover.PlacesFor( alert , zones , where )
		row.NoPlace = len( places ) == 0
		most_m := alert.DistanceM
		if alert.Airport != nil { most_m = flyover.AirportReachM( &alert.PlaneAlertSettings ) }
		type near struct { name string; away_m float64 }
		found := []near{}
		for index := range seen {
			if flyover.Chosen( &alert.PlaneAlertSettings , &seen[ index ] ) == false { continue }
			if place , away_m := flyover.NearestPlace( places , &seen[ index ] , most_m ); place != nil { found = append( found , near{ seen[ index ].Name() , away_m } ) }
		}
		slices.SortFunc( found , func( a near , b near ) int {
			if a.away_m < b.away_m { return -1 }
			if a.away_m > b.away_m { return 1 }
			return 0
		} )
		row.InReach = len( found )
		for _ , each := range found[ :min( len( found ) , planeNamesMost ) ] { row.Names = append( row.Names , each.name ) }
		rows = append( rows , row )
	}
	return
}

func ( handlers *Handlers ) planeAlertReply( c fiber.Ctx , alert *models.PlaneAlert ) ( reply *planeAlertRow , err error ) {
	rows , err := handlers.planeAlertRows( c , []*models.PlaneAlert{ alert } )
	if err == nil { reply = &rows[ 0 ] }
	return
}

// checkPlaneAlert cleans the settings, and says what is wrong with them. The
// zone has to be one of the person's own, or the one it was already about:
// that can have been deleted since. So can the airport have left the list.
func ( handlers *Handlers ) checkPlaneAlert( c fiber.Ctx , settings *models.PlaneAlertSettings , airport_id string , old *models.PlaneAlertSettings ) ( err error ) {
	switch {
	case airport_id == "":
	case old.Airport != nil && old.Airport.ID == airport_id:
		settings.Airport = old.Airport
	default:
		if err = handlers.airportsReady(); err != nil { return }
		found := handlers.Airports.Named( handlers.cfg().Flyover.AirportsURL , airport_id )
		if found == nil {
			err = refuse( fiber.StatusNotFound , "no such airport" )
			return
		}
		settings.Airport = alertAirport( found )
	}
	if check_err := settings.Check(); check_err != nil {
		err = refuse( fiber.StatusBadRequest , check_err.Error() )
		return
	}
	for _ , class := range settings.Classes {
		if slices.Contains( flyover.Classes() , class ) { continue }
		err = refuse( fiber.StatusBadRequest , "there is no such class of aircraft" )
		return
	}
	if settings.ZoneID == "" || settings.ZoneID == old.ZoneID { return }
	zones , err := models.ListZones( handlers.store( c ) , security.UserFrom( c ).ID )
	if err != nil { return }
	if slices.ContainsFunc( zones , func( zone *models.Zone ) bool { return zone.ID == settings.ZoneID } ) == false { err = refuse( fiber.StatusNotFound , "no such zone" ) }
	return
}

func planeAlertRefusal( cause error ) ( err error ) {
	switch {
	case errors.Is( cause , db.ErrNotFound ):
		err = refuse( fiber.StatusNotFound , "no such plane alert" )
	case errors.Is( cause , models.ErrPlaneAlertLimit ):
		err = refuse( fiber.StatusConflict , cause.Error() )
	default:
		err = cause
	}
	return
}

func ( handlers *Handlers ) planeAlertsChanged( c fiber.Ctx ) {
	handlers.Changes.Tell( security.ScopeFrom( c ) , planeAlertTopic )
}

type planeAlertsReply struct {
	PlaneAlerts []planeAlertRow `json:"plane_alerts"`
	Classes     []string        `json:"classes" jsonschema_description:"Every class an alert can be for."`
	ClassGroups []flyover.ClassGroup `json:"class_groups" jsonschema_description:"The same classes, in groups to choose from."`
	Max         int             `json:"max" jsonschema_description:"The most one person may have."`
	Paged
}

// @route("GET /api/plane-alerts", summary="List your plane alerts",
//     tag="Flyovers",
//     description="The aircraft you chose to hear about, by callsign, type, class or registration, and how many of them are near enough now. Nobody else can see them.",
//     mcp="plane_alerts_list", read_only=True,
// )
func ( handlers *Handlers ) listPlaneAlerts( c fiber.Ctx , in *Page ) ( reply *planeAlertsReply , err error ) {
	alerts , err := models.ListPlaneAlerts( handlers.store( c ) , security.UserFrom( c ).ID )
	if err != nil { return }
	rows , err := handlers.planeAlertRows( c , alerts )
	if err != nil { return }
	reply = &planeAlertsReply{ Classes: flyover.Classes() , ClassGroups: flyover.ClassGroups , Max: models.MaxPlaneAlertsPerUser }
	reply.PlaneAlerts , reply.Paged = cutPage( rows , *in )
	return
}

type createPlaneAlertRequest struct {
	planeAlertFields
}

// @route("POST /api/plane-alerts", summary="Create a plane alert",
//     tag="Flyovers", status=201, errors=(404,409,503,),
//     description="You are alerted when an aircraft that matches comes within the distance of your zones, whether or not it can be heard there or is heading there. Once for each aircraft, and again only after it was away for 15 minutes. Those already there when you create it are not alerted about. Give at least one of callsigns, types, classes, registrations and military_only, or an airport_id with events: landings and takeoffs there, what comes near it, and airline flights on their way to it.",
//     mcp="plane_alerts_create",
// )
func ( handlers *Handlers ) createPlaneAlert( c fiber.Ctx , in *createPlaneAlertRequest ) ( reply *planeAlertRow , err error ) {
	settings := in.settings()
	if err = handlers.checkPlaneAlert( c , &settings , in.AirportID , &models.PlaneAlertSettings{} ); err != nil { return }
	alert , create_err := models.CreatePlaneAlert( handlers.store( c ) , security.UserFrom( c ).ID , settings )
	if create_err != nil {
		err = planeAlertRefusal( create_err )
		return
	}
	handlers.planeAlertsChanged( c )
	reply , err = handlers.planeAlertReply( c , alert )
	return
}

type updatePlaneAlertRequest struct {
	planeAlertIDPath
	planeAlertFields
}

// @route("POST /api/plane-alerts/{plane_alert_id}", summary="Change a plane alert",
//     tag="Flyovers", errors=(404,409,503,),
//     description="Replaces every setting, so send them all.",
//     mcp="plane_alerts_update",
// )
func ( handlers *Handlers ) updatePlaneAlert( c fiber.Ctx , in *updatePlaneAlertRequest ) ( reply *planeAlertRow , err error ) {
	user_id := security.UserFrom( c ).ID
	alerts , err := models.ListPlaneAlerts( handlers.store( c ) , user_id )
	if err != nil { return }
	old := &models.PlaneAlertSettings{}
	for _ , each := range alerts {
		if each.ID == in.PlaneAlertID { old = &each.PlaneAlertSettings }
	}
	settings := in.settings()
	if err = handlers.checkPlaneAlert( c , &settings , in.AirportID , old ); err != nil { return }
	alert , update_err := models.UpdatePlaneAlert( handlers.store( c ) , user_id , in.PlaneAlertID , settings )
	if update_err != nil {
		err = planeAlertRefusal( update_err )
		return
	}
	handlers.planeAlertsChanged( c )
	reply , err = handlers.planeAlertReply( c , alert )
	return
}

type planeAlertIDRequest struct {
	planeAlertIDPath
}

// @route("POST /api/plane-alerts/{plane_alert_id}/delete", summary="Delete a plane alert",
//     tag="Flyovers", errors=(404,),
//     description="It can be put back for 10 minutes.",
//     mcp="plane_alerts_delete", destructive=True,
// )
func ( handlers *Handlers ) deletePlaneAlert( c fiber.Ctx , in *planeAlertIDRequest ) ( reply *okReply , err error ) {
	if delete_err := models.DeletePlaneAlert( handlers.store( c ) , security.UserFrom( c ).ID , in.PlaneAlertID ); delete_err != nil {
		err = planeAlertRefusal( delete_err )
		return
	}
	handlers.planeAlertsChanged( c )
	reply = &okReply{ Ok: true }
	return
}

// @route("POST /api/plane-alerts/{plane_alert_id}/restore", summary="Put a deleted plane alert back",
//     tag="Flyovers", errors=(403,404,409),
//     description="Undoes a delete from the last 10 minutes.",
//     mcp="plane_alerts_restore",
// )
func ( handlers *Handlers ) restorePlaneAlert( c fiber.Ctx , in *planeAlertIDRequest ) ( reply *okReply , err error ) {
	restore_err := models.RestorePlaneAlert( handlers.store( c ) , security.UserFrom( c ).ID , in.PlaneAlertID )
	switch {
	case restore_err == nil:
		handlers.planeAlertsChanged( c )
		reply = &okReply{ Ok: true }
	case errors.Is( restore_err , models.ErrPlaneAlertLimit ) , errors.Is( restore_err , db.ErrNotFound ):
		err = planeAlertRefusal( restore_err )
	default:
		err = restoreRefusal( restore_err )
	}
	return
}
