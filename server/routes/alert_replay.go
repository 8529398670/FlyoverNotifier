package routes

import (
	errors "errors"
	math "math"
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

type alertReplayRequest struct {
	ID string `json:"id" path:"id" jsonschema:"maxLength=64" jsonschema_description:"The alert's id, from GET /api/alerts (alerts_list over MCP)."`
}

type alertReplayReply struct {
	Kind      string            `json:"kind" jsonschema:"enum=recorded,enum=estimated,enum=none" jsonschema_description:"recorded: flown and predicted hold the flight. estimated: the alert is from before flights were recorded, and line is a straight line worked out from what was kept. none: too little was kept for that."`
	Live      bool              `json:"live" jsonschema_description:"True while it is still being recorded."`
	Zone      *replayZoneRow    `json:"zone" jsonschema_description:"The zone as it was then, or for an alert that was not recorded as it is now. Null for a zone that follows you, whose place is never kept, and for one that is gone."`
	Predicted []replayFixRow    `json:"predicted" jsonschema_description:"Where it was expected to go when the alert was sent."`
	Flown     []replayFixRow    `json:"flown" jsonschema_description:"Where it went, from up to 5 minutes before the alert to 2 minutes after the expected pass."`
	Nearest   *replayNearestRow `json:"nearest" jsonschema_description:"Where it really came nearest to the zone. Null when not known, or not reached in what was recorded."`
	Line      []geo.Point       `json:"line" jsonschema_description:"The estimated line, in the direction it flew. Empty unless kind is estimated."`
}

func replayRows( fixes []models.ReplayFix ) ( rows []replayFixRow ) {
	rows = []replayFixRow{}
	for _ , fix := range fixes { rows = append( rows , replayFixRow{ rounded( fix.Point ) , fix.At , fix.AltitudeFt } ) }
	return
}

func newReplayZoneRow( zone *models.ReplayZone ) ( row *replayZoneRow ) {
	if zone == nil { return }
	row = &replayZoneRow{ Shape: zone.Shape , Center: zone.Center , RadiusM: zone.RadiusM , Points: zone.Points }
	if row.Points == nil { row.Points = []geo.Point{} }
	return
}

// @route("GET /api/alerts/{id}/replay", summary="The flight behind a past alert",
//     tag="Flyovers", errors=(404,),
//     description="Where the aircraft was predicted to go when you were alerted, where it really went, and how near it came. Alerts from before flights were recorded have an estimated line at most.",
//     mcp="alert_replay", read_only=True,
// )
func ( handlers *Handlers ) alertReplay( c fiber.Ctx , in *alertReplayRequest ) ( reply *alertReplayReply , err error ) {
	store , user_id := handlers.store( c ) , security.UserFrom( c ).ID
	alert , err := models.GetFlyoverAlert( store , user_id , in.ID )
	if errors.Is( err , db.ErrNotFound ) { err = refuse( fiber.StatusNotFound , "no such alert" ) }
	if err != nil { return }
	answer := &alertReplayReply{ Kind: "none" , Predicted: []replayFixRow{} , Flown: []replayFixRow{} , Line: []geo.Point{} }
	replay , err := models.GetAlertReplay( store , alert.ID )
	if err == nil {
		answer.Kind , answer.Live , answer.Zone = "recorded" , replay.Done == false && time.Now().Before( alert.PassAt.Add( flyover.ReplayAfter + time.Minute ) ) , newReplayZoneRow( replay.Zone )
		answer.Predicted , answer.Flown = replayRows( replay.Predicted ) , replayRows( replay.Flown )
		if nearest , distance_m , found := flyover.Closest( replay.Zone , replay.Flown ); found {
			answer.Nearest = &replayNearestRow{ replayFixRow{ rounded( nearest.Point ) , nearest.At , nearest.AltitudeFt } , math.Round( distance_m ) }
		}
		reply = answer
		return
	}
	if errors.Is( err , db.ErrNotFound ) == false { return }
	zones , err := models.ListZones( store , user_id )
	if err != nil { return }
	for _ , zone := range zones {
		if zone.ID != alert.ZoneID { continue }
		hours , traffic_err := models.ListTraffic( store , zone , alert.PassAt.Add( -time.Hour ) )
		if traffic_err != nil {
			err = traffic_err
			return
		}
		answer.Zone = newReplayZoneRow( models.ReplayZoneOf( &zone.ZoneSettings ) )
		for _ , point := range flyover.Estimate( alert , &zone.ZoneSettings , flyover.VisitOf( alert , hours ) ) { answer.Line = append( answer.Line , rounded( point ) ) }
		if len( answer.Line ) > 0 { answer.Kind = "estimated" }
	}
	reply = answer
	return
}
