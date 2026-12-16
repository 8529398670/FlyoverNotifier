package routes

import (
	math "math"
	sort "sort"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	adsb "flyovernotifier/server/adsb"
	apidoc "flyovernotifier/server/apidoc"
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
	Passes       []passRow   `json:"passes" jsonschema_description:"Your zones it is predicted to pass, within their warning times."`
	Path         []geo.Point `json:"path" jsonschema_description:"Where it is expected to go in the next 4 minutes, as the corners of a line. Empty when it is on the ground, or does not report enough to tell."`
	Crossings    []crossingRow `json:"crossings" jsonschema_description:"Every place the path crosses the edge of one of your switched-on zones, whether or not it would alert."`
	Nearest      *nearestRow `json:"nearest" jsonschema_description:"Where the path comes closest to where you last said you are, when that is ahead of it and within 5 km. Null otherwise."`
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
	Credits  []creditRow   `json:"credits" jsonschema_description:"Where these positions came from. Show this wherever you show them."`
	// Working is false when no source has answered about some area lately.
	Working bool `json:"working" jsonschema_description:"False when no source has answered for a minute: aircraft may be missing."`
}

// listAircraft shows only what is near the caller and their own zones, so the list
// says nothing about where anyone else's are.
//
// @route("GET /api/aircraft", summary="Aircraft around you and your zones",
//     tag="Flyovers",
//     description="Every aircraft near enough to reach one of your switched-on zones, or within 40 nautical miles of where you last said you are, nearest first. Each has its expected path, where that crosses your zones, and the zones it is predicted to pass. Only positions from your sources are used: see GET /api/sources.",
//     mcp="aircraft_list", read_only=True,
// )
func ( handlers *Handlers ) listAircraft( c fiber.Ctx , in *apidoc.None ) ( reply *aircraftReply , err error ) {
	zones , err := models.ListZones( handlers.store( c ) , security.UserFrom( c ).ID )
	if err != nil { return }
	spot , located := handlers.mySpot( c )
	type watched struct {
		zone   *models.Zone
		wanted flyover.Wanted
		area   adsb.Area
	}
	places := []watched{}
	for _ , zone := range zones {
		if zone.Enabled == false { continue }
		wanted , ok := flyover.WantedFor( zone , spot , located )
		if ok { places = append( places , watched{ zone , wanted , flyover.AreaFor( wanted ) } ) }
	}
	prefs , err := models.GetFlyoverPrefs( handlers.store( c ) , security.UserFrom( c ).ID )
	if err != nil { return }
	choice := flyover.ChoiceOf( prefs )
	areas := []adsb.Area{}
	for _ , place := range places { areas = append( areas , place.area ) }
	around := flyover.AroundArea( spot )
	if located { areas = append( areas , around ) }
	reply = &aircraftReply{ Aircraft: []aircraftRow{} , Credits: []creditRow{} , Working: handlers.Feed.Healthy( areas , choice ) }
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
			for _ , moment := range flyover.Crossings( &aircraft , place.wanted.Shape , pathAhead , now ) {
				row.Crossings = append( row.Crossings , crossingRow{
					Point: rounded( moment.Point ) , ZoneID: place.zone.ID , ZoneName: place.zone.Name,
					InSeconds: int( moment.In.Seconds() ) , AltitudeFt: math.Round( moment.AltitudeFt ) , Entering: moment.Entering,
				} )
			}
			if place.zone.Mode == models.ModeMilitary && aircraft.Military == false { continue }
			pass , found := flyover.Predict( &aircraft , place.wanted , now )
			if found == false { continue }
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
		if math.IsInf( least , 1 ) { continue }
		sort.SliceStable( row.Crossings , func( i int , j int ) bool { return row.Crossings[ i ].InSeconds < row.Crossings[ j ].InSeconds } )
		for _ , point := range flyover.Path( &aircraft , pathAhead , now ) { row.Path = append( row.Path , rounded( point ) ) }
		nearest[ row.Hex ] = least
		used[ aircraft.Source ] = true
		reply.Aircraft = append( reply.Aircraft , row )
	}
	sort.Slice( reply.Aircraft , func( i int , j int ) bool { return nearest[ reply.Aircraft[ i ].Hex ] < nearest[ reply.Aircraft[ j ].Hex ] } )
	for _ , source := range adsb.Sources {
		if used[ source.Name ] { reply.Credits = append( reply.Credits , creditRow{ Name: source.Label , Website: source.Website , License: source.License } ) }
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
		Kind: flyover.KindOf( aircraft ) , Military: aircraft.Military , Lat: aircraft.Lat , Lon: aircraft.Lon,
		OnGround: aircraft.OnGround , SpeedKt: aircraft.SpeedKt , TrackDeg: aircraft.TrackDeg , RateFpm: aircraft.RateFpm,
		AgeSeconds: int( now.Sub( aircraft.SeenAt ).Seconds() ) , Source: aircraft.Source,
		Passes: []passRow{} , Path: []geo.Point{} , Crossings: []crossingRow{},
	}
	if aircraft.HasAltitude {
		feet := aircraft.AltitudeFt
		row.AltitudeFt = &feet
	}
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
	Military     bool      `json:"military"`
	CreatedAt    time.Time `json:"created_at"`
	PassAt       time.Time `json:"pass_at" jsonschema_description:"When it was predicted to be nearest."`
	DistanceM    float64   `json:"distance_m"`
	AltitudeFt   float64   `json:"altitude_ft"`
	FromDeg      float64   `json:"from_deg" jsonschema_description:"The direction it came from, in degrees clockwise from north."`
	LoudestDb    float64   `json:"loudest_db" jsonschema_description:"A rough estimate of how loud it would be at the zone."`
	Overhead     bool      `json:"overhead"`
	Quiet        bool      `json:"quiet" jsonschema_description:"It fell in the zone's quiet hours, so it was not sent."`
}

func ( alertRow ) APIName() ( name string ) { name = "FlyoverAlert"; return }

type listAlertsRequest struct {
	Page
	Q    string `json:"q,omitempty" query:"q" jsonschema_description:"Keep alerts whose aircraft, type or zone contains this, in any case."`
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
			Registration: alert.Registration , Type: alert.Type , Description: alert.Description , Military: alert.Military,
			CreatedAt: alert.CreatedAt , PassAt: alert.PassAt , DistanceM: alert.DistanceM , AltitudeFt: alert.AltitudeFt,
			FromDeg: alert.FromDeg , LoudestDb: alert.LoudestDb , Overhead: alert.Overhead , Quiet: alert.Quiet,
		} )
	}
	reply = &alertsReply{}
	reply.Alerts , reply.Paged = sortedPage( matchRows( rows , in.Q , "name" , "type" , "description" , "zone_name" , "registration" ) , in.Sort , in.Direction , in.Page )
	return
}
