package routes

import (
	math "math"
	sort "sort"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	adsb "flyovernotifier/server/adsb"
	db "flyovernotifier/server/db"
	flights "flyovernotifier/server/flights"
	flyover "flyovernotifier/server/flyover"
	geo "flyovernotifier/server/geo"
	models "flyovernotifier/server/models"
	security "flyovernotifier/server/security"
)

// pathAhead is how far a predicted path is drawn.
const pathAhead = 4 * time.Minute

type passRow struct {
	ZoneID          string  `json:"zone_id"`
	ZoneName        string  `json:"zone_name"`
	StartsInSeconds int     `json:"starts_in_seconds" jsonschema_description:"Until it first counts: crosses the edge, or can be heard."`
	PassInSeconds   int     `json:"pass_in_seconds" jsonschema_description:"Until it is nearest."`
	DistanceM       float64 `json:"distance_m" jsonschema_description:"How far to the side it passes. 0 is over the zone."`
	AltitudeFt      float64 `json:"altitude_ft"`
	Overhead        bool    `json:"overhead"`
}

func ( passRow ) APIName() ( name string ) { name = "FlyoverPass"; return }

// skipRow is why a zone the path crosses is not due an alert.
type skipRow struct {
	ZoneID        string  `json:"zone_id"`
	ZoneName      string  `json:"zone_name"`
	Reason        string  `json:"reason" jsonschema:"enum=quiet,enum=too_high,enum=civilian,enum=medical,enum=hidden_owner,enum=filter,enum=times,enum=turning,enum=later" jsonschema_description:"quiet: estimated too quiet to count. too_high: above the zone's height limit. civilian: the zone is for military aircraft only. medical: it is an air ambulance or a hospital's, and the zone leaves those out. hidden_owner: it is a helicopter registered to a trust, a bank or a leasing company, and the zone takes those for medical ones. filter: the zone's filter leaves this aircraft out. times: the zone does not alert at that time. turning: it is turning and may not come. later: it is further off than the warning time. The last two can still become a pass."`
	LoudestDb     float64 `json:"loudest_db" jsonschema_description:"A rough estimate of how loud it is at most while over the zone."`
	HeardAboveDb  float64 `json:"heard_above_db" jsonschema_description:"The least the zone counts as hearable."`
	AltitudeFt    float64 `json:"altitude_ft"`
	MaxAltitudeFt float64 `json:"max_altitude_ft" jsonschema_description:"The zone's height limit, 0 for none."`
	LeadMinutes   float64 `json:"lead_minutes" jsonschema_description:"The zone's warning time."`
}

func ( skipRow ) APIName() ( name string ) { name = "FlyoverSkip"; return }

// crossingRow is one place a path meets a zone's outline.
type crossingRow struct {
	geo.Point
	ZoneID     string  `json:"zone_id"`
	ZoneName   string  `json:"zone_name"`
	InSeconds  int     `json:"in_seconds"`
	AltitudeFt float64 `json:"altitude_ft"`
	Entering   bool    `json:"entering" jsonschema_description:"True going into the zone, false coming out."`
}

func ( crossingRow ) APIName() ( name string ) { name = "PathCrossing"; return }

// nearestRow is where a path comes closest to the caller.
type nearestRow struct {
	geo.Point
	InSeconds  int     `json:"in_seconds"`
	AltitudeFt float64 `json:"altitude_ft"`
	DistanceM  float64 `json:"distance_m"`
}

func ( nearestRow ) APIName() ( name string ) { name = "PathNearest"; return }

type aircraftRow struct {
	Hex          string      `json:"hex"`
	Name         string      `json:"name" jsonschema_description:"The callsign, else the registration, else the 24-bit address."`
	Registration string      `json:"registration"`
	Type         string      `json:"type"`
	Description  string      `json:"description"`
	Kind         string      `json:"kind" jsonschema_description:"What it probably sounds like, such as helicopter or airliner."`
	Icon         string      `json:"icon" jsonschema_description:"The class of aircraft it looks like, for drawing it: airliner, fighter, helicopter and so on. unknown when nothing says."`
	Military     bool        `json:"military"`
	Lat          float64     `json:"lat"`
	Lon          float64     `json:"lon"`
	AltitudeFt   *float64    `json:"altitude_ft" jsonschema_description:"Above sea level, or null when it reports none."`
	OnGround     bool        `json:"on_ground"`
	SpeedKt      float64     `json:"speed_kt"`
	TrackDeg     float64     `json:"track_deg"`
	RateFpm      float64     `json:"rate_fpm"`
	AgeSeconds   int         `json:"age_seconds"`
	Source       string      `json:"source"`
	Passes       []passRow   `json:"passes" jsonschema_description:"Your zones it is predicted to pass, within their warning times and when they alert."`
	Skips        []skipRow   `json:"skips" jsonschema_description:"Your switched-on zones its path crosses without being due an alert, and why."`
	Path         []geo.Point `json:"path" jsonschema_description:"Where it is expected to go in the next 4 minutes, as the corners of a line. Empty when it is on the ground, or does not report enough to tell."`
	Crossings    []crossingRow `json:"crossings" jsonschema_description:"Every place the path crosses the edge of one of your switched-on zones, whether or not it would alert."`
	Nearest      *nearestRow `json:"nearest" jsonschema_description:"Where the path comes closest to where you last said you are, when that is ahead of it and within 5 km. Null otherwise."`
	PlaneAlertIDs []string `json:"plane_alert_ids" jsonschema_description:"With map_id: which plane alerts on that map this aircraft matches, wherever it is, or near its airport for one about an airport."`

	aircraft adsb.Aircraft
}

func ( aircraftRow ) APIName() ( name string ) { name = "Aircraft"; return }

// creditRow is the thanks every source asks for.
type creditRow struct {
	Name    string `json:"name"`
	Website string `json:"website"`
	License string `json:"license"`
}

func ( creditRow ) APIName() ( name string ) { name = "DataCredit"; return }

type aircraftReply struct {
	Aircraft []aircraftRow `json:"aircraft"`
	// Complete and Looking are about the box asked for.
	Complete bool `json:"complete" jsonschema_description:"False when the box is too large to show everything in it: aircraft far from its middle, or the paths, are left out."`
	Looking  bool `json:"looking" jsonschema_description:"True until a source has answered about the whole box for the first time. Ask again in a second or two."`
	Credits  []creditRow   `json:"credits" jsonschema_description:"Where these positions came from. Show this wherever you show them."`
	// Working is false when no source has answered about some area lately.
	Working bool `json:"working" jsonschema_description:"False when no source has answered for a minute: aircraft may be missing."`
}

const (
	// aircraftMost is how many aircraft one answer has, nearest the middle of
	// the box first, and pathsMost how many of them can be drawn with their
	// paths before those are left out of all but the ones that will reach a
	// zone or the caller.
	aircraftMost = 1500
	pathsMost    = 600
)

type listAircraftRequest struct {
	South *float64 `json:"south,omitempty" query:"south" jsonschema:"minimum=-90,maximum=90" jsonschema_description:"With west, north and east: the part of the map to show, instead of what is around you and your zones. Positions there are then looked for, for 20 seconds after you last asked."`
	West  *float64 `json:"west,omitempty" query:"west" jsonschema:"minimum=-180,maximum=180" jsonschema_description:"More than east when the box crosses the 180th meridian."`
	North *float64 `json:"north,omitempty" query:"north" jsonschema:"minimum=-90,maximum=90"`
	East  *float64 `json:"east,omitempty" query:"east" jsonschema:"minimum=-180,maximum=180"`
	View  string   `json:"view,omitempty" query:"view" jsonschema:"maxLength=32" jsonschema_description:"Any word, to tell apart several boxes you are watching at once: up to 3."`
	MapID string   `json:"map_id,omitempty" query:"map_id" jsonschema:"maxLength=64" jsonschema_description:"One of your maps, from GET /api/saved-maps (saved_maps_list over MCP): plane_alert_ids then says which aircraft its plane alerts pick out. Its zones do not change the answer."`
}

// box is the part of the map asked for, nil for none.
func ( in *listAircraftRequest ) box() ( box *flyover.Box , refused *refusal ) {
	given := 0
	for _ , side := range []*float64{ in.South , in.West , in.North , in.East } {
		if side != nil { given++ }
	}
	if given == 0 { return }
	if given == 4 { box = &flyover.Box{ South: *in.South , West: *in.West , North: *in.North , East: *in.East } }
	if box == nil || box.Valid() == false { refused = refuse( fiber.StatusBadRequest , "south, west, north and east must all be given, with south below north" ) }
	return
}

// listAircraft shows what is in the box the caller is looking at, or without
// one what is near them and their own zones. Where anyone else looks or has
// zones is never said.
//
// @route("GET /api/aircraft", summary="Aircraft on the map, or around you and your zones",
//     tag="Flyovers",
//     description="With south, west, north and east: every aircraft in that box, wherever it is, and any other that is on its way to one of your zones. Without: every aircraft near enough to reach one of your switched-on zones, or within 40 nautical miles of where you last said you are, nearest first. Each has its expected path, where that crosses your zones, and the zones it is predicted to pass. Only positions from your sources are used: see GET /api/sources.",
//     mcp="aircraft_list", read_only=True,
// )
func ( handlers *Handlers ) listAircraft( c fiber.Ctx , in *listAircraftRequest ) ( reply *aircraftReply , err error ) {
	box , refused := in.box()
	if refused != nil {
		err = refused
		return
	}
	zones , err := models.ListZones( handlers.store( c ) , security.UserFrom( c ).ID )
	if err != nil { return }
	prefs , err := models.GetFlyoverPrefs( handlers.store( c ) , security.UserFrom( c ).ID )
	if err != nil { return }
	look := aircraftLook{ box: box , choice: flyover.ChoiceOf( prefs ) }
	look.spot , look.located = handlers.mySpot( c )
	for _ , zone := range zones {
		if zone.Enabled == false { continue }
		around , known := handlers.Live.For( security.ScopeFrom( c ) , zone )
		look.watch( zone , around , known )
	}
	picks := planePicks{}
	if in.MapID != "" {
		if picks , err = handlers.mapPicks( c , in.MapID ); err != nil { return }
	}
	if box != nil {
		shown , _ := box.Areas()
		handlers.Views.Look( security.ScopeFrom( c ) , security.UserFrom( c ).ID , in.View , shown )
	}
	reply = handlers.aircraftIn( &look )
	for index := range reply.Aircraft { reply.Aircraft[ index ].PlaneAlertIDs = picks.of( &reply.Aircraft[ index ].aircraft ) }
	return
}

// planePick is one plane alert on a map. A map picks out every aircraft that
// matches, not only those near a zone: near which zone would say where a zone
// that follows someone is.
type planePick struct {
	alert  *models.PlaneAlert
	places []flyover.PlanePlace
}

type planePicks []planePick

func picksOf( alerts []*models.PlaneAlert ) ( picks planePicks ) {
	for _ , alert := range alerts {
		pick := planePick{ alert: alert }
		if alert.Airport != nil { pick.places = flyover.PlacesFor( alert , nil , nil ) }
		picks = append( picks , pick )
	}
	return
}

// of is the plane alerts that pick an aircraft out.
func ( picks planePicks ) of( aircraft *adsb.Aircraft ) ( ids []string ) {
	ids = []string{}
	for _ , pick := range picks {
		if flyover.Chosen( &pick.alert.PlaneAlertSettings , aircraft ) == false { continue }
		if pick.alert.Airport != nil {
			if near , _ := flyover.NearestPlace( pick.places , aircraft , flyover.AirportReachM( &pick.alert.PlaneAlertSettings ) ); near == nil { continue }
		}
		ids = append( ids , pick.alert.ID )
	}
	return
}

// mapPicks is the plane alerts on one of the caller's own maps.
func ( handlers *Handlers ) mapPicks( c fiber.Ctx , map_id string ) ( picks planePicks , err error ) {
	store , user_id := handlers.store( c ) , security.UserFrom( c ).ID
	saved , get_err := models.GetSavedMap( store , map_id )
	if get_err == nil && saved.UserID != user_id { get_err = db.ErrNotFound }
	if get_err != nil {
		err = savedMapRefusal( get_err )
		return
	}
	alerts , err := models.ListPlaneAlerts( store , user_id )
	if err == nil { picks = picksOf( planeAlertsOn( saved , alerts ) ) }
	return
}

// watchedZone is a zone aircraft are judged against, and where it is now.
type watchedZone struct {
	zone   *models.Zone
	wanted flyover.Wanted
	area   adsb.Area
}

// aircraftLook is what someone wants to see: a part of the map, or with no box
// what is around them and the zones.
type aircraftLook struct {
	box     *flyover.Box
	zones   []watchedZone
	spot    flyover.Spot
	located bool
	choice  adsb.Choice
	// anytime leaves out when each zone alerts.
	anytime bool
}

func ( look *aircraftLook ) watch( zone *models.Zone , around flyover.Spot , known bool ) {
	wanted , ok := flyover.WantedFor( zone , around , known )
	if ok { look.zones = append( look.zones , watchedZone{ zone , wanted , flyover.AreaFor( wanted ) } ) }
}

// aircraftIn answers a look with what the feed has. It asks for nothing: that
// is Views.Look.
func ( handlers *Handlers ) aircraftIn( look *aircraftLook ) ( reply *aircraftReply ) {
	box , places , choice := look.box , look.zones , look.choice
	spot , located := look.spot , look.located
	areas := []adsb.Area{}
	for _ , place := range places { areas = append( areas , place.area ) }
	around := flyover.AroundArea( spot )
	if located { areas = append( areas , around ) }
	reply = &aircraftReply{ Aircraft: []aircraftRow{} , Credits: []creditRow{} , Complete: true }
	if box != nil {
		var shown []adsb.Area
		shown , reply.Complete = box.Areas()
		reply.Looking = handlers.cfg().Flyover.Enabled && handlers.Feed.Waiting( shown , choice )
		areas = append( areas , shown[ 0 ] )
	}
	reply.Working = handlers.cfg().Flyover.Enabled && handlers.Feed.Healthy( areas , choice )
	now := time.Now()
	used := map[ string ]bool{}
	nearest := map[ string ]float64{}
	for _ , aircraft := range handlers.Feed.Aircraft( choice ) {
		here := geo.Point{ Lat: aircraft.Lat , Lon: aircraft.Lon }
		least := math.Inf( 1 )
		row := newAircraftRow( &aircraft , now )
		for _ , place := range places {
			away := geo.Distance( place.wanted.Shape.Plane.Origin , here )
			if away > float64( place.area.RadiusNm ) * geo.MetersPerNm { continue }
			least = math.Min( least , away )
			crosses := false
			for _ , moment := range flyover.Crossings( &aircraft , place.wanted.Shape , pathAhead , now ) {
				crosses = true
				row.Crossings = append( row.Crossings , crossingRow{
					Point: rounded( moment.Point ) , ZoneID: place.zone.ID , ZoneName: place.zone.Name,
					InSeconds: int( moment.In.Seconds() ) , AltitudeFt: math.Round( moment.AltitudeFt ) , Entering: moment.Entering,
				} )
			}
			pass , found := flyover.Predict( &aircraft , place.wanted , now )
			if flyover.Unwanted( place.zone , &aircraft ) != "" { found = false }
			if found && look.anytime == false && place.zone.AlertsAt( now.Add( pass.StartsIn ) ) == false { found = false }
			if found == false {
				if crosses == false { continue }
				if skip , known := flyover.WhySkipped( &aircraft , place.zone , place.wanted , pathAhead , now ); known {
					row.Skips = append( row.Skips , skipRow{
						ZoneID: place.zone.ID , ZoneName: place.zone.Name , Reason: skip.Reason,
						LoudestDb: math.Round( skip.LoudestDb ) , HeardAboveDb: place.wanted.HeardAboveDb,
						AltitudeFt: math.Round( skip.AltitudeFt ) , MaxAltitudeFt: place.wanted.MaxAltitudeFt , LeadMinutes: place.zone.LeadMinutes,
					} )
				}
				continue
			}
			row.Passes = append( row.Passes , passRow{
				ZoneID: place.zone.ID , ZoneName: place.zone.Name,
				StartsInSeconds: int( pass.StartsIn.Seconds() ) , PassInSeconds: int( pass.ClosestIn.Seconds() ),
				DistanceM: math.Round( pass.DistanceM ) , AltitudeFt: math.Round( pass.AltitudeFt ) , Overhead: pass.Overhead(),
			} )
		}
		if located {
			if away := geo.Distance( spot.Point , here ); away <= float64( around.RadiusNm ) * geo.MetersPerNm { least = math.Min( least , away ) }
			if moment , found := flyover.Nearest( &aircraft , spot.Point , pathAhead , now ); found {
				row.Nearest = &nearestRow{ Point: rounded( moment.Point ) , InSeconds: int( moment.In.Seconds() ) , AltitudeFt: math.Round( moment.AltitudeFt ) , DistanceM: math.Round( moment.DistanceM ) }
			}
		}
		if box != nil {
			if box.Holds( here ) == false && len( row.Passes ) == 0 { continue }
			least = geo.Distance( box.Middle() , here )
		}
		if math.IsInf( least , 1 ) { continue }
		sort.SliceStable( row.Crossings , func( i int , j int ) bool { return row.Crossings[ i ].InSeconds < row.Crossings[ j ].InSeconds } )
		for _ , point := range flyover.Path( &aircraft , pathAhead , now ) { row.Path = append( row.Path , rounded( point ) ) }
		nearest[ row.Hex ] = least
		used[ aircraft.Source ] = true
		reply.Aircraft = append( reply.Aircraft , row )
	}
	sort.Slice( reply.Aircraft , func( i int , j int ) bool { return nearest[ reply.Aircraft[ i ].Hex ] < nearest[ reply.Aircraft[ j ].Hex ] } )
	if box != nil {
		// Those on their way to a zone are kept wherever they are.
		coming := func( row aircraftRow ) ( result bool ) { result = len( row.Passes ) > 0; return }
		if len( reply.Aircraft ) > aircraftMost {
			reply.Complete = false
			kept := reply.Aircraft[ :aircraftMost:aircraftMost ]
			for _ , row := range reply.Aircraft[ aircraftMost: ] {
				if coming( row ) { kept = append( kept , row ) }
			}
			reply.Aircraft = kept
		}
		if len( reply.Aircraft ) > pathsMost {
			reply.Complete = false
			for index := range reply.Aircraft {
				row := &reply.Aircraft[ index ]
				if coming( *row ) == false && len( row.Crossings ) == 0 && row.Nearest == nil { row.Path = []geo.Point{} }
			}
		}
	}
	reply.Credits = creditsFor( used )
	return
}

// creditsFor is the thanks due to the sources used, by name.
func creditsFor( used map[ string ]bool ) ( rows []creditRow ) {
	rows = []creditRow{}
	for _ , source := range adsb.Sources {
		if used[ source.Name ] { rows = append( rows , creditRow{ Name: source.Label , Website: source.Website , License: source.License } ) }
	}
	return
}

// rounded is a point to about a meter, so a path for every aircraft stays a
// small answer.
func rounded( point geo.Point ) ( result geo.Point ) {
	result = geo.Point{ Lat: math.Round( point.Lat * 1e5 ) / 1e5 , Lon: math.Round( point.Lon * 1e5 ) / 1e5 }
	return
}

func newAircraftRow( aircraft *adsb.Aircraft , now time.Time ) ( row aircraftRow ) {
	row = aircraftRow{
		Hex: aircraft.Hex , Name: aircraft.Name() , Registration: aircraft.Registration , Type: aircraft.Type , Description: aircraft.Description,
		Kind: flyover.KindOf( aircraft ) , Icon: flyover.IconOf( aircraft ) , Military: aircraft.Military , Lat: aircraft.Lat , Lon: aircraft.Lon,
		OnGround: aircraft.OnGround , SpeedKt: aircraft.SpeedKt , TrackDeg: aircraft.TrackDeg , RateFpm: aircraft.RateFpm,
		AgeSeconds: int( now.Sub( aircraft.SeenAt ).Seconds() ) , Source: aircraft.Source,
		Passes: []passRow{} , Skips: []skipRow{} , Path: []geo.Point{} , Crossings: []crossingRow{} , PlaneAlertIDs: []string{} , aircraft: *aircraft,
	}
	if aircraft.HasAltitude {
		feet := aircraft.AltitudeFt
		row.AltitudeFt = &feet
	}
	return
}

type airportRow struct {
	geo.Point
	Code string `json:"code" jsonschema_description:"The three letters on a ticket, else the ICAO code."`
	Name string `json:"name"`
	City string `json:"city"`
}

func ( airportRow ) APIName() ( name string ) { name = "Airport"; return }

func newAirportRow( airport *flights.Airport ) ( row *airportRow ) {
	if airport == nil { return }
	row = &airportRow{ Point: airport.Point , Code: airport.IATA , Name: airport.Name , City: airport.City }
	if row.Code == "" { row.Code = airport.Code }
	return
}

type flightRequest struct {
	Hex string `json:"hex" path:"hex" jsonschema:"maxLength=16" jsonschema_description:"The aircraft's hex, from GET /api/aircraft (aircraft_list over MCP)."`
}

type flightReply struct {
	Hex               string      `json:"hex"`
	Origin            *airportRow `json:"origin" jsonschema_description:"Where it left from, or null when not known: by the published route of an airline flight, unless the aircraft is plainly not flying it, else the airport it was seen to take off from."`
	Destination       *airportRow `json:"destination" jsonschema_description:"Where it is expected to land, or null when not known: by the published route, else the airport it is coming in to land at. Either airport can be known without the other."`
	DepartedAt        *time.Time  `json:"departed_at" jsonschema_description:"When it took off, or null when not known."`
	DepartedEstimated bool        `json:"departed_estimated" jsonschema_description:"True when departed_at is worked out from the distance flown, because the takeoff was not seen."`
	FirstHeardAt      *time.Time  `json:"first_heard_at" jsonschema_description:"When it was first heard on this flight, already in the air. Null when its origin or takeoff is known, or when nothing is."`
	FirstHeardNear    *airportRow `json:"first_heard_near" jsonschema_description:"The larger airport nearest to where that was, to say roughly where: it need not have left from there."`
	LandsAt           *time.Time  `json:"lands_at" jsonschema_description:"When it should land, estimated from the distance left and its speed. Not the airline's schedule. Null when not known."`
	Trail             []geo.Point `json:"trail" jsonschema_description:"Where it has been on this flight, oldest first, as the corners of a line that ends at the aircraft. Empty on the ground or when not known, and it may start after the takeoff."`
}

// aircraftFlight is asked for when someone opens one aircraft, not for every
// one on the map: the takeoff costs a request to a source with few.
//
// @route("GET /api/aircraft/{hex}/flight", summary="Where an aircraft is flying from and to, and where it has been",
//     tag="Flyovers", errors=(404,),
//     description="The airports it goes between, when it took off, about when it will land and the path it has flown, as far as they can be found. Anything not known is null.",
//     mcp="aircraft_flight", read_only=True,
// )
func ( handlers *Handlers ) aircraftFlight( c fiber.Ctx , in *flightRequest ) ( reply *flightReply , err error ) {
	prefs , err := models.GetFlyoverPrefs( handlers.store( c ) , security.UserFrom( c ).ID )
	if err != nil { return }
	choice := flyover.ChoiceOf( prefs )
	var aircraft *adsb.Aircraft
	for _ , each := range handlers.Feed.Aircraft( choice ) {
		if each.Hex == in.Hex { aircraft = &each }
	}
	if aircraft == nil {
		err = refuse( fiber.StatusNotFound , "no such aircraft in sight" )
		return
	}
	flight , trail := handlers.Origins.Flight( aircraft , choice , flyover.IsHelicopter( aircraft ) )
	reply = &flightReply{ Hex: aircraft.Hex , Origin: newAirportRow( flight.Origin ) , Destination: newAirportRow( flight.Destination ) , FirstHeardNear: newAirportRow( flight.HeardNear ) , DepartedEstimated: flight.DepartedEstimated , Trail: []geo.Point{} }
	for _ , fix := range trail { reply.Trail = append( reply.Trail , rounded( fix.Point ) ) }
	if flight.DepartedAt.IsZero() == false { reply.DepartedAt = &flight.DepartedAt }
	if flight.HeardAt.IsZero() == false { reply.FirstHeardAt = &flight.HeardAt }
	if flight.LandsAt.IsZero() == false { reply.LandsAt = &flight.LandsAt }
	return
}

type alertRow struct {
	ID           string    `json:"id"`
	ZoneID       string    `json:"zone_id"`
	ZoneName     string    `json:"zone_name"`
	Hex          string    `json:"hex"`
	Name         string    `json:"name"`
	Registration string    `json:"registration"`
	Type         string    `json:"type"`
	Description  string    `json:"description"`
	Icon         string    `json:"icon" jsonschema_description:"The class of aircraft it looks like, for drawing it: airliner, fighter, helicopter and so on. unknown when nothing says."`
	Military     bool      `json:"military"`
	CreatedAt    time.Time `json:"created_at"`
	PassAt       time.Time `json:"pass_at" jsonschema_description:"When it was predicted to be nearest."`
	DistanceM    float64   `json:"distance_m"`
	AltitudeFt   float64   `json:"altitude_ft"`
	FromDeg      float64   `json:"from_deg" jsonschema_description:"The direction it came from, in degrees clockwise from north."`
	LoudestDb    float64   `json:"loudest_db" jsonschema_description:"A rough estimate of how loud it would be at the zone."`
	Overhead     bool      `json:"overhead"`
	Quiet        bool      `json:"quiet" jsonschema_description:"It fell in the zone's quiet hours, so it was not sent."`
	PlaneAlertID   string  `json:"plane_alert_id" jsonschema_description:"The plane alert it came from (GET /api/plane-alerts, plane_alerts_list over MCP), empty when a zone sent it. The zone is then the one it was nearest to, and distance_m and altitude_ft are as they were when you were alerted."`
	PlaneAlertName string  `json:"plane_alert_name"`
	Event        string    `json:"event" jsonschema_description:"For an alert about an airport, which zone_name then is: landing, takeoff, near or inbound. Else empty."`
	LandsAt      time.Time `json:"lands_at,omitzero" jsonschema_description:"When it should land at that airport, estimated then. Absent when not known."`
	Recorded     bool      `json:"recorded" jsonschema_description:"Its flight was recorded: see GET /api/alerts/{id}/replay."`
}

func ( alertRow ) APIName() ( name string ) { name = "FlyoverAlert"; return }

type listAlertsRequest struct {
	Page
	Q    string `json:"q,omitempty" query:"q" jsonschema_description:"Keep alerts whose aircraft, type, zone or plane alert contains this, in any case."`
	Sort string `json:"sort,omitempty" query:"sort" jsonschema:"enum=created_at,enum=name,enum=zone_name,enum=altitude_ft,enum=distance_m" jsonschema_description:"Field to sort the whole list by. Newest first without it."`
	Direction
}

type alertsReply struct {
	Alerts []alertRow `json:"alerts"`
	Paged
}

// @route("GET /api/alerts", summary="Your past alerts",
//     tag="Flyovers",
//     description="Every aircraft you were alerted about, as it was predicted at that moment, newest first. Kept for flyover.history_days.",
//     mcp="alerts_list", read_only=True,
// )
func ( handlers *Handlers ) listAlerts( c fiber.Ctx , in *listAlertsRequest ) ( reply *alertsReply , err error ) {
	alerts , err := models.ListFlyoverAlerts( handlers.store( c ) , security.UserFrom( c ).ID )
	if err != nil { return }
	rows := []alertRow{}
	for _ , alert := range alerts {
		rows = append( rows , alertRow{
			ID: alert.ID , ZoneID: alert.ZoneID , ZoneName: alert.ZoneName , Hex: alert.Hex , Name: alert.Name,
			Registration: alert.Registration , Type: alert.Type , Description: alert.Description , Icon: flyover.AlertIcon( alert ) , Military: alert.Military,
			CreatedAt: alert.CreatedAt , PassAt: alert.PassAt , DistanceM: alert.DistanceM , AltitudeFt: alert.AltitudeFt,
			FromDeg: alert.FromDeg , LoudestDb: alert.LoudestDb , Overhead: alert.Overhead , Quiet: alert.Quiet , Recorded: alert.Recorded,
			PlaneAlertID: alert.PlaneAlertID , PlaneAlertName: alert.PlaneAlertName , Event: alert.Event , LandsAt: alert.LandsAt,
		} )
	}
	reply = &alertsReply{}
	reply.Alerts , reply.Paged = sortedPage( matchRows( rows , in.Q , "name" , "type" , "description" , "zone_name" , "registration" , "plane_alert_name" ) , in.Sort , in.Direction , in.Page )
	return
}
