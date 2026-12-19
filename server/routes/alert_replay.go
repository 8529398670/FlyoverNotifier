package routes

import (
	errors "errors"
	maps "maps"
	math "math"
	slices "slices"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	db "flyovernotifier/server/db"
	flyover "flyovernotifier/server/flyover"
	geo "flyovernotifier/server/geo"
	models "flyovernotifier/server/models"
	security "flyovernotifier/server/security"
)

type replayFixRow struct {
	geo.Point
	At         time.Time `json:"at"`
	AltitudeFt *float64  `json:"altitude_ft" jsonschema_description:"Above sea level, or null when not known."`
	Db         *float64  `json:"db" jsonschema_description:"A rough estimate of how loud it was at the zone's nearest edge from here. Null when its height, the zone or the rule is not known."`
	ReachM     *float64  `json:"reach_m" jsonschema_description:"How far outside the zone's edge it counts as hearable at this height. hearable has the outline. Null when it is too high to be heard at all, when that does not matter to the zone, long after the pass when it is nowhere near, or when db is null."`
	Counts     bool      `json:"counts" jsonschema_description:"Whether the zone's rule takes this position for a pass."`
}

func ( replayFixRow ) APIName() ( name string ) { name = "ReplayFix"; return }

type replayNearestRow struct {
	replayFixRow
	DistanceM float64 `json:"distance_m" jsonschema_description:"From the zone's edge. 0 is over the zone."`
}

func ( replayNearestRow ) APIName() ( name string ) { name = "ReplayNearest"; return }

type replayZoneRow struct {
	Shape   string      `json:"shape"`
	Center  geo.Point   `json:"center"`
	RadiusM float64     `json:"radius_m"`
	Points  []geo.Point `json:"points"`
}

func ( replayZoneRow ) APIName() ( name string ) { name = "ReplayZone"; return }

type replayRuleRow struct {
	Mode          string  `json:"mode" jsonschema:"enum=hearing,enum=overhead,enum=military"`
	Kind          string  `json:"kind" jsonschema_description:"What the aircraft was taken to sound like, such as helicopter or airliner."`
	HeardAboveDb  float64 `json:"heard_above_db" jsonschema_description:"The least estimated level at the zone's edge that counts as hearable. Not used by overhead."`
	ElevationFt   float64 `json:"elevation_ft" jsonschema_description:"The ground's height that was used, 0 for a zone that follows you."`
	MaxAltitudeFt float64 `json:"max_altitude_ft"`
	OverheadCounts bool   `json:"overhead_counts" jsonschema_description:"Crossing the zone was enough for this aircraft, however quiet: it is military, and the zone's military_overhead is on."`
	IgnoreHeight  bool    `json:"ignore_height" jsonschema_description:"Its height was left out when judging whether it was loud enough. db still has it."`
	Saved         bool    `json:"saved" jsonschema_description:"True when this is the rule as it was when you were alerted. False when that was not kept, and it is worked out from the zone's settings now."`
}

func ( replayRuleRow ) APIName() ( name string ) { name = "ReplayRule"; return }

type hearableRow struct {
	ReachM  float64     `json:"reach_m"`
	Outline []geo.Point `json:"outline" jsonschema_description:"The corners, in order, the first not repeated."`
}

func ( hearableRow ) APIName() ( name string ) { name = "HearableArea"; return }

type alertReplayRequest struct {
	ID string `json:"id" path:"id" jsonschema:"maxLength=64" jsonschema_description:"The alert's id, from GET /api/alerts (alerts_list over MCP)."`
}

type alertReplayReply struct {
	Kind      string            `json:"kind" jsonschema:"enum=recorded,enum=estimated,enum=none" jsonschema_description:"recorded: flown and predicted hold the flight. estimated: the alert is from before flights were recorded, and line is a straight line worked out from what was kept. none: too little was kept for that."`
	Live      bool              `json:"live" jsonschema_description:"True while it is still being recorded. GET /api/alerts/{id}/live (alert_live over MCP) has where it is now."`
	Zone      *replayZoneRow    `json:"zone" jsonschema_description:"The zone as it was then, or for an alert that was not recorded as it is now. Null for a zone that follows you, whose place is never kept, and for one that is gone."`
	Rule      *replayRuleRow    `json:"rule" jsonschema_description:"What the zone counted as a pass. Null when that was not kept and the zone is gone."`
	Hearable  []hearableRow     `json:"hearable" jsonschema_description:"Where the aircraft counts as hearable from the zone, once for each reach_m among the positions. It is wider the lower it flies."`
	PassReachM *float64         `json:"pass_reach_m" jsonschema_description:"The reach_m at the height it was expected to pass at."`
	Predicted []replayFixRow    `json:"predicted" jsonschema_description:"Where it was expected to go when the alert was sent."`
	Flown     []replayFixRow    `json:"flown" jsonschema_description:"Where it went, from up to 5 minutes before the alert, for as long as it was heard, to 1 hour after the expected pass. Less often from 2 minutes after the pass on."`
	Nearest   *replayNearestRow `json:"nearest" jsonschema_description:"Where it really came nearest to the zone. Null when not known, or not reached in what was recorded."`
	Line      []geo.Point       `json:"line" jsonschema_description:"The estimated line, in the direction it flew. Empty unless kind is estimated."`
}

// replayJudge makes the rows of one replay, and collects the hearable areas
// they need.
type replayJudge struct {
	zone  *models.ReplayZone
	rule  *models.ReplayRule
	areas map[ float64 ]bool
	// past is when the part of the flight around the pass is over. After it
	// the area matters only while the aircraft is near.
	past time.Time
}

func newReplayJudge( alert *models.FlyoverAlert , zone *models.ReplayZone , rule *models.ReplayRule ) ( judge *replayJudge ) {
	judge = &replayJudge{ zone: zone , rule: rule , areas: map[ float64 ]bool{} , past: alert.PassAt.Add( flyover.ReplayAfter ) }
	return
}

// recordedJudge is the one for a recording. zone is the alert's as it is now,
// nil when it is gone: its settings stand in for a rule that was not kept.
func recordedJudge( alert *models.FlyoverAlert , replay *models.AlertReplay , zone *models.Zone ) ( judge *replayJudge ) {
	judge = newReplayJudge( alert , replay.Zone , replay.Rule )
	if judge.rule == nil && zone != nil && alert.PlaneAlertID == "" { judge.rule = flyover.RuleOf( alert , &zone.ZoneSettings ) }
	return
}

// alertZone is the zone an alert was for, nil when it is gone.
func alertZone( store *db.Store , alert *models.FlyoverAlert ) ( zone *models.Zone , err error ) {
	zones , err := models.ListZones( store , alert.UserID )
	if err != nil { return }
	for _ , each := range zones {
		if each.ID == alert.ZoneID { zone = each }
	}
	return
}

func ( judge *replayJudge ) row( fix models.ReplayFix ) ( row replayFixRow ) {
	row = replayFixRow{ Point: rounded( fix.Point ) , At: fix.At , AltitudeFt: fix.AltitudeFt }
	heard , known := flyover.Judge( judge.zone , judge.rule , fix )
	if known == false { return }
	level := math.Round( heard.Db * 10 ) / 10
	row.Db , row.Counts = &level , heard.Counts
	if heard.Audible && judge.rule.Mode != models.ModeOverhead && ( heard.Near || fix.At.After( judge.past ) == false ) {
		row.ReachM = &heard.ReachM
		judge.areas[ heard.ReachM ] = true
	}
	return
}

func ( judge *replayJudge ) rows( fixes []models.ReplayFix ) ( rows []replayFixRow ) {
	rows = []replayFixRow{}
	for _ , fix := range fixes { rows = append( rows , judge.row( fix ) ) }
	return
}

// hearable is the areas of every row made so far.
func ( judge *replayJudge ) hearable() ( rows []hearableRow ) {
	rows = []hearableRow{}
	for _ , reach_m := range slices.Sorted( maps.Keys( judge.areas ) ) {
		row := hearableRow{ ReachM: reach_m }
		for _ , point := range flyover.HearableArea( judge.zone , reach_m ) { row.Outline = append( row.Outline , rounded( point ) ) }
		rows = append( rows , row )
	}
	return
}

// explain fills in what the zone counted as a pass.
func ( judge *replayJudge ) explain( answer *alertReplayReply , alert *models.FlyoverAlert , saved bool ) {
	if judge.rule == nil { return }
	rule := judge.rule
	answer.Rule = &replayRuleRow{ Mode: rule.Mode , Kind: rule.Kind , HeardAboveDb: rule.HeardAboveDb , ElevationFt: rule.ElevationFt , MaxAltitudeFt: rule.MaxAltitudeFt , OverheadCounts: rule.OverheadCounts , IgnoreHeight: rule.IgnoreHeight , Saved: saved }
	if judge.zone == nil { return }
	// Any place will do: only the height decides the reach.
	answer.PassReachM = judge.row( models.ReplayFix{ Point: judge.zone.Middle() , AltitudeFt: &alert.AltitudeFt } ).ReachM
	answer.Hearable = judge.hearable()
}

func newReplayZoneRow( zone *models.ReplayZone ) ( row *replayZoneRow ) {
	if zone == nil { return }
	row = &replayZoneRow{ Shape: zone.Shape , Center: zone.Center , RadiusM: zone.RadiusM , Points: zone.Points }
	if row.Points == nil { row.Points = []geo.Point{} }
	return
}

// @route("GET /api/alerts/{id}/replay", summary="The flight behind a past alert",
//     tag="Flyovers", errors=(404,),
//     description="Where the aircraft was predicted to go when you were alerted, where it really went, how near it came, and what your zone counted as hearable. Alerts from before flights were recorded have an estimated line at most.",
//     mcp="alert_replay", read_only=True,
// )
func ( handlers *Handlers ) alertReplay( c fiber.Ctx , in *alertReplayRequest ) ( reply *alertReplayReply , err error ) {
	store , user_id := handlers.store( c ) , security.UserFrom( c ).ID
	alert , err := models.GetFlyoverAlert( store , user_id , in.ID )
	if errors.Is( err , db.ErrNotFound ) { err = refuse( fiber.StatusNotFound , "no such alert" ) }
	if err != nil { return }
	answer := &alertReplayReply{ Kind: "none" , Hearable: []hearableRow{} , Predicted: []replayFixRow{} , Flown: []replayFixRow{} , Line: []geo.Point{} }
	replay , err := models.GetAlertReplay( store , alert.ID )
	if err != nil && errors.Is( err , db.ErrNotFound ) == false { return }
	recorded := err == nil
	zone , err := alertZone( store , alert )
	if err != nil { return }
	if recorded {
		judge := recordedJudge( alert , replay , zone )
		answer.Kind , answer.Live , answer.Zone = "recorded" , replay.Done == false && time.Now().Before( alert.PassAt.Add( flyover.ReplayMost + time.Minute ) ) , newReplayZoneRow( replay.Zone )
		answer.Predicted , answer.Flown = judge.rows( replay.Predicted ) , judge.rows( replay.Flown )
		if nearest , distance_m , found := flyover.Closest( replay.Zone , flyover.AroundPass( alert , replay.Flown ) ); found {
			answer.Nearest = &replayNearestRow{ judge.row( nearest ) , math.Round( distance_m ) }
		}
		judge.explain( answer , alert , replay.Rule != nil )
		reply = answer
		return
	}
	if zone != nil {
		hours , traffic_err := models.ListTraffic( store , zone , alert.PassAt.Add( -time.Hour ) )
		if traffic_err != nil {
			err = traffic_err
			return
		}
		judge := newReplayJudge( alert , models.ReplayZoneOf( &zone.ZoneSettings ) , flyover.RuleOf( alert , &zone.ZoneSettings ) )
		answer.Zone = newReplayZoneRow( judge.zone )
		judge.explain( answer , alert , false )
		for _ , point := range flyover.Estimate( alert , &zone.ZoneSettings , flyover.VisitOf( alert , hours ) ) { answer.Line = append( answer.Line , rounded( point ) ) }
		if len( answer.Line ) > 0 { answer.Kind = "estimated" }
	}
	reply = answer
	return
}
