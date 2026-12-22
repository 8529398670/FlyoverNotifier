package routes

import (
	errors "errors"
	slices "slices"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	adsb "flyovernotifier/server/adsb"
	apidoc "flyovernotifier/server/apidoc"
	db "flyovernotifier/server/db"
	flyover "flyovernotifier/server/flyover"
	geo "flyovernotifier/server/geo"
	models "flyovernotifier/server/models"
	security "flyovernotifier/server/security"
)

const (
	// liveFor is how long after an alert its aircraft can still be followed.
	liveFor = 12 * time.Hour
	// liveGap is how long a stretch without positions can be before what
	// others know about it is asked for.
	liveGap = 2 * time.Minute
)

// How an alert's aircraft is doing now.
const (
	liveFlying    = "flying"
	liveLanded    = "landed"
	liveLost      = "lost"
	liveSearching = "searching"
)

// airborne is the aircraft of these alerts that are known now, by address:
// from the feed, and for those out of its sight from a lookup. answered is
// whether one that is missing was looked for.
func ( handlers *Handlers ) airborne( store *db.Store , user_id uint64 , alerts []*models.FlyoverAlert ) ( aircraft map[ string ]adsb.Aircraft , answered map[ string ]bool , choice adsb.Choice , err error ) {
	aircraft , answered = map[ string ]adsb.Aircraft{} , map[ string ]bool{}
	prefs , err := models.GetFlyoverPrefs( store , user_id )
	if err != nil { return }
	choice = flyover.ChoiceOf( prefs )
	wanted := map[ string ]bool{}
	for _ , alert := range alerts { wanted[ alert.Hex ] = true }
	for _ , each := range handlers.Feed.Aircraft( choice ) {
		if wanted[ each.Hex ] { aircraft[ each.Hex ] = each }
	}
	if choice.Wants( adsb.SourceADSBFi ) == false { return }
	away := []string{}
	for _ , alert := range alerts {
		if _ , here := aircraft[ alert.Hex ]; here == false { away = append( away , alert.Hex ) }
	}
	if len( away ) == 0 { return }
	found , answered := handlers.Feed.Locate( away )
	for hex , each := range found { aircraft[ hex ] = each }
	return
}

type flyingAlertsReply struct {
	IDs []string `json:"ids" jsonschema_description:"The alerts whose aircraft is in the air now, on the same flight."`
}

// @route("GET /api/alerts/flying", summary="Which past alerts' aircraft are still in the air",
//     tag="Flyovers",
//     description="Looks at the aircraft of your alerts from the last 12 hours, the newest 50 of them. Follow one with GET /api/alerts/{id}/live (alert_live over MCP). One that is not listed may still be flying where no receiver hears it.",
//     mcp="alerts_flying", read_only=True,
// )
func ( handlers *Handlers ) flyingAlerts( c fiber.Ctx , in *apidoc.None ) ( reply *flyingAlertsReply , err error ) {
	store , user_id := handlers.store( c ) , security.UserFrom( c ).ID
	alerts , err := models.ListFlyoverAlerts( store , user_id )
	if err != nil { return }
	recent , hexes := []*models.FlyoverAlert{} , map[ string ]bool{}
	for _ , alert := range alerts {
		if time.Since( alert.CreatedAt ) > liveFor || len( hexes ) >= adsb.LocateMost { break }
		recent = append( recent , alert )
		hexes[ alert.Hex ] = true
	}
	reply = &flyingAlertsReply{ IDs: []string{} }
	aircraft , _ , _ , err := handlers.airborne( store , user_id , recent )
	if err != nil { return }
	for _ , alert := range recent {
		if each , known := aircraft[ alert.Hex ]; known && each.OnGround == false && flyover.SameFlight( alert , &each ) { reply.IDs = append( reply.IDs , alert.ID ) }
	}
	return
}

type liveAircraftRow struct {
	replayFixRow
	SpeedKt  float64 `json:"speed_kt"`
	TrackDeg float64 `json:"track_deg"`
	Source   string  `json:"source"`
}

func ( liveAircraftRow ) APIName() ( name string ) { name = "LiveAircraft"; return }

type alertLiveRequest struct {
	ID    string `json:"id" path:"id" jsonschema:"maxLength=64" jsonschema_description:"The alert's id, from GET /api/alerts (alerts_list over MCP)."`
	Since string `json:"since,omitempty" query:"since" jsonschema:"maxLength=40" jsonschema_description:"Leave out positions up to this moment, as RFC 3339: the at of the last one you have. Without it, those since the alert."`
}

type alertLiveReply struct {
	State    string           `json:"state" jsonschema:"enum=flying,enum=landed,enum=lost,enum=searching" jsonschema_description:"landed: it is on the ground, or on another flight since. lost: no receiver hears it now. searching: it could not be looked for just now, so ask again in a few seconds."`
	Aircraft *liveAircraftRow `json:"aircraft" jsonschema_description:"Where it is now. Null unless flying."`
	Flown    []replayFixRow   `json:"flown" jsonschema_description:"Where it has been since, oldest first, up to now. A stretch nobody heard is missing."`
	Path     []geo.Point      `json:"path" jsonschema_description:"Where it is expected to go in the next 4 minutes."`
	Hearable []hearableRow    `json:"hearable" jsonschema_description:"As in GET /api/alerts/{id}/replay, for the reach_m of these positions."`
}

// @route("GET /api/alerts/{id}/live", summary="Follow a past alert's aircraft",
//     tag="Flyovers", errors=(400,404,),
//     description="Where the aircraft of one of your alerts is now, if it is still on that flight, wherever that is. Ask every 5 seconds or so to follow it: for 20 seconds after each question it is looked for where it is, not only around your zones. Only for alerts from the last 12 hours.",
//     mcp="alert_live", read_only=True,
// )
func ( handlers *Handlers ) alertLive( c fiber.Ctx , in *alertLiveRequest ) ( reply *alertLiveReply , err error ) {
	store , user_id := handlers.store( c ) , security.UserFrom( c ).ID
	alert , err := models.GetFlyoverAlert( store , user_id , in.ID )
	if errors.Is( err , db.ErrNotFound ) { err = refuse( fiber.StatusNotFound , "no such alert" ) }
	if err != nil { return }
	since := alert.CreatedAt
	if in.Since != "" {
		if since , err = time.Parse( time.RFC3339 , in.Since ); err != nil {
			err = refuse( fiber.StatusBadRequest , "since must be a moment, as RFC 3339" )
			return
		}
	}
	answer := &alertLiveReply{ State: liveLost , Flown: []replayFixRow{} , Path: []geo.Point{} , Hearable: []hearableRow{} }
	if time.Since( alert.CreatedAt ) > liveFor {
		reply = answer
		return
	}
	known , answered , choice , err := handlers.airborne( store , user_id , []*models.FlyoverAlert{ alert } )
	if err != nil { return }
	aircraft , here := known[ alert.Hex ]
	switch {
	case here && ( aircraft.OnGround || flyover.SameFlight( alert , &aircraft ) == false ):
		answer.State = liveLanded
	case here:
		answer.State = liveFlying
	case answered[ alert.Hex ] == false && choice.Wants( adsb.SourceADSBFi ):
		answer.State = liveSearching
	}
	if answer.State != liveFlying {
		reply = answer
		return
	}
	spot := geo.Point{ Lat: aircraft.Lat , Lon: aircraft.Lon }
	handlers.Views.Look( security.ScopeFrom( c ) , user_id , "alert-" + alert.ID , []adsb.Area{ flyover.FollowArea( spot ) } )
	judge , err := liveJudge( store , alert )
	if err != nil { return }
	answer.Flown = judge.rows( handlers.flownSince( &aircraft , choice , since ) )
	now := models.ReplayFix{ Point: spot , At: aircraft.SeenAt.UTC() }
	if aircraft.HasAltitude { now.AltitudeFt = &aircraft.AltitudeFt }
	answer.Aircraft = &liveAircraftRow{ judge.row( now ) , aircraft.SpeedKt , aircraft.TrackDeg , aircraft.Source }
	if now.At.After( since ) { answer.Flown = append( answer.Flown , answer.Aircraft.replayFixRow ) }
	for _ , point := range flyover.Path( &aircraft , pathAhead , time.Now() ) { answer.Path = append( answer.Path , rounded( point ) ) }
	answer.Hearable = judge.hearable()
	reply = answer
	return
}

// liveJudge counts positions the way the alert's replay does.
func liveJudge( store *db.Store , alert *models.FlyoverAlert ) ( judge *replayJudge , err error ) {
	zone , err := alertZone( store , alert )
	if err != nil { return }
	replay , err := models.GetAlertReplay( store , alert.ID )
	if errors.Is( err , db.ErrNotFound ) { replay , err = &models.AlertReplay{} , nil }
	if err != nil { return }
	judge = recordedJudge( alert , replay , zone )
	return
}

// flownSince is where an aircraft has been since a moment, without where it is
// now. What the feed heard itself comes first, as it has the heights. A longer
// stretch before that is filled in from what others know, which costs a request
// the first time.
func ( handlers *Handlers ) flownSince( aircraft *adsb.Aircraft , choice adsb.Choice , since time.Time ) ( fixes []models.ReplayFix ) {
	begins := aircraft.SeenAt
	for _ , each := range handlers.Feed.Heard( aircraft.Hex , choice , since ) {
		if each.At.After( since ) == false || each.At.Before( aircraft.SeenAt ) == false { continue }
		if len( fixes ) == 0 { begins = each.At }
		fix := models.ReplayFix{ Point: each.Point , At: each.At.UTC() }
		if each.HasAltitude {
			feet := each.AltitudeFt
			fix.AltitudeFt = &feet
		}
		fixes = append( fixes , fix )
	}
	if begins.Sub( since ) <= liveGap { return }
	_ , _ , trail := handlers.Feed.Flown( aircraft , choice , func( adsb.Departure ) bool { return true } )
	earlier := []models.ReplayFix{}
	for _ , each := range trail {
		if each.At.After( since ) && each.At.Before( begins ) { earlier = append( earlier , models.ReplayFix{ Point: each.Point , At: each.At.UTC() } ) }
	}
	fixes = slices.Concat( earlier , fixes )
	return
}
