package routes

import (
	math "math"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	adsb "flyovernotifier/server/adsb"
	analysis "flyovernotifier/server/analysis"
	flyover "flyovernotifier/server/flyover"
	models "flyovernotifier/server/models"
	security "flyovernotifier/server/security"
)

const (
	// analysisDays and analysisWithinM are what is looked at when the request
	// does not say.
	analysisDays    = 30
	analysisWithinM = 5000
	// regularsMost is how many regular flights one answer has.
	regularsMost = 100
)

type analysisRequest struct {
	ZoneID   string   `json:"zone_id" path:"zone_id" jsonschema_description:"The zone's id, from GET /api/zones (zones_list over MCP)."`
	Days     int      `json:"days,omitempty" query:"days" jsonschema:"minimum=0,maximum=365" jsonschema_description:"How many days back to look, 30 without it. Nothing is kept longer than flyover.traffic_days." error:"days must be 1-365"`
	WithinM  *float64 `json:"within_m,omitempty" query:"within_m" jsonschema:"minimum=0,maximum=16100" jsonschema_description:"How close to the zone's edge an aircraft must have come to count, in meters: 0 is over the zone, and 5000 without it." error:"within_m must be 0-16100"`
	TimeZone string   `json:"time_zone,omitempty" query:"time_zone" jsonschema:"maxLength=64" jsonschema_description:"Whose clock the hours and weekdays go by, such as America/New_York. UTC without it."`
}

type trafficSlotRow struct {
	Hour         int      `json:"hour"`
	Visits       int      `json:"visits"`
	WatchedHours float64  `json:"watched_hours"`
	PerHour      *float64 `json:"per_hour" jsonschema_description:"Aircraft in each hour watched, or null when this time has been watched for less than half an hour."`
}

func ( trafficSlotRow ) APIName() ( name string ) { name = "TrafficSlot"; return }

type trafficWeekdayRow struct {
	Weekday int              `json:"weekday" jsonschema_description:"0 is Sunday."`
	Hours   []trafficSlotRow `json:"hours"`
}

func ( trafficWeekdayRow ) APIName() ( name string ) { name = "TrafficWeekday"; return }

type trafficCountRow struct {
	Name        string    `json:"name"`
	Description string    `json:"description" jsonschema_description:"The aircraft's long name, as it was on the latest visit."`
	Type        string    `json:"type"`
	Icon        string    `json:"icon" jsonschema_description:"The class of aircraft it looks like, for drawing it."`
	Count       int       `json:"count"`
	LastAt      time.Time `json:"last_at"`
}

func ( trafficCountRow ) APIName() ( name string ) { name = "TrafficCount"; return }

type trafficDirectionRow struct {
	Direction string `json:"direction" jsonschema:"enum=n,enum=ne,enum=e,enum=se,enum=s,enum=sw,enum=w,enum=nw"`
	Count     int    `json:"count"`
}

func ( trafficDirectionRow ) APIName() ( name string ) { name = "TrafficDirection"; return }

type regularRow struct {
	Name        string    `json:"name" jsonschema_description:"The callsign, or the registration of an aircraft that sends none."`
	Description string    `json:"description"`
	Type        string    `json:"type"`
	Icon        string    `json:"icon" jsonschema_description:"The class of aircraft it looks like, for drawing it."`
	Military    bool      `json:"military"`
	UsualMinute int       `json:"usual_minute" jsonschema_description:"When it usually comes, in minutes after midnight in time_zone."`
	EarlyMinute int       `json:"early_minute" jsonschema_description:"Most visits are between this and late_minute, which is the smaller when they cross midnight."`
	LateMinute  int       `json:"late_minute"`
	SeenDays    int       `json:"seen_days" jsonschema_description:"On how many days it came at about this time."`
	WatchedDays int       `json:"watched_days" jsonschema_description:"On how many days the zone was watched at that time, since it first came."`
	NextAt      time.Time `json:"next_at" jsonschema_description:"When it is expected next."`
	Chance      float64   `json:"chance" jsonschema_description:"How likely it is to come that day, 0 to 1, from how often it has, with recent weeks and the same weekday counting for more."`
}

func ( regularRow ) APIName() ( name string ) { name = "RegularFlight"; return }

type analysisReply struct {
	ZoneID           string                `json:"zone_id"`
	Since            *time.Time            `json:"since" jsonschema_description:"The first hour watched in the days asked for, or null when there is none yet."`
	WatchedHours     float64               `json:"watched_hours"`
	WatchedDays      int                   `json:"watched_days" jsonschema_description:"On how many days it was watched at all."`
	Visits           int                   `json:"visits" jsonschema_description:"Aircraft that came close enough. One that stays near, or comes back within 10 minutes, is one visit."`
	PerDay           float64               `json:"per_day" jsonschema_description:"Visits in 24 hours of watching."`
	Aircraft         int                   `json:"aircraft" jsonschema_description:"How many different aircraft."`
	Overhead         int                   `json:"overhead" jsonschema_description:"How many of the visits crossed the zone itself."`
	Military         int                   `json:"military"`
	MedianAltitudeFt float64               `json:"median_altitude_ft" jsonschema_description:"Half of them were higher than this as they passed. 0 without visits."`
	BusiestHour      *int                  `json:"busiest_hour" jsonschema_description:"The hour of the day with the most aircraft for the time watched, 0-23, or null when not known."`
	Hours            []trafficSlotRow      `json:"hours"`
	Week             []trafficWeekdayRow   `json:"week"`
	Types            []trafficCountRow     `json:"types" jsonschema_description:"The most seen, up to 10."`
	Flights          []trafficCountRow     `json:"flights" jsonschema_description:"The most seen callsigns, up to 10."`
	Registrations    []trafficCountRow     `json:"registrations" jsonschema_description:"The most seen single aircraft, up to 10."`
	Directions       []trafficDirectionRow `json:"directions" jsonschema_description:"Which way they were flying."`
	Regulars         []regularRow          `json:"regulars" jsonschema_description:"Flights that came at about the same time on 3 days or more and are expected again, soonest first, up to 100."`
	RegularsTotal    int                   `json:"regulars_total"`
}

func ( analysisReply ) APIName() ( name string ) { name = "ZoneAnalysis"; return }

// visitIcon is which silhouette a visit had.
func visitIcon( visit *models.Visit ) ( icon string ) {
	icon = flyover.IconOf( &adsb.Aircraft{
		Hex: visit.Hex , Flight: visit.Flight , Registration: visit.Registration , Type: visit.Type,
		Description: visit.Description , Category: visit.Category , Military: visit.Military,
	} )
	return
}

func tenths( value float64 ) ( result float64 ) {
	result = math.Round( value * 10 ) / 10
	return
}

func newSlotRow( slot *analysis.Slot ) ( row trafficSlotRow ) {
	row = trafficSlotRow{ Hour: slot.Hour , Visits: slot.Visits , WatchedHours: tenths( slot.Watched ) }
	if rate , known := slot.Rate(); known {
		rate = tenths( rate )
		row.PerHour = &rate
	}
	return
}

func newCountRows( counts []analysis.Count ) ( rows []trafficCountRow ) {
	rows = []trafficCountRow{}
	for _ , count := range counts {
		rows = append( rows , trafficCountRow{ Name: count.Key , Description: count.Example.Description , Type: count.Example.Type , Icon: visitIcon( count.Example ) , Count: count.Count , LastAt: count.Example.At } )
	}
	return
}

var compass = [ 8 ]string{ "n" , "ne" , "e" , "se" , "s" , "sw" , "w" , "nw" }

// zoneAnalysis is worked out on every request from what the engine wrote down.
//
// @route("GET /api/zones/{zone_id}/analysis", summary="What usually flies near one of your zones",
//     tag="Flyovers", errors=(404, 409),
//     description="Learned from every aircraft that came near the zone while it was watched: the busy hours, the most seen types, callsigns and aircraft, and the flights that keep coming at about the same time, with when each is expected next. Rates are for the time watched, so hours the zone was off do not count as quiet. Moving the zone starts it over.",
//     mcp="zone_analysis", read_only=True,
// )
func ( handlers *Handlers ) zoneAnalysis( c fiber.Ctx , in *analysisRequest ) ( reply *analysisReply , err error ) {
	location , zone_err := time.LoadLocation( in.TimeZone )
	if zone_err != nil {
		err = refuse( fiber.StatusBadRequest , "time_zone is not a known time zone" )
		return
	}
	zones , err := models.ListZones( handlers.store( c ) , security.UserFrom( c ).ID )
	if err != nil { return }
	var zone *models.Zone
	for _ , each := range zones {
		if each.ID == in.ZoneID { zone = each }
	}
	if zone == nil {
		err = refuse( fiber.StatusNotFound , "no such zone" )
		return
	}
	if zone.TrafficPlace() == "" {
		err = refuse( fiber.StatusConflict , "a zone that goes where you go has no place to learn about" )
		return
	}
	if in.Days == 0 { in.Days = analysisDays }
	within := float64( analysisWithinM )
	if in.WithinM != nil { within = *in.WithinM }
	now := time.Now()
	hours , err := models.ListTraffic( handlers.store( c ) , zone , now.AddDate( 0 , 0 , -in.Days ) )
	if err != nil { return }
	report := analysis.Of( zone , hours , analysis.Options{ WithinM: within , Location: location , Now: now } )
	reply = &analysisReply{
		ZoneID: zone.ID , WatchedHours: tenths( report.WatchedHours ) , WatchedDays: report.WatchedDays , Visits: report.Visits , PerDay: tenths( report.PerDay() ),
		Aircraft: report.Aircraft , Overhead: report.Overhead , Military: report.Military , MedianAltitudeFt: report.MedianAltitudeFt,
		Hours: []trafficSlotRow{} , Week: []trafficWeekdayRow{} , Directions: []trafficDirectionRow{},
		Types: newCountRows( report.Types ) , Flights: newCountRows( report.Flights ) , Registrations: newCountRows( report.Registrations ),
		Regulars: []regularRow{} , RegularsTotal: len( report.Regulars ),
	}
	if report.Since.IsZero() == false { reply.Since = &report.Since }
	if hour , found := report.Busiest(); found { reply.BusiestHour = &hour }
	for index := range report.Hours { reply.Hours = append( reply.Hours , newSlotRow( &report.Hours[ index ] ) ) }
	for weekday := range report.Week {
		row := trafficWeekdayRow{ Weekday: weekday , Hours: []trafficSlotRow{} }
		for index := range report.Week[ weekday ] { row.Hours = append( row.Hours , newSlotRow( &report.Week[ weekday ][ index ] ) ) }
		reply.Week = append( reply.Week , row )
	}
	for index , count := range report.Directions { reply.Directions = append( reply.Directions , trafficDirectionRow{ Direction: compass[ index ] , Count: count } ) }
	for _ , regular := range report.Regulars[ :min( len( report.Regulars ) , regularsMost ) ] {
		reply.Regulars = append( reply.Regulars , regularRow{
			Name: regular.Name , Description: regular.Example.Description , Type: regular.Example.Type , Icon: visitIcon( regular.Example ) , Military: regular.Example.Military,
			UsualMinute: regular.Minute , EarlyMinute: regular.Early , LateMinute: regular.Late,
			SeenDays: regular.SeenDays , WatchedDays: regular.WatchedDays , NextAt: regular.NextAt , Chance: math.Round( regular.Chance * 100 ) / 100,
		} )
	}
	return
}
