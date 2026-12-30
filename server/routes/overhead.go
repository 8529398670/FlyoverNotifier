package routes

import (
	cmp "cmp"
	math "math"
	slices "slices"
	strings "strings"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	adsb "flyovernotifier/server/adsb"
	flyover "flyovernotifier/server/flyover"
	models "flyovernotifier/server/models"
	security "flyovernotifier/server/security"
)

const (
	// passesMinutes is how far back GET /api/passes looks when not told.
	passesMinutes = 60
	// onePass is how close together two records of one aircraft at one zone
	// are the same pass, and how far an alert's time may be from its pass.
	onePass = 10 * time.Minute
)

// How well a zone is being watched.
const (
	zoneWatching    = "watching"
	zoneNotWatching = "not_watching"
	zoneNoPosition  = "no_position"
	zoneOff         = "off"
)

type zoneWatchRow struct {
	ZoneID   string `json:"zone_id"`
	ZoneName string `json:"zone_name"`
	Status   string `json:"status" jsonschema:"enum=watching,enum=not_watching,enum=no_position,enum=off" jsonschema_description:"watching: nothing listed means nothing is there. For the others aircraft may be missing. not_watching: no source has answered about it lately. no_position: it goes where you go, and where that is is not known. off: the zone is switched off."`
}

func ( zoneWatchRow ) APIName() ( name string ) { name = "ZoneWatch"; return }

// planeRow is what is said about an aircraft wherever it is.
type planeRow struct {
	Hex          string `json:"hex"`
	Name         string `json:"name" jsonschema_description:"The callsign, else the registration, else the 24-bit address."`
	Registration string `json:"registration"`
	Type         string `json:"type"`
	Description  string `json:"description"`
	Kind         string `json:"kind" jsonschema_description:"What it probably sounds like, such as helicopter or airliner."`
	Military     bool   `json:"military"`
}

func ( planeRow ) APIName() ( name string ) { name = "Plane"; return }

func newPlaneRow( aircraft *adsb.Aircraft ) ( row planeRow ) {
	row = planeRow{
		Hex: aircraft.Hex , Name: aircraft.Name() , Registration: aircraft.Registration , Type: aircraft.Type,
		Description: aircraft.Description , Kind: flyover.KindOf( aircraft ) , Military: aircraft.Military,
	}
	return
}

type overheadNowRow struct {
	planeRow
	Over       bool     `json:"over" jsonschema_description:"It is over the zone itself."`
	Counts     bool     `json:"counts" jsonschema_description:"It is what the zone alerts about: loud enough to hear there, or over it, whichever the zone is for, and one its filter lets through."`
	DistanceM  float64  `json:"distance_m" jsonschema_description:"How far to the side of the zone it is. 0 is over it."`
	BearingDeg float64  `json:"bearing_deg" jsonschema_description:"Where to look for it from the middle of the zone, in degrees clockwise from north."`
	AltitudeFt *float64 `json:"altitude_ft" jsonschema_description:"Above sea level, or null when it reports none."`
	Db         *float64 `json:"db" jsonschema_description:"A rough estimate of how loud it is at the zone now. Null without an altitude."`
	SpeedKt    float64  `json:"speed_kt"`
	TrackDeg   float64  `json:"track_deg" jsonschema_description:"Which way it is flying."`
	AgeSeconds int      `json:"age_seconds" jsonschema_description:"How old its last report is. Where it is now is worked out from that."`
}

func ( overheadNowRow ) APIName() ( name string ) { name = "OverheadNow"; return }

type overheadComingRow struct {
	planeRow
	Counts          bool    `json:"counts" jsonschema_description:"The zone is due to alert about it, or has."`
	Reason          string  `json:"reason" jsonschema:"enum=,enum=quiet,enum=too_high,enum=civilian,enum=medical,enum=hidden_owner,enum=filter,enum=times,enum=turning,enum=later" jsonschema_description:"Why it crosses the zone without counting, as in skips of GET /api/aircraft (aircraft_list over MCP). Empty when it counts."`
	StartsInSeconds int     `json:"starts_in_seconds" jsonschema_description:"Until it can be heard there, or crosses the edge."`
	PassInSeconds   int     `json:"pass_in_seconds" jsonschema_description:"Until it is nearest."`
	Over            bool    `json:"over" jsonschema_description:"It will go over the zone itself."`
	DistanceM       float64 `json:"distance_m" jsonschema_description:"How far to the side it will pass."`
	AltitudeFt      float64 `json:"altitude_ft" jsonschema_description:"Its height above sea level as it passes."`
	LoudestDb       float64 `json:"loudest_db" jsonschema_description:"A rough estimate of how loud it will be there."`
	FromDeg         float64 `json:"from_deg" jsonschema_description:"The direction it comes from, in degrees clockwise from north."`
}

func ( overheadComingRow ) APIName() ( name string ) { name = "OverheadComing"; return }

type overheadZoneRow struct {
	zoneWatchRow
	Now    []overheadNowRow    `json:"now" jsonschema_description:"Nearest first."`
	Coming []overheadComingRow `json:"coming" jsonschema_description:"Soonest first. None of these are in now."`
}

func ( overheadZoneRow ) APIName() ( name string ) { name = "OverheadZone"; return }

type overheadRequest struct {
	Zone    string   `json:"zone,omitempty" query:"zone" jsonschema:"maxLength=80" jsonschema_description:"A zone's name, part of one, or its id, in any case. All the zones that match are answered about. Without it, every zone that is switched on."`
	WithinM *float64 `json:"within_m,omitempty" query:"within_m" jsonschema:"minimum=0,maximum=16100" jsonschema_description:"Also list in now any aircraft this near the zone's edge, in meters, heard or not." error:"within_m must be 0-16100"`
}

type overheadReply struct {
	At      time.Time         `json:"at"`
	Zones   []overheadZoneRow `json:"zones"`
	Credits []creditRow       `json:"credits" jsonschema_description:"Where these positions came from. Show this wherever you show them."`
}

// zonesNamed is the caller's zones that go by a name or an id: that one if it
// is exactly one's, else all it is part of. Without one, those switched on.
func ( handlers *Handlers ) zonesNamed( c fiber.Ctx , wanted string ) ( zones []*models.Zone , err error ) {
	all , err := models.ListZones( handlers.store( c ) , security.UserFrom( c ).ID )
	if err != nil { return }
	wanted = strings.TrimSpace( wanted )
	keep := func( test func( zone *models.Zone ) bool ) {
		if len( zones ) > 0 { return }
		for _ , zone := range all {
			if test( zone ) { zones = append( zones , zone ) }
		}
	}
	if wanted == "" {
		keep( func( zone *models.Zone ) bool { return zone.Enabled } )
		return
	}
	keep( func( zone *models.Zone ) bool { return zone.ID == wanted } )
	keep( func( zone *models.Zone ) bool { return strings.EqualFold( zone.Name , wanted ) } )
	keep( func( zone *models.Zone ) bool { return strings.Contains( strings.ToLower( zone.Name ) , strings.ToLower( wanted ) ) } )
	if len( zones ) == 0 { err = refuse( fiber.StatusNotFound , "no such zone" ) }
	return
}

// watchedZone is a zone's place now, and how well it is watched. placed is
// false when it has no place.
func ( handlers *Handlers ) watchedZone( c fiber.Ctx , zone *models.Zone , choice adsb.Choice ) ( row zoneWatchRow , wanted flyover.Wanted , placed bool ) {
	row = zoneWatchRow{ ZoneID: zone.ID , ZoneName: zone.Name , Status: zoneWatching }
	spot , known := handlers.Live.For( security.ScopeFrom( c ) , zone )
	wanted , placed = flyover.WantedFor( zone , spot , known )
	if zone.Enabled == false {
		row.Status = zoneOff
		return
	}
	if placed == false {
		row.Status = zoneNoPosition
		return
	}
	area := []adsb.Area{ flyover.AreaFor( wanted ) }
	if handlers.cfg().Flyover.Enabled == false || handlers.Feed.Waiting( area , choice ) || handlers.Feed.Healthy( area , choice ) == false { row.Status = zoneNotWatching }
	return
}

// overhead is the short answer to what is up there, for a script or an agent.
// The map asks listAircraft.
//
// @route("GET /api/overhead", summary="What is over your zones now, and what is about to be",
//     tag="Flyovers", errors=(404,),
//     description="For each zone: the aircraft over it or heard there now, and those on their way, each with how near, how high and how loud. Ask about one zone by its name. What has already gone over is in GET /api/passes (passes_list over MCP), and where an aircraft is flying from and to in GET /api/aircraft/{hex}/flight (aircraft_flight over MCP).",
//     mcp="overhead", read_only=True,
// )
func ( handlers *Handlers ) overhead( c fiber.Ctx , in *overheadRequest ) ( reply *overheadReply , err error ) {
	zones , err := handlers.zonesNamed( c , in.Zone )
	if err != nil { return }
	prefs , err := models.GetFlyoverPrefs( handlers.store( c ) , security.UserFrom( c ).ID )
	if err != nil { return }
	choice := flyover.ChoiceOf( prefs )
	seen := handlers.Feed.Aircraft( choice )
	now := time.Now()
	used := map[ string ]bool{}
	reply = &overheadReply{ At: now.UTC() , Zones: []overheadZoneRow{} , Credits: []creditRow{} }
	for _ , zone := range zones {
		watched , wanted , placed := handlers.watchedZone( c , zone , choice )
		row := overheadZoneRow{ zoneWatchRow: watched , Now: []overheadNowRow{} , Coming: []overheadComingRow{} }
		if placed == false {
			reply.Zones = append( reply.Zones , row )
			continue
		}
		for index := range seen {
			aircraft := &seen[ index ]
			near , flying := flyover.NearNow( aircraft , zone , &wanted , now )
			if flying == false { continue }
			if near.Over() || near.Counts || ( in.WithinM != nil && near.DistanceM <= *in.WithinM ) {
				here := overheadNowRow{
					planeRow: newPlaneRow( aircraft ) , Over: near.Over() , Counts: near.Counts , DistanceM: math.Round( near.DistanceM ) , BearingDeg: math.Round( near.BearingDeg ),
					SpeedKt: aircraft.SpeedKt , TrackDeg: aircraft.TrackDeg , AgeSeconds: int( now.Sub( aircraft.SeenAt ).Seconds() ),
				}
				if near.HasAltitude {
					feet , db := math.Round( near.AltitudeFt ) , math.Round( near.Db )
					here.AltitudeFt , here.Db = &feet , &db
				}
				row.Now = append( row.Now , here )
				used[ aircraft.Source ] = true
				continue
			}
			pass , reason , found := flyover.Coming( aircraft , zone , wanted , pathAhead , now )
			if found == false { continue }
			row.Coming = append( row.Coming , overheadComingRow{
				planeRow: newPlaneRow( aircraft ) , Counts: reason == "" , Reason: reason,
				StartsInSeconds: int( pass.StartsIn.Seconds() ) , PassInSeconds: int( pass.ClosestIn.Seconds() ) , Over: pass.Overhead(),
				DistanceM: math.Round( pass.DistanceM ) , AltitudeFt: math.Round( pass.AltitudeFt ) , LoudestDb: math.Round( pass.LoudestDb ) , FromDeg: math.Round( pass.FromDeg ),
			} )
			used[ aircraft.Source ] = true
		}
		slices.SortFunc( row.Now , func( a overheadNowRow , b overheadNowRow ) int { return cmp.Or( cmp.Compare( a.DistanceM , b.DistanceM ) , strings.Compare( a.Hex , b.Hex ) ) } )
		slices.SortFunc( row.Coming , func( a overheadComingRow , b overheadComingRow ) int { return cmp.Or( cmp.Compare( a.StartsInSeconds , b.StartsInSeconds ) , strings.Compare( a.Hex , b.Hex ) ) } )
		reply.Zones = append( reply.Zones , row )
	}
	reply.Credits = creditsFor( used )
	return
}

type passedRow struct {
	planeRow
	ZoneID     string    `json:"zone_id"`
	ZoneName   string    `json:"zone_name"`
	At         time.Time `json:"at" jsonschema_description:"When it was nearest."`
	SecondsAgo int       `json:"seconds_ago"`
	Over       bool      `json:"over" jsonschema_description:"It went over the zone itself."`
	Counts     bool      `json:"counts" jsonschema_description:"It was what the zone alerts about, by the zone's settings now: loud enough to hear there, or over it, whichever the zone is for."`
	DistanceM  float64   `json:"distance_m" jsonschema_description:"How far to the side of the zone it passed. 0 is over it."`
	AltitudeFt float64   `json:"altitude_ft" jsonschema_description:"Its height above sea level as it passed."`
	Db         float64   `json:"db" jsonschema_description:"A rough estimate of how loud it was there."`
	TrackDeg   *float64  `json:"track_deg" jsonschema_description:"Which way it was flying, or null when not known."`
	AlertID    string    `json:"alert_id" jsonschema_description:"The alert the zone made about it, empty for none. See GET /api/alerts/{id}/replay (alert_replay over MCP) and GET /api/alerts/{id}/live (alert_live over MCP)."`
}

func ( passedRow ) APIName() ( name string ) { name = "PastPass"; return }

type passesRequest struct {
	Page
	Zone     string   `json:"zone,omitempty" query:"zone" jsonschema:"maxLength=80" jsonschema_description:"A zone's name, part of one, or its id, in any case. Without it, every zone that is switched on."`
	Minutes  int      `json:"minutes,omitempty" query:"minutes" jsonschema:"minimum=0,maximum=525600" jsonschema_description:"How far back to look, 60 without it. Nothing is kept longer than flyover.traffic_days." error:"minutes must be 1-525600"`
	WithinM  *float64 `json:"within_m,omitempty" query:"within_m" jsonschema:"minimum=0,maximum=16100" jsonschema_description:"Also list any aircraft that came this near the zone's edge, in meters, heard or not." error:"within_m must be 0-16100"`
	Military bool     `json:"military,omitempty" query:"military" jsonschema_description:"Only military aircraft."`
	Q        string   `json:"q,omitempty" query:"q" jsonschema_description:"Keep passes whose aircraft, type, kind or registration contains this, in any case."`
}

type passesReply struct {
	Passes []passedRow    `json:"passes"`
	Zones  []zoneWatchRow `json:"zones" jsonschema_description:"The zones looked at, and how well each is watched now."`
	Paged
}

// listPasses is what the engine noted about each zone, whether or not anyone
// was alerted. A zone that follows someone is never noted: its alerts stand in.
//
// @route("GET /api/passes", summary="What has flown over your zones",
//     tag="Flyovers", errors=(404,),
//     description="Every aircraft that went over a zone or was probably heard there, newest first, whether or not you were alerted. One shows up as soon as it is past its nearest point. Ask about one zone by its name. A zone that goes where you go has only the aircraft it alerted about. What is there now is in GET /api/overhead (overhead over MCP).",
//     mcp="passes_list", read_only=True,
// )
func ( handlers *Handlers ) listPasses( c fiber.Ctx , in *passesRequest ) ( reply *passesReply , err error ) {
	store , user_id := handlers.store( c ) , security.UserFrom( c ).ID
	zones , err := handlers.zonesNamed( c , in.Zone )
	if err != nil { return }
	prefs , err := models.GetFlyoverPrefs( store , user_id )
	if err != nil { return }
	choice := flyover.ChoiceOf( prefs )
	if in.Minutes == 0 { in.Minutes = passesMinutes }
	now := time.Now()
	since := now.Add( -time.Duration( in.Minutes ) * time.Minute )
	alerts , err := models.ListFlyoverAlerts( store , user_id )
	if err != nil { return }
	by_zone := map[ string ][]*models.FlyoverAlert{}
	for _ , alert := range alerts {
		if alert.PlaneAlertID == "" && alert.PassAt.After( since.Add( -onePass ) ) { by_zone[ alert.ZoneID ] = append( by_zone[ alert.ZoneID ] , alert ) }
	}
	answer := &passesReply{ Zones: []zoneWatchRow{} }
	rows := []passedRow{}
	for _ , zone := range zones {
		watched , wanted , placed := handlers.watchedZone( c , zone , choice )
		answer.Zones = append( answer.Zones , watched )
		if zone.TrafficPlace() == "" {
			for _ , alert := range by_zone[ zone.ID ] {
				if alert.PassAt.After( now ) || alert.PassAt.Before( since ) { continue }
				rows = append( rows , alertPass( alert , now ) )
			}
			continue
		}
		if placed == false { continue }
		visits , visits_err := handlers.visitsSince( c , zone , since )
		if visits_err != nil {
			err = visits_err
			return
		}
		for index := range visits {
			visit := &visits[ index ]
			near := flyover.NearVisit( visit , zone , &wanted )
			if near.Over() == false && near.Counts == false && ( in.WithinM == nil || near.DistanceM > *in.WithinM ) { continue }
			track := visit.TrackDeg
			row := passedRow{
				planeRow: newPlaneRow( flyover.VisitAircraft( visit ) ) , ZoneID: zone.ID , ZoneName: zone.Name , At: visit.At.UTC() , SecondsAgo: int( now.Sub( visit.At ).Seconds() ),
				Over: near.Over() , Counts: near.Counts , DistanceM: math.Round( near.DistanceM ) , AltitudeFt: visit.AltitudeFt , Db: math.Round( near.Db ) , TrackDeg: &track,
			}
			for _ , alert := range by_zone[ zone.ID ] {
				if alert.Hex == visit.Hex && alert.PassAt.Sub( visit.At ).Abs() <= onePass {
					row.AlertID = alert.ID
					break
				}
			}
			rows = append( rows , row )
		}
	}
	if in.Military { rows = slices.DeleteFunc( rows , func( row passedRow ) bool { return row.Military == false } ) }
	rows = matchRows( rows , in.Q , "name" , "type" , "description" , "kind" , "registration" )
	slices.SortFunc( rows , func( a passedRow , b passedRow ) int { return cmp.Or( b.At.Compare( a.At ) , strings.Compare( a.ZoneID + a.Hex , b.ZoneID + b.Hex ) ) } )
	answer.Passes , answer.Paged = cutPage( rows , in.Page )
	reply = answer
	return
}

// visitsSince is the visits to a zone, those written down and those not yet.
func ( handlers *Handlers ) visitsSince( c fiber.Ctx , zone *models.Zone , since time.Time ) ( visits []models.Visit , err error ) {
	// Asked first: one written down in between is then in both, not in neither.
	fresh := []models.Visit{}
	if handlers.Passed != nil { fresh = handlers.Passed( security.ScopeFrom( c ) , zone ) }
	hours , err := models.ListTraffic( handlers.store( c ) , zone , since )
	if err != nil { return }
	for _ , hour := range hours { visits = append( visits , hour.Visits... ) }
	for _ , visit := range fresh {
		index := slices.IndexFunc( visits , func( known models.Visit ) bool { return known.Hex == visit.Hex && known.At.Sub( visit.At ).Abs() <= onePass } )
		switch {
		case index < 0:
			visits = append( visits , visit )
		case visit.AwayM < visits[ index ].AwayM:
			visits[ index ] = visit
		}
	}
	visits = slices.DeleteFunc( visits , func( visit models.Visit ) bool { return visit.At.Before( since ) } )
	return
}

// alertPass is the pass an alert predicted.
func alertPass( alert *models.FlyoverAlert , now time.Time ) ( row passedRow ) {
	plane := newPlaneRow( &adsb.Aircraft{
		Hex: alert.Hex , Registration: alert.Registration , Type: alert.Type , Description: alert.Description , Category: alert.Category , Military: alert.Military,
	} )
	plane.Name = alert.Name
	row = passedRow{
		planeRow: plane , ZoneID: alert.ZoneID , ZoneName: alert.ZoneName , At: alert.PassAt , SecondsAgo: int( now.Sub( alert.PassAt ).Seconds() ),
		Over: alert.Overhead , Counts: true , DistanceM: alert.DistanceM , AltitudeFt: alert.AltitudeFt , Db: alert.LoudestDb , AlertID: alert.ID,
	}
	return
}
