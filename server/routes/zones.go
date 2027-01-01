package routes

import (
	errors "errors"
	math "math"
	slices "slices"
	strings "strings"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	adsb "flyovernotifier/server/adsb"
	db "flyovernotifier/server/db"
	flyover "flyovernotifier/server/flyover"
	geo "flyovernotifier/server/geo"
	models "flyovernotifier/server/models"
	security "flyovernotifier/server/security"
)

// Zones: the places a person watches. Everyone has their own, and someone
// else's answers 404. Not even an admin sees them: they say where people live.

// zoneTopic tells the person's other open pages to read their zones again.
// The nudge goes to the whole scope and carries nothing but this word.
const zoneTopic = "zones"

type zoneIDPath struct {
	ZoneID string `json:"zone_id" path:"zone_id" jsonschema_description:"The zone's id, from GET /api/zones (zones_list over MCP)."`
}

// zoneFields is a zone's settings as a request gives them.
type zoneFields struct {
	Name          string      `json:"name" jsonschema:"minLength=1,maxLength=80" error:"a zone needs a name of 1-80 characters"`
	Shape         string      `json:"shape" jsonschema:"enum=circle,enum=polygon,enum=follow" jsonschema_description:"circle needs center and radius_m, polygon needs points, follow needs radius_m and goes where POST /api/location says you are."`
	Center        *geo.Point  `json:"center,omitempty" jsonschema_description:"The middle of a circle."`
	RadiusM       float64     `json:"radius_m,omitempty" jsonschema:"minimum=0,maximum=80000" jsonschema_description:"Meters, 50 to 80000. How large the place is, not how far to look: aircraft are looked for as far out as the warning time needs." error:"the radius must be at most 80 km"`
	Points        []geo.Point `json:"points,omitempty" jsonschema:"maxItems=100" jsonschema_description:"A polygon's 3-100 corners in order, the first not repeated." error:"a polygon needs 3-100 corners, no more than 120 km from its middle"`
	Mode          string      `json:"mode" jsonschema:"enum=hearing,enum=overhead,enum=military" jsonschema_description:"hearing: probably loud enough to hear from the zone. overhead: the path crosses the zone. military: like hearing, for military aircraft only."`
	HeardAboveDb  *float64    `json:"heard_above_db,omitempty" jsonschema:"minimum=20,maximum=90" jsonschema_description:"For hearing and military: the least estimated level at the zone's edge that counts, in dB. Lower counts more aircraft; 48 is normal. Left out, sensitivity decides. With neither, a new zone gets 48 and a change leaves it as it was." error:"the level must be 20-90 dB"`
	Sensitivity   *int        `json:"sensitivity,omitempty" jsonschema:"minimum=1,maximum=5" jsonschema_description:"A round number in place of heard_above_db, which wins when both are sent: 1 only what is loud (60 dB), 3 normal (48 dB), 5 anything that might be made out (36 dB)." error:"sensitivity must be 1-5"`
	LeadMinutes   float64     `json:"lead_minutes" jsonschema:"minimum=0.5,maximum=20" jsonschema_description:"How many minutes' warning to aim for. Parts of a minute are fine. The longer it is, the less certain the pass." error:"the warning time must be 0.5-20 minutes"`
	MaxAltitudeFt float64     `json:"max_altitude_ft,omitempty" jsonschema:"minimum=0,maximum=100000" jsonschema_description:"Leave out aircraft passing higher than this, in feet above sea level. 0 is no limit." error:"the highest altitude must be 0-100000 feet"`
	ElevationFt   float64     `json:"elevation_ft,omitempty" jsonschema:"minimum=-1500,maximum=30000" jsonschema_description:"The ground's height above sea level, in feet. POST /api/elevation looks it up." error:"the ground height must be -1500 to 30000 feet"`
	SteadyOnly    *bool       `json:"steady_only,omitempty" jsonschema_description:"Wait for an aircraft that is turning to straighten toward the zone, unless it is so close that it passes however the turn ends. true when a new one leaves it out; left out of a change, it stays as it was."`
	SteadyTurnSeconds   *int  `json:"steady_turn_seconds,omitempty" jsonschema:"minimum=5,maximum=180" jsonschema_description:"For steady_only: it has to pass whether its turn ends now or goes on for up to this many seconds. Lower alerts earlier and is wrong more often. 90 when a new one leaves it out; left out of a change, it stays as it was." error:"a turn can be waited out for 5-180 seconds"`
	SteadyAnywaySeconds *int  `json:"steady_anyway_seconds,omitempty" jsonschema:"minimum=0,maximum=300" jsonschema_description:"For steady_only: count an aircraft that is still turning once it looks to be this many seconds away or less. 0, which a new one that leaves it out gets, is never; left out of a change, it stays as it was." error:"alerting anyway must be 0-300 seconds before"`
	MilitaryOverhead *bool    `json:"military_overhead,omitempty" jsonschema_description:"For hearing and military: a military aircraft whose path crosses the zone counts however high or quiet it is. max_altitude_ft still applies. true when a new one leaves it out; left out of a change, it stays as it was."`
	IgnoreHeight  *bool       `json:"ignore_height,omitempty" jsonschema_description:"For hearing and military: judge how loud an aircraft is only by how far to the side it passes, as if it flew low. Everything that crosses the zone then counts, and much that passes near it. max_altitude_ft still applies. false when a new one leaves it out; left out of a change, it stays as it was."`
	Filter        *zoneFilterFields `json:"filter,omitempty" jsonschema_description:"Alert only about aircraft that match any one entry of any field here, such as military true with classes helicopter for both. It narrows what mode counts: a hearing zone still has to hear them, so use hearing or overhead, not military, to add others to military ones. Every aircraft when a new one leaves it out, or when it is empty ({}). skip_medical is apart from those: it leaves out aircraft that match too. Left out of a change, it stays as it was, and one that is sent replaces all of it."`
	QuietFrom     string      `json:"quiet_from,omitempty" jsonschema_description:"HH:MM. Alerts from here to quiet_to are kept in the history and not sent."`
	QuietTo       string      `json:"quiet_to,omitempty" jsonschema_description:"HH:MM, which may be the next morning."`
	TimeZone      string      `json:"time_zone,omitempty" jsonschema_description:"The time zone of the quiet hours and windows, such as America/New_York."`
	AlertWhen     *string     `json:"alert_when,omitempty" jsonschema:"enum=any,enum=times,enum=started,enum=there" jsonschema_description:"When it alerts. any: any time, which a new one that leaves it out does. times: only for aircraft that reach it in one of windows. started: only while a watch from POST /api/zones/{zone_id}/watch (zones_watch over MCP) is running. there: only while you are there, going by POST /api/location; not for follow zones. Left out of a change, this, windows, watch_minutes and the there_ fields stay as they were. Changing it ends a running watch."`
	Windows       []models.AlertWindow `json:"windows,omitempty" jsonschema_description:"The times for times, 1 to 10. They need time_zone."`
	WatchMinutes  int         `json:"watch_minutes,omitempty" jsonschema:"minimum=0,maximum=1440" jsonschema_description:"How long the page's Go button watches the zone for. 60 when left out. It starts nothing itself." error:"a watch lasts at most 24 hours"`
	ThereOn        *string  `json:"there_on,omitempty" jsonschema:"enum=enter,enum=arrive" jsonschema_description:"For there, when you count as there. enter, the usual: as soon as you cross into the zone. arrive: once you have stayed near its middle. Either way you have left once you are at least 50 m outside. Only read with alert_when, like the three below."`
	ThereDistanceM *float64 `json:"there_distance_m,omitempty" jsonschema:"minimum=10,maximum=5000" jsonschema_description:"For arrive: how near the middle, in meters. 61 (200 feet) when left out." error:"the distance from the middle must be 10-5000 meters"`
	ThereSeconds   *int     `json:"there_seconds,omitempty" jsonschema:"minimum=0,maximum=600" jsonschema_description:"For arrive: how long to stay near it. 10 when left out." error:"the time to stay must be 0-600 seconds"`
	ThereKeepGPS   bool     `json:"there_keep_gps,omitempty" jsonschema_description:"true leaves your follow zones on while you are there too. Otherwise they pause, those of the device that got there and those of any device."`
	Enabled       bool        `json:"enabled" jsonschema_description:"Changing it is for good: it ends a switch from POST /api/zones/{zone_id}/switch (zones_switch over MCP)."`
	Push          bool        `json:"push" jsonschema_description:"Send to your own devices."`
	IPB           bool        `json:"ipb" jsonschema_description:"Send through iPB."`
	Pushover      *bool       `json:"pushover,omitempty" jsonschema_description:"Send through Pushover. Left out of a change, it stays as it was."`
	Urgency       *string     `json:"urgency,omitempty" jsonschema:"enum=quiet,enum=normal,enum=high,enum=emergency" jsonschema_description:"How hard Pushover and iPB try to be noticed. quiet makes no sound, high gets through Pushover's quiet hours, emergency repeats until you acknowledge it or the aircraft has passed. high when a new one leaves it out; left out of a change, it stays as it was."`
	Sound         *string     `json:"sound,omitempty" jsonschema:"maxLength=64" jsonschema_description:"What Pushover plays: an id from GET /api/notifications/pushover/sounds (notifications_pushover_sounds over MCP), or empty for your usual one. A quiet alert plays nothing. Left out of a change, it stays as it was."`
	DeviceID      *string     `json:"device_id,omitempty" jsonschema:"maxLength=64" jsonschema_description:"For follow: go around this one device, by the device_id it sends to POST /api/location. Empty goes around whichever device said last where it is. Left out of a change, it stays as it was."`
	DeviceName    string      `json:"device_name,omitempty" jsonschema:"maxLength=80" jsonschema_description:"What to call that device. Only read with device_id."`
}

// zoneFilterFields is a zone's filter as a request gives it.
type zoneFilterFields struct {
	Military        bool     `json:"military,omitempty" jsonschema_description:"Every military aircraft."`
	Classes         []string `json:"classes,omitempty" jsonschema:"maxItems=30" jsonschema_description:"Classes of aircraft, such as helicopter or tanker: classes in GET /api/zones (zones_list over MCP) has them all, and icon in GET /api/aircraft is an aircraft's. military_helicopter and tandem_helicopter are classes of their own."`
	Types           []string `json:"types,omitempty" jsonschema:"maxItems=20" jsonschema_description:"ICAO aircraft types, such as C17, B74* or CRJ?. * is any characters and ? any one, in any case, here and in the two below."`
	Callsigns       []string `json:"callsigns,omitempty" jsonschema:"maxItems=20" jsonschema_description:"Such as JIA5420, or JIA* for an airline."`
	Registrations   []string `json:"registrations,omitempty" jsonschema:"maxItems=20" jsonschema_description:"Registrations, such as N123AB or N*PD, or aircraft addresses (hex)."`
	SkipMedical     bool     `json:"skip_medical,omitempty" jsonschema_description:"Leave out air ambulances and hospital aircraft, also ones that match an entry. They are known by their registered owner or callsign, so one registered to a trust, a bank or a leasing company can still alert: see skip_hidden_owner."`
	SkipHiddenOwner bool     `json:"skip_hidden_owner,omitempty" jsonschema_description:"With skip_medical, also leave out civilian helicopters registered to a trust, a bank or a leasing company, assuming that they are medical. Some are not. Does nothing without skip_medical."`
}

// filter is the filter asked for. The classes come out in the order of
// flyover.Classes, each once.
func ( fields *zoneFilterFields ) filter() ( filter models.ZoneFilter , refused *refusal ) {
	filter = models.ZoneFilter{ Military: fields.Military , Types: fields.Types , Callsigns: fields.Callsigns , Registrations: fields.Registrations , SkipMedical: fields.SkipMedical , SkipHiddenOwner: fields.SkipHiddenOwner }
	known := flyover.Classes()
	for _ , class := range fields.Classes {
		if slices.Contains( known , class ) == false {
			refused = refuse( fiber.StatusBadRequest , "there is no such class of aircraft" )
			return
		}
	}
	for _ , class := range known {
		if slices.Contains( fields.Classes , class ) { filter.Classes = append( filter.Classes , class ) }
	}
	return
}

// device is the device asked for, nil when the request does not say.
func ( fields *zoneFields ) device() ( device *models.ZoneDevice ) {
	if fields.DeviceID != nil { device = &models.ZoneDevice{ ID: *fields.DeviceID , Name: strings.TrimSpace( fields.DeviceName ) } }
	return
}

// heardFields is the two ways to say how loud counts, as a zone keeps them.
func heardFields( sensitivity *int , heard_above_db *float64 ) ( kept int , db float64 ) {
	kept = models.SensitivityDefault
	if sensitivity != nil { kept = *sensitivity }
	if heard_above_db != nil { db = *heard_above_db }
	return
}

func ( fields *zoneFields ) settings() ( settings models.ZoneSettings , refused *refusal ) {
	settings = models.ZoneSettings{
		Name: fields.Name , Shape: fields.Shape , RadiusM: fields.RadiusM , Points: fields.Points,
		Mode: fields.Mode , LeadMinutes: fields.LeadMinutes,
		MaxAltitudeFt: fields.MaxAltitudeFt , ElevationFt: fields.ElevationFt,
		QuietFrom: fields.QuietFrom , QuietTo: fields.QuietTo , TimeZone: fields.TimeZone,
		Enabled: fields.Enabled , Push: fields.Push , IPB: fields.IPB,
	}
	settings.Sensitivity , settings.HeardAboveDb = heardFields( fields.Sensitivity , fields.HeardAboveDb )
	if fields.SteadyOnly != nil { settings.Turning = *fields.SteadyOnly == false }
	if fields.SteadyTurnSeconds != nil { settings.SteadyTurnSeconds = *fields.SteadyTurnSeconds }
	if fields.SteadyAnywaySeconds != nil { settings.SteadyAnywaySeconds = *fields.SteadyAnywaySeconds }
	if fields.MilitaryOverhead != nil { settings.MilitaryByEar = *fields.MilitaryOverhead == false }
	if fields.IgnoreHeight != nil { settings.IgnoreHeight = *fields.IgnoreHeight }
	if fields.Filter != nil {
		if settings.Filter , refused = fields.Filter.filter(); refused != nil { return }
	}
	if fields.Pushover != nil { settings.Pushover = *fields.Pushover }
	if fields.Urgency != nil { settings.Urgency = *fields.Urgency }
	if fields.Sound != nil { settings.Sound = *fields.Sound }
	if fields.AlertWhen != nil { settings.AlertWhen , settings.Windows , settings.WatchMinutes = *fields.AlertWhen , fields.Windows , fields.WatchMinutes }
	if fields.ThereOn != nil { settings.ThereOn = *fields.ThereOn }
	if fields.ThereDistanceM != nil { settings.ThereDistanceM = *fields.ThereDistanceM }
	settings.ThereSeconds , settings.ThereKeepGPS = models.ThereSecondsUsual , fields.ThereKeepGPS
	if fields.ThereSeconds != nil { settings.ThereSeconds = *fields.ThereSeconds }
	if fields.Shape == models.ShapeCircle {
		if fields.Center == nil {
			refused = refuse( fiber.StatusBadRequest , models.ErrZonePlace.Error() )
			return
		}
		settings.Center = *fields.Center
	}
	if check_err := settings.Check(); check_err != nil { refused = refuse( fiber.StatusBadRequest , check_err.Error() ) }
	return
}

type zoneFilterRow struct {
	Military        bool     `json:"military"`
	Classes         []string `json:"classes"`
	Types           []string `json:"types"`
	Callsigns       []string `json:"callsigns"`
	Registrations   []string `json:"registrations"`
	SkipMedical     bool     `json:"skip_medical"`
	SkipHiddenOwner bool     `json:"skip_hidden_owner"`
}

func ( zoneFilterRow ) APIName() ( name string ) { name = "ZoneFilter"; return }

type zoneRow struct {
	ID            string      `json:"id"`
	Name          string      `json:"name"`
	Shape         string      `json:"shape" jsonschema:"enum=circle,enum=polygon,enum=follow"`
	Center        geo.Point   `json:"center"`
	RadiusM       float64     `json:"radius_m"`
	Points        []geo.Point `json:"points"`
	Mode          string      `json:"mode" jsonschema:"enum=hearing,enum=overhead,enum=military"`
	HeardAboveDb  float64     `json:"heard_above_db" jsonschema_description:"The least estimated level that counts as hearable, in dB."`
	Sensitivity   int         `json:"sensitivity" jsonschema_description:"The round number from 1 to 5 nearest to heard_above_db."`
	LeadMinutes   float64     `json:"lead_minutes"`
	MaxAltitudeFt float64     `json:"max_altitude_ft"`
	ElevationFt   float64     `json:"elevation_ft"`
	SteadyOnly    bool        `json:"steady_only" jsonschema_description:"Whether an aircraft that is turning has to straighten toward the zone, or be coming however the turn ends, before it counts."`
	SteadyTurnSeconds   int   `json:"steady_turn_seconds" jsonschema_description:"For steady_only: how many more seconds the turn might go on."`
	SteadyAnywaySeconds int   `json:"steady_anyway_seconds" jsonschema_description:"For steady_only: an aircraft this many seconds away or less counts while still turning. 0 is never."`
	MilitaryOverhead bool     `json:"military_overhead" jsonschema_description:"Whether a military aircraft that crosses the zone counts however high or quiet it is."`
	IgnoreHeight  bool        `json:"ignore_height" jsonschema_description:"Whether an aircraft's height is left out when judging how loud it is."`
	Filter        zoneFilterRow `json:"filter" jsonschema_description:"Which aircraft it alerts about: those that match any one entry of any field. All of them when every field is empty. Then, with skip_medical, air ambulances and hospital aircraft are left out, and with skip_hidden_owner too, helicopters whose registered owner does not say who flies them."`
	QuietFrom     string      `json:"quiet_from"`
	QuietTo       string      `json:"quiet_to"`
	TimeZone      string      `json:"time_zone"`
	AlertWhen     string      `json:"alert_when" jsonschema:"enum=any,enum=times,enum=started,enum=there" jsonschema_description:"When it alerts: any for any time, times for only in windows, started for only while it is being watched, there for only while you are there."`
	ThereOn        string     `json:"there_on" jsonschema:"enum=enter,enum=arrive" jsonschema_description:"For there: whether crossing into it counts, or only staying near its middle."`
	ThereDistanceM float64    `json:"there_distance_m"`
	ThereSeconds   int        `json:"there_seconds"`
	ThereKeepGPS   bool       `json:"there_keep_gps" jsonschema_description:"Whether your follow zones stay on while you are there."`
	ArrivedAt      *time.Time `json:"arrived_at" jsonschema_description:"For there: since when you have been there, or null when you are not."`
	PausedBy       string     `json:"paused_by" jsonschema_description:"For a follow zone: the id of the zone you are at, which alerts in its place. Empty when it is not paused."`
	Windows       []models.AlertWindow `json:"windows"`
	WatchMinutes  int         `json:"watch_minutes"`
	WatchUntil    *time.Time  `json:"watch_until" jsonschema_description:"When the watch of this zone that is running ends, or null for none."`
	Enabled       bool        `json:"enabled"`
	SwitchAt      *time.Time  `json:"switch_at" jsonschema_description:"When it next switches itself off, or on when it is off. Null for never."`
	SwitchMinutes int         `json:"switch_minutes" jsonschema_description:"How long it was last switched on or off for, to offer again."`
	Push          bool        `json:"push"`
	IPB           bool        `json:"ipb"`
	Pushover      bool        `json:"pushover"`
	Urgency       string      `json:"urgency" jsonschema:"enum=quiet,enum=normal,enum=high,enum=emergency"`
	Sound         string      `json:"sound" jsonschema_description:"What Pushover plays, empty for your usual one."`
	DeviceID      string      `json:"device_id" jsonschema_description:"The one device a follow zone goes around, empty when it goes around whichever said last where it is."`
	DeviceName    string      `json:"device_name"`
	CreatedAt     time.Time   `json:"created_at"`
	// Position is where a zone that follows is now.
	Position *livePosition `json:"position" jsonschema_description:"Where a follow zone is now, or null when that is not known or it does not follow."`
	// Waiting is a zone that follows and does not know where.
	Waiting bool `json:"waiting" jsonschema_description:"True for a follow zone with no position from the last 10 minutes: it is watching nothing."`
}

func ( zoneRow ) APIName() ( name string ) { name = "Zone"; return }

// oneRow is zoneRow for a zone that was not read with the others, which decide
// whether one that follows is paused.
func ( handlers *Handlers ) oneRow( c fiber.Ctx , zone *models.Zone ) ( row zoneRow , err error ) {
	if zone.Shape == models.ShapeFollow {
		zones , list_err := models.ListZones( handlers.store( c ) , zone.UserID )
		if err = list_err; err != nil { return }
		for _ , each := range zones {
			if each.ID == zone.ID { zone.PausedBy = each.PausedBy }
		}
	}
	row = handlers.zoneRow( c , zone )
	return
}

func ( handlers *Handlers ) zoneRow( c fiber.Ctx , zone *models.Zone ) ( row zoneRow ) {
	row = zoneRow{
		ID: zone.ID , Name: zone.Name , Shape: zone.Shape , Center: zone.Center , RadiusM: zone.RadiusM , Points: zone.Points,
		Mode: zone.Mode , HeardAboveDb: zone.HeardAbove() , Sensitivity: zone.SensitivityOr() , LeadMinutes: zone.LeadMinutes,
		MaxAltitudeFt: zone.MaxAltitudeFt , ElevationFt: zone.ElevationFt , SteadyOnly: zone.SteadyOnly(),
		SteadyTurnSeconds: zone.SteadyTurnOr() , SteadyAnywaySeconds: zone.SteadyAnywaySeconds,
		MilitaryOverhead: zone.MilitaryOverhead() , IgnoreHeight: zone.IgnoreHeight,
		Filter: zoneFilterRow{ Military: zone.Filter.Military , Classes: listed( zone.Filter.Classes ) , Types: listed( zone.Filter.Types ) , Callsigns: listed( zone.Filter.Callsigns ) , Registrations: listed( zone.Filter.Registrations ) , SkipMedical: zone.Filter.SkipMedical , SkipHiddenOwner: zone.Filter.SkipHiddenOwner },
		QuietFrom: zone.QuietFrom , QuietTo: zone.QuietTo , TimeZone: zone.TimeZone,
		Enabled: zone.Enabled , Push: zone.Push , IPB: zone.IPB , Pushover: zone.Pushover , Urgency: models.UrgencyOr( zone.Urgency ) , Sound: zone.Sound , CreatedAt: zone.CreatedAt,
		DeviceID: zone.DeviceID , DeviceName: zone.DeviceName,
		AlertWhen: zone.WhenOr() , Windows: zone.Windows , WatchMinutes: zone.WatchMinutesOr(),
		ThereOn: zone.ThereOn , ThereDistanceM: math.Round( zone.ThereDistanceOr() * 10 ) / 10 , ThereSeconds: zone.ThereSeconds , ThereKeepGPS: zone.ThereKeepGPS,
		ArrivedAt: zone.ArrivedAt() , PausedBy: zone.PausedBy,
		SwitchAt: zone.SwitchAt() , SwitchMinutes: zone.SwitchMinutesOr(),
	}
	if zone.WhenOr() != models.WhenThere { row.ThereOn , row.ThereSeconds = models.ThereEnter , models.ThereSecondsUsual }
	if row.Windows == nil { row.Windows = []models.AlertWindow{} }
	if zone.Started( time.Now() ) { row.WatchUntil = zone.WatchUntil }
	if zone.Shape == models.ShapeFollow {
		spot , located := handlers.Live.For( security.ScopeFrom( c ) , zone )
		if located { row.Position = &livePosition{ Point: spot.Point , At: spot.At } }
		row.Waiting = located == false
	}
	if row.Points == nil { row.Points = []geo.Point{} }
	return
}

// livePosition is where the person was last known to be.
type livePosition struct {
	geo.Point
	At time.Time `json:"at"`
}

func ( livePosition ) APIName() ( name string ) { name = "LivePosition"; return }

type zonesReply struct {
	Zones    []zoneRow     `json:"zones"`
	Position *livePosition `json:"position" jsonschema_description:"Where you last said you were, or null once that is over 10 minutes old."`
	// ElevationLookup is whether POST /api/elevation is switched on.
	ElevationLookup bool `json:"elevation_lookup"`
	// PlaceSearch is whether POST /api/places/search is.
	PlaceSearch     bool `json:"place_search" jsonschema_description:"Whether POST /api/places/search is switched on."`
	// PlaceProvider decides the base map too.
	PlaceProvider   string `json:"place_provider" jsonschema_description:"The service that finds places for you, empty when searching is off. With google, what it finds may only be shown on Google's map."`
	PlaceSuggest    bool `json:"place_suggest" jsonschema_description:"Whether that service suggests places while you type."`
	Classes         []string `json:"classes" jsonschema_description:"Every class of aircraft a zone's filter can be for."`
	ClassGroups     []flyover.ClassGroup `json:"class_groups" jsonschema_description:"The same classes, in groups to choose from."`
	Max             int  `json:"max" jsonschema_description:"The most zones one person may have."`
	Paged
}

// mySpot is the signed-in person's fresh position.
func ( handlers *Handlers ) mySpot( c fiber.Ctx ) ( spot flyover.Spot , ok bool ) {
	spot , ok = handlers.Live.Get( security.ScopeFrom( c ) , security.UserFrom( c ).ID )
	return
}

// listZones is the signed-in person's own.
//
// @route("GET /api/zones", summary="List your zones",
//     tag="Flyovers",
//     description="The places you watch, by name, and where you last said you were. Nobody else can see them.",
//     mcp="zones_list", read_only=True,
// )
func ( handlers *Handlers ) listZones( c fiber.Ctx , in *Page ) ( reply *zonesReply , err error ) {
	zones , err := models.ListZones( handlers.store( c ) , security.UserFrom( c ).ID )
	if err != nil { return }
	provider , err := handlers.placeProvider( c )
	if err != nil { return }
	spot , located := handlers.mySpot( c )
	rows := []zoneRow{}
	for _ , zone := range zones { rows = append( rows , handlers.zoneRow( c , zone ) ) }
	reply = &zonesReply{ ElevationLookup: handlers.cfg().Flyover.ElevationURL != "" , PlaceSearch: provider != nil , Classes: flyover.Classes() , ClassGroups: flyover.ClassGroups , Max: models.MaxZonesPerUser }
	if provider != nil { reply.PlaceProvider , reply.PlaceSuggest = provider.Name , provider.Suggests( handlers.cfg().Flyover ) }
	reply.Zones , reply.Paged = cutPage( rows , *in )
	if located { reply.Position = &livePosition{ Point: spot.Point , At: spot.At } }
	return
}

type hearableRequest struct {
	Kind       string  `json:"kind" query:"kind" jsonschema:"enum=fighter,enum=military_heavy,enum=heavy,enum=airliner,enum=regional,enum=business_jet,enum=turboprop,enum=helicopter,enum=piston,enum=quiet" jsonschema_description:"What the aircraft sounds like: kind in GET /api/aircraft (aircraft_list over MCP)."`
	AltitudeFt float64 `json:"altitude_ft" query:"altitude_ft" jsonschema:"minimum=-1500,maximum=100000" jsonschema_description:"Its height above sea level." error:"the altitude must be -1500 to 100000 feet"`
	Civilian   bool    `json:"civilian,omitempty" query:"civilian" jsonschema_description:"True for an aircraft that is not military: zones that only count military ones are then left out."`
	Hex        string  `json:"hex,omitempty" query:"hex" jsonschema:"maxLength=16" jsonschema_description:"The aircraft's hex, for a real one: zones whose filter leaves it out are then left out."`
	Typical    bool    `json:"typical,omitempty" query:"typical" jsonschema_description:"True for an example and not a real aircraft: a zone with a lower height limit is then measured at that limit, not left out."`
}

// subject is the aircraft a request is about, nil when it names none that is in
// sight.
func ( handlers *Handlers ) subject( c fiber.Ctx , in *hearableRequest ) ( aircraft *adsb.Aircraft , err error ) {
	if in.Hex == "" { return }
	prefs , err := models.GetFlyoverPrefs( handlers.store( c ) , security.UserFrom( c ).ID )
	if err != nil { return }
	for _ , each := range handlers.Feed.Aircraft( flyover.ChoiceOf( prefs ) ) {
		if strings.EqualFold( each.Hex , in.Hex ) { aircraft = &each }
	}
	return
}

// skips is whether a zone is not for the aircraft of a request, wherever
// it flies.
func ( in *hearableRequest ) skips( zone *models.Zone , aircraft *adsb.Aircraft ) ( result bool ) {
	result = in.Civilian && ( zone.Mode == models.ModeMilitary || zone.Filter.OnlyMilitary() )
	if aircraft != nil && flyover.Unwanted( zone , aircraft ) != "" { result = true }
	return
}

type zoneHearableRow struct {
	hearableRow
	ZoneID string `json:"zone_id"`
}

func ( zoneHearableRow ) APIName() ( name string ) { name = "ZoneHearableArea"; return }

type zonesHearableReply struct {
	Areas []zoneHearableRow `json:"areas" jsonschema_description:"One for each switched-on zone that could hear it. Zones for only directly overhead, and those it is too high for, are left out."`
}

// @route("GET /api/zones/hearable", summary="Where an aircraft counts as hearable from your zones",
//     tag="Flyovers",
//     description="The outline around each of your zones inside which that kind of aircraft, at that height, is estimated to be loud enough to count. The lower it flies, the wider it is.",
//     mcp="zones_hearable", read_only=True,
// )
func ( handlers *Handlers ) zonesHearable( c fiber.Ctx , in *hearableRequest ) ( reply *zonesHearableReply , err error ) {
	zones , err := models.ListZones( handlers.store( c ) , security.UserFrom( c ).ID )
	if err != nil { return }
	aircraft , err := handlers.subject( c , in )
	if err != nil { return }
	reply = &zonesHearableReply{ Areas: []zoneHearableRow{} }
	for _ , zone := range zones {
		if zone.Enabled == false || in.skips( zone , aircraft ) { continue }
		spot , known := handlers.Live.For( security.ScopeFrom( c ) , zone )
		wanted , ok := flyover.WantedFor( zone , spot , known )
		if ok == false { continue }
		area , heard := hearableFrom( &wanted , in.Kind , in.AltitudeFt , in.Typical )
		if heard == false { continue }
		reply.Areas = append( reply.Areas , zoneHearableRow{ ZoneID: zone.ID , hearableRow: area } )
	}
	return
}

// hearableFrom is where a kind of aircraft at a height counts as heard from a
// place. typical lowers the height to the place's own limit.
func hearableFrom( wanted *flyover.Wanted , kind string , altitude_ft float64 , typical bool ) ( area hearableRow , ok bool ) {
	if typical && wanted.MaxAltitudeFt > 0 { altitude_ft = min( altitude_ft , wanted.MaxAltitudeFt ) }
	reach_m , ok := wanted.Hearable( kind , altitude_ft )
	if ok == false { return }
	area.ReachM = math.Round( reach_m )
	for _ , point := range wanted.Shape.Grown( reach_m ) { area.Outline = append( area.Outline , rounded( point ) ) }
	return
}

// hearablePreviewRequest is the part of a zone's settings that decides where
// it hears, and the aircraft.
type hearablePreviewRequest struct {
	hearableRequest
	Shape         string      `json:"shape" jsonschema:"enum=circle,enum=polygon,enum=follow" jsonschema_description:"As for POST /api/zones."`
	Center        geo.Point   `json:"center,omitzero" jsonschema_description:"The middle of a circle."`
	RadiusM       float64     `json:"radius_m,omitempty" jsonschema:"minimum=0,maximum=80000" error:"the radius must be at most 80 km"`
	Points        []geo.Point `json:"points,omitempty" jsonschema:"maxItems=100" error:"a polygon needs 3-100 corners, no more than 120 km from its middle"`
	DeviceID      string      `json:"device_id,omitempty" jsonschema:"maxLength=64" jsonschema_description:"For follow: the device it goes around, empty for whichever said last where it is."`
	Mode          string      `json:"mode" jsonschema:"enum=hearing,enum=overhead,enum=military"`
	HeardAboveDb  *float64    `json:"heard_above_db,omitempty" jsonschema:"minimum=20,maximum=90" jsonschema_description:"As for POST /api/zones." error:"the level must be 20-90 dB"`
	Sensitivity   *int        `json:"sensitivity,omitempty" jsonschema:"minimum=1,maximum=5" jsonschema_description:"As for POST /api/zones." error:"sensitivity must be 1-5"`
	MaxAltitudeFt float64     `json:"max_altitude_ft,omitempty" jsonschema:"minimum=0,maximum=100000" jsonschema_description:"Above sea level. 0 is no limit." error:"the highest altitude must be 0 to 100000 feet"`
	ElevationFt   float64     `json:"elevation_ft,omitempty" jsonschema:"minimum=-1500,maximum=30000" error:"the ground height must be -1500 to 30000 feet"`
	IgnoreHeight  bool        `json:"ignore_height,omitempty" jsonschema_description:"As for POST /api/zones."`
	Filter        zoneFilterFields `json:"filter,omitzero" jsonschema_description:"As for POST /api/zones."`
}

type hearablePreviewReply struct {
	Area *hearableRow `json:"area" jsonschema_description:"Null when it does not count as hearable from there, or the place is not known."`
}

// @route("POST /api/zones/hearable/preview", summary="Where an aircraft would count as hearable from a zone that is not saved",
//     tag="Flyovers",
//     description="Like GET /api/zones/hearable, for settings that are still being chosen. Nothing is saved.",
//     mcp="zones_hearable_preview", read_only=True,
// )
func ( handlers *Handlers ) zonesHearablePreview( c fiber.Ctx , in *hearablePreviewRequest ) ( reply *hearablePreviewReply , err error ) {
	settings := models.ZoneSettings{
		Name: "preview" , Shape: in.Shape , Center: in.Center , RadiusM: in.RadiusM , Points: in.Points,
		Mode: in.Mode , LeadMinutes: 1 , MaxAltitudeFt: in.MaxAltitudeFt , ElevationFt: in.ElevationFt , IgnoreHeight: in.IgnoreHeight,
	}
	settings.Sensitivity , settings.HeardAboveDb = heardFields( in.Sensitivity , in.HeardAboveDb )
	filter , refused := in.Filter.filter()
	if refused != nil {
		err = refused
		return
	}
	settings.Filter = filter
	if check_err := settings.Check(); check_err != nil {
		err = refuse( fiber.StatusBadRequest , check_err.Error() )
		return
	}
	zone := &models.Zone{ UserID: security.UserFrom( c ).ID , ZoneSettings: settings , DeviceID: in.DeviceID }
	reply = &hearablePreviewReply{}
	aircraft , err := handlers.subject( c , &in.hearableRequest )
	if err != nil {
		reply = nil
		return
	}
	if in.skips( zone , aircraft ) { return }
	spot , known := handlers.Live.For( security.ScopeFrom( c ) , zone )
	wanted , ok := flyover.WantedFor( zone , spot , known )
	if ok == false { return }
	if area , heard := hearableFrom( &wanted , in.Kind , in.AltitudeFt , in.Typical ); heard { reply.Area = &area }
	return
}

// zoneRefusal answers the ways a change to a zone can be refused.
func zoneRefusal( cause error ) ( err error ) {
	switch {
	case errors.Is( cause , db.ErrNotFound ):
		err = refuse( fiber.StatusNotFound , "no such zone" )
	case errors.Is( cause , models.ErrZoneLimit ):
		err = refuse( fiber.StatusConflict , cause.Error() )
	default:
		err = cause
	}
	return
}

func ( handlers *Handlers ) zonesChanged( c fiber.Ctx ) {
	handlers.Changes.Tell( security.ScopeFrom( c ) , zoneTopic )
}

type createZoneRequest struct {
	zoneFields
}

// @route("POST /api/zones", summary="Create a zone",
//     tag="Flyovers", status=201, errors=(409,),
//     description="Watch a place: you are alerted before an aircraft passes over it, or close enough to hear.",
//     mcp="zones_create",
// )
func ( handlers *Handlers ) createZone( c fiber.Ctx , in *createZoneRequest ) ( reply *zoneRow , err error ) {
	settings , refused := in.settings()
	if refused != nil {
		err = refused
		return
	}
	device := models.ZoneDevice{}
	if asked := in.device(); asked != nil { device = *asked }
	zone , create_err := models.CreateZone( handlers.store( c ) , security.UserFrom( c ).ID , settings , device )
	if create_err != nil {
		err = zoneRefusal( create_err )
		return
	}
	handlers.zonesChanged( c )
	row , err := handlers.oneRow( c , zone )
	if err == nil { reply = &row }
	return
}

type updateZoneRequest struct {
	zoneIDPath
	zoneFields
}

// @route("POST /api/zones/{zone_id}", summary="Change a zone",
//     tag="Flyovers", errors=(404,),
//     description="Replaces every setting of the zone, so send them all. Left out, the hearing level, steady_only and the two numbers that go with it, military_overhead, ignore_height, filter, pushover, urgency, sound, alert_when and device_id stay as they were.",
//     mcp="zones_update",
// )
func ( handlers *Handlers ) updateZone( c fiber.Ctx , in *updateZoneRequest ) ( reply *zoneRow , err error ) {
	settings , refused := in.settings()
	if refused != nil {
		err = refused
		return
	}
	zone , update_err := models.UpdateZone( handlers.store( c ) , security.UserFrom( c ).ID , in.ZoneID , settings , in.device() , models.Keep{ Pushover: in.Pushover == nil , Urgency: in.Urgency == nil , Sound: in.Sound == nil , When: in.AlertWhen == nil , Steady: in.SteadyOnly == nil , SteadyTurn: in.SteadyTurnSeconds == nil , SteadyAnyway: in.SteadyAnywaySeconds == nil , MilitaryOverhead: in.MilitaryOverhead == nil , IgnoreHeight: in.IgnoreHeight == nil , Filter: in.Filter == nil , Heard: in.Sensitivity == nil && in.HeardAboveDb == nil } )
	if update_err != nil {
		err = zoneRefusal( update_err )
		return
	}
	handlers.zonesChanged( c )
	row , err := handlers.oneRow( c , zone )
	if err == nil { reply = &row }
	return
}

type watchZoneRequest struct {
	zoneIDPath
	Minutes int `json:"minutes" jsonschema:"minimum=0,maximum=525600" jsonschema_description:"How long to watch from now, up to 365 days. 0 stops." error:"a watch lasts at most 365 days"`
}

// @route("POST /api/zones/{zone_id}/watch", summary="Watch a zone for a while",
//     tag="Flyovers", errors=(404,),
//     description="For that long, the zone alerts about every aircraft that reaches it, whatever its alert_when says, and in quiet hours. Then it goes back to its settings by itself. A zone that is switched off stays off. The server does the watching: no page needs to stay open, except for a zone that follows you. Starting again replaces the time that was left.",
//     mcp="zones_watch",
// )
func ( handlers *Handlers ) watchZone( c fiber.Ctx , in *watchZoneRequest ) ( reply *zoneRow , err error ) {
	zone , watch_err := models.WatchZone( handlers.store( c ) , security.UserFrom( c ).ID , in.ZoneID , time.Duration( in.Minutes ) * time.Minute , time.Now() )
	if watch_err != nil {
		err = zoneRefusal( watch_err )
		return
	}
	handlers.zonesChanged( c )
	row , err := handlers.oneRow( c , zone )
	if err == nil { reply = &row }
	return
}

type switchZoneRequest struct {
	zoneIDPath
	Enabled bool `json:"enabled" jsonschema_description:"true turns it on for that long, false off."`
	Minutes int  `json:"minutes" jsonschema:"minimum=1,maximum=525600" jsonschema_description:"How long from now, up to 365 days." error:"the time must be 1 minute to 365 days"`
}

// @route("POST /api/zones/{zone_id}/switch", summary="Turn a zone on or off for a while",
//     tag="Flyovers", errors=(404,),
//     description="After that long it goes back by itself to what it would have been: a zone that is on until five and is turned off for half an hour comes back on, and still goes off at five. A zone whose alert_when is times or started alerts about everything while it is turned on this way, in quiet hours too. switch_at says when it goes back; for started, watch_until does.",
//     mcp="zones_switch",
// )
func ( handlers *Handlers ) switchZone( c fiber.Ctx , in *switchZoneRequest ) ( reply *zoneRow , err error ) {
	zone , switch_err := models.SwitchZone( handlers.store( c ) , security.UserFrom( c ).ID , in.ZoneID , in.Enabled , time.Duration( in.Minutes ) * time.Minute , time.Now() )
	if switch_err != nil {
		err = zoneRefusal( switch_err )
		return
	}
	handlers.zonesChanged( c )
	row , err := handlers.oneRow( c , zone )
	if err == nil { reply = &row }
	return
}

type zoneIDRequest struct {
	zoneIDPath
}

// @route("POST /api/zones/{zone_id}/delete", summary="Delete a zone",
//     tag="Flyovers", errors=(404,),
//     description="It can be put back for 10 minutes.",
//     mcp="zones_delete", destructive=True,
// )
func ( handlers *Handlers ) deleteZone( c fiber.Ctx , in *zoneIDRequest ) ( reply *okReply , err error ) {
	if delete_err := models.DeleteZone( handlers.store( c ) , security.UserFrom( c ).ID , in.ZoneID ); delete_err != nil {
		err = zoneRefusal( delete_err )
		return
	}
	handlers.zonesChanged( c )
	reply = &okReply{ Ok: true }
	return
}

// @route("POST /api/zones/{zone_id}/restore", summary="Put a deleted zone back",
//     tag="Flyovers", errors=(403,404,409),
//     description="Undoes a delete from the last 10 minutes.",
//     mcp="zones_restore",
// )
func ( handlers *Handlers ) restoreZone( c fiber.Ctx , in *zoneIDRequest ) ( reply *okReply , err error ) {
	restore_err := models.RestoreZone( handlers.store( c ) , security.UserFrom( c ).ID , in.ZoneID )
	switch {
	case restore_err == nil:
		handlers.zonesChanged( c )
		reply = &okReply{ Ok: true }
	case errors.Is( restore_err , models.ErrZoneLimit ) , errors.Is( restore_err , db.ErrNotFound ):
		err = zoneRefusal( restore_err )
	default:
		err = restoreRefusal( restore_err )
	}
	return
}

type locationRequest struct {
	geo.Point
	DeviceID  string   `json:"device_id,omitempty" jsonschema:"maxLength=64" jsonschema_description:"Which of your devices this is: any id it keeps for itself. Zones with the same device_id go around it, and nothing else moves them."`
	AltitudeM *float64 `json:"altitude_m,omitempty" jsonschema:"minimum=-500,maximum=10000" jsonschema_description:"Your height above sea level in meters, if known." error:"the altitude must be -500 to 10000 meters"`
	AccuracyM *float64 `json:"accuracy_m,omitempty" jsonschema:"minimum=0,maximum=100000000" jsonschema_description:"How far off the position may be, in meters, if known. One that may be more than 200 m off never says that you got to a zone or left it."`
	CheckOnly bool     `json:"check_only,omitempty" jsonschema_description:"Only see whether you got to a zone or left one, for zones whose alert_when is there. The position is not kept, and your follow zones stay where they are."`
}

type locationReply struct {
	Ok       bool   `json:"ok"`
	ZoneID   string `json:"zone_id" jsonschema_description:"The zone this device is at, of those whose alert_when is there. Empty for none."`
	ZoneName string `json:"zone_name"`
	Arrived  bool   `json:"arrived" jsonschema_description:"Whether it only just got there, by this position."`
}

// setLocation keeps the position in memory and nowhere else: not in the
// database, and not in the log.
//
// @route("POST /api/location", summary="Say where you are",
//     tag="Flyovers",
//     description="Moves your follow zones here for the next 10 minutes. Only each device's latest position is kept, in memory. "
//         "Zones whose alert_when is there switch on when it shows you there, and off when it shows you have left. Send it again as you move: the web page does while it is open, and a phone's own automation can with an API key.",
//     mcp="location_set",
// )
func ( handlers *Handlers ) setLocation( c fiber.Ctx , in *locationRequest ) ( reply *locationReply , err error ) {
	if in.Point.Valid() == false {
		err = refuse( fiber.StatusBadRequest , "lat must be -90 to 90 and lon -180 to 180" )
		return
	}
	spot := flyover.Spot{ Point: in.Point , At: time.Now() }
	accuracy_m := 0.0
	if in.AccuracyM != nil { accuracy_m = *in.AccuracyM }
	if reply , err = handlers.arrive( c , in.DeviceID , in.Point , accuracy_m ); err != nil || in.CheckOnly { return }
	if in.AltitudeM != nil { spot.ElevationFt , spot.HasElevation = *in.AltitudeM / geo.MetersPerFt , true }
	_ , located := handlers.mySpot( c )
	handlers.Live.Set( security.ScopeFrom( c ) , security.UserFrom( c ).ID , in.DeviceID , spot )
	// A device has a zone that the person's other devices show.
	if located == false || in.DeviceID != "" { handlers.zonesChanged( c ) }
	return
}

// arrive switches zones over when the position says that the person has got to
// one of them, or has left it.
func ( handlers *Handlers ) arrive( c fiber.Ctx , device string , point geo.Point , accuracy_m float64 ) ( reply *locationReply , err error ) {
	store , user_id := handlers.store( c ) , security.UserFrom( c ).ID
	zones , err := models.ListZones( store , user_id )
	if err != nil { return }
	now := time.Now()
	move := handlers.Arrivals.Look( security.ScopeFrom( c ) , user_id , device , point , accuracy_m , zones , now )
	answer := &locationReply{ Ok: true , Arrived: move.Arrived }
	if move.At != nil { answer.ZoneID , answer.ZoneName = move.At.ID , move.At.Name }
	if move.Changed {
		if err = models.MoveArrivals( store , user_id , device , answer.ZoneID , move.Silent , now ); err != nil { return }
		handlers.zonesChanged( c )
	}
	reply = answer
	return
}

type leaveZoneRequest struct {
	zoneIDPath
}

// @route("POST /api/zones/{zone_id}/leave", summary="Say that you have left a zone",
//     tag="Flyovers", errors=(404,),
//     description="For a zone whose alert_when is there: it stops alerting, and your follow zones carry on, as if a position had shown you leaving. While positions still come from inside, it stays off until they have shown you leave and come back.",
//     mcp="zones_leave",
// )
func ( handlers *Handlers ) leaveZone( c fiber.Ctx , in *leaveZoneRequest ) ( reply *zoneRow , err error ) {
	zone , leave_err := models.LeaveZone( handlers.store( c ) , security.UserFrom( c ).ID , in.ZoneID , time.Now() )
	if leave_err != nil {
		err = zoneRefusal( leave_err )
		return
	}
	handlers.zonesChanged( c )
	row , err := handlers.oneRow( c , zone )
	if err == nil { reply = &row }
	return
}

type forgetLocationRequest struct {
	DeviceID string `json:"device_id,omitempty" jsonschema:"maxLength=64" jsonschema_description:"Forget only this device's position. Left out, all of them."`
}

// @route("POST /api/location/forget", summary="Stop following you",
//     tag="Flyovers",
//     description="Forgets where your devices are, or one of them. The follow zones around them wait until you send another position.",
//     mcp="location_forget",
// )
func ( handlers *Handlers ) forgetLocation( c fiber.Ctx , in *forgetLocationRequest ) ( reply *okReply , err error ) {
	if in.DeviceID == "" {
		handlers.Live.ForgetAll( security.ScopeFrom( c ) , security.UserFrom( c ).ID )
	} else { handlers.Live.Forget( security.ScopeFrom( c ) , security.UserFrom( c ).ID , in.DeviceID ) }
	handlers.zonesChanged( c )
	reply = &okReply{ Ok: true }
	return
}

type elevationRequest struct {
	geo.Point
}

type elevationReply struct {
	ElevationFt float64 `json:"elevation_ft"`
}

// lookUpElevation asks for a point rounded to about 1 km, so the service is
// not told the place itself.
//
// @route("POST /api/elevation", summary="Look up the ground's height",
//     tag="Flyovers", errors=(404,),
//     description="Feet above sea level, for a zone's elevation_ft. Asks the service in flyover.elevation_url, for a point rounded to about 1 km.",
//     mcp="elevation_lookup", read_only=True,
// )
func ( handlers *Handlers ) lookUpElevation( c fiber.Ctx , in *elevationRequest ) ( reply *elevationReply , err error ) {
	address := handlers.cfg().Flyover.ElevationURL
	if address == "" {
		err = refuse( fiber.StatusNotFound , "looking up ground heights is switched off" )
		return
	}
	if in.Point.Valid() == false {
		err = refuse( fiber.StatusBadRequest , "lat must be -90 to 90 and lon -180 to 180" )
		return
	}
	feet , look_err := flyover.Elevation( address , in.Point )
	if look_err != nil {
		err = refuse( fiber.StatusNotFound , "the ground height could not be looked up" )
		return
	}
	reply = &elevationReply{ ElevationFt: feet }
	return
}
