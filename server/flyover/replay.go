package flyover

import (
	log "log"
	math "math"
	strings "strings"
	time "time"

	adsb "flyovernotifier/server/adsb"
	db "flyovernotifier/server/db"
	geo "flyovernotifier/server/geo"
	models "flyovernotifier/server/models"
)

const (
	// replayBefore is how much of the flight before the alert is kept, and
	// ReplayAfter how much after the pass was expected.
	replayBefore = 5 * time.Minute
	ReplayAfter  = 2 * time.Minute
	// ReplayMost is how long after the pass the recording goes on, for as long
	// as the aircraft is still heard, and replayLaterApart the least time
	// between two positions from ReplayAfter on.
	ReplayMost       = time.Hour
	replayLaterApart = 20 * time.Second
	// replayLost is how long an aircraft can go unheard before its recording
	// ends.
	replayLost = 90 * time.Second
	// replayApart is the least time between two kept positions. The clocks of
	// two sources differ a little, and closer ones could run backward.
	replayApart = 3 * time.Second
	// replaySaveEvery is how often a recording is written down as it goes.
	replaySaveEvery = 20 * time.Second
	// replaySaveLater is the same from ReplayAfter on.
	replaySaveLater = 2 * time.Minute
	// replayStep is how far apart the points of a predicted path are.
	replayStep = 10 * time.Second
	// estimateM is how far an estimated line goes on each side of the pass.
	estimateM = 15000
	// visitNear is how far from the predicted pass the visit it became can be.
	visitNear = 10 * time.Minute
)

// recording is an alert's flight still being followed.
type recording struct {
	scope  string
	hex    string
	choice adsb.Choice
	replay *models.AlertReplay
	// past is when the part around the pass is over, until when all of it is.
	past   time.Time
	until  time.Time
	heard  time.Time
	saved  time.Time
}

func replayFix( point geo.Point , at time.Time , altitude_ft float64 , known bool ) ( fix models.ReplayFix ) {
	fix = models.ReplayFix{ Point: point , At: at.UTC() }
	if known {
		feet := math.Round( altitude_ft )
		fix.AltitudeFt = &feet
	}
	return
}

// Expected is the predicted path with the time at each point of it.
func Expected( aircraft *adsb.Aircraft , length time.Duration , now time.Time ) ( fixes []models.ReplayFix ) {
	plane := geo.Plane{ Origin: geo.Point{ Lat: aircraft.Lat , Lon: aircraft.Lon } }
	fixes = []models.ReplayFix{}
	moving , ok := takeOff( aircraft , plane , now )
	if ok == false { return }
	fixes = append( fixes , replayFix( plane.Unflatten( moving.spot ) , now , moving.altitude , true ) )
	moving.legs( length , func( each *leg ) {
		in := each.at + step
		if in % replayStep != 0 && in < length && moving.landed() == false { return }
		fixes = append( fixes , replayFix( plane.Unflatten( each.to ) , now.Add( in ) , each.to_feet , true ) )
	} )
	return
}

// record begins following the aircraft an alert was about.
func ( engine *Engine ) record( scope string , alert *models.FlyoverAlert , zone *models.Zone , aircraft *adsb.Aircraft , pass *Pass , choice adsb.Choice , now time.Time ) {
	current := &recording{ scope: scope , hex: aircraft.Hex , choice: choice , past: alert.PassAt.Add( ReplayAfter ) , until: alert.PassAt.Add( ReplayMost ) , heard: now }
	current.replay = &models.AlertReplay{
		AlertID: alert.ID , UserID: alert.UserID , CreatedAt: alert.CreatedAt , Zone: models.ReplayZoneOf( &zone.ZoneSettings ) , Rule: ruleAtAlert( alert , &zone.ZoneSettings ),
		Predicted: Expected( aircraft , ( pass.ClosestIn + time.Minute ).Round( step ) , now ) , Flown: []models.ReplayFix{},
	}
	for _ , each := range engine.feed.Heard( aircraft.Hex , choice , now.Add( -replayBefore ) ) {
		current.add( replayFix( each.Point , each.At , each.AltitudeFt , each.HasAltitude ) )
	}
	current.take( aircraft )
	engine.recordings = append( engine.recordings , current )
}

func ( current *recording ) add( fix models.ReplayFix ) ( added bool ) {
	flown := current.replay.Flown
	apart := replayApart
	if fix.At.After( current.past ) { apart = replayLaterApart }
	if len( flown ) > 0 && fix.At.Sub( flown[ len( flown ) - 1 ].At ) < apart { return }
	current.replay.Flown = append( flown , fix )
	added = true
	return
}

func ( current *recording ) take( aircraft *adsb.Aircraft ) {
	if current.add( replayFix( geo.Point{ Lat: aircraft.Lat , Lon: aircraft.Lon } , aircraft.SeenAt , aircraft.AltitudeFt , aircraft.HasAltitude ) ) { current.heard = aircraft.SeenAt }
}

// follow adds where the aircraft of one scope's recordings are now, and ends
// those that are over. A recording that cannot be saved is dropped: it must
// not stop the alerts.
func ( engine *Engine ) follow( scope string , store *db.Store , aircraft func( adsb.Choice ) []adsb.Aircraft , now time.Time ) {
	kept := []*recording{}
	for _ , current := range engine.recordings {
		if current.scope != scope {
			kept = append( kept , current )
			continue
		}
		landed := false
		seen := aircraft( current.choice )
		for index := range seen {
			if seen[ index ].Hex != current.hex { continue }
			current.take( &seen[ index ] )
			landed = seen[ index ].OnGround
		}
		current.replay.Done = landed || now.After( current.until ) || now.Sub( current.heard ) > replayLost
		every := replaySaveEvery
		if now.After( current.past ) { every = replaySaveLater }
		if current.replay.Done || now.Sub( current.saved ) >= every {
			current.saved = now
			if err := models.SaveAlertReplay( store , current.replay ); err != nil {
				log.Printf( "[flyover] %s: a replay was not kept: %v" , scope , err )
				continue
			}
		}
		if current.replay.Done == false { kept = append( kept , current ) }
	}
	engine.recordings = kept
}

// keepReplays writes down what there is of every recording as the server
// stops.
func ( engine *Engine ) keepReplays() {
	for _ , current := range engine.recordings {
		current.replay.Done = true
		store , release , err := engine.manager.Acquire( current.scope )
		if err == nil {
			err = models.SaveAlertReplay( store , current.replay )
			release()
		}
		if err != nil { log.Printf( "[flyover] %s: a replay was not kept: %v" , current.scope , err ) }
	}
	engine.recordings = nil
}

// RuleOf is what a zone with these settings counts as a pass of the aircraft
// an alert was about.
func RuleOf( alert *models.FlyoverAlert , settings *models.ZoneSettings ) ( rule *models.ReplayRule ) {
	rule = &models.ReplayRule{ Mode: settings.Mode , Kind: KindOf( alertAircraft( alert ) ) , HeardAboveDb: settings.HeardAbove() , MaxAltitudeFt: settings.MaxAltitudeFt }
	if settings.Shape != models.ShapeFollow { rule.ElevationFt = settings.ElevationFt }
	rule.OverheadCounts = alert.Military && settings.MilitaryOverhead()
	rule.IgnoreHeight = settings.IgnoreHeight
	return
}

// ruleAtAlert is what is kept with a recording. What the zone hears had no part
// in an alert about a chosen aircraft.
func ruleAtAlert( alert *models.FlyoverAlert , settings *models.ZoneSettings ) ( rule *models.ReplayRule ) {
	if alert.PlaneAlertID == "" { rule = RuleOf( alert , settings ) }
	return
}

// reachEveryM is what a Hearing's reach is rounded to, so that a flight has
// few different areas to draw.
const reachEveryM = 50

// Hearing is how one position counted for a zone.
type Hearing struct {
	// Db is the estimated level at the zone's nearest edge.
	Db float64
	// ReachM is how far from that edge the aircraft is heard at the height it
	// had. Audible is false when it is too high to be heard at all, and Near
	// when it is so far away that nothing could be.
	ReachM  float64
	Audible bool
	Near    bool
	// Counts is whether the zone's rule took it for a pass there.
	Counts bool
}

// Judge is how a zone's rule counted a position. known is false without a
// place or a height to go by.
func Judge( zone *models.ReplayZone , rule *models.ReplayRule , fix models.ReplayFix ) ( heard Hearing , known bool ) {
	if zone == nil || rule == nil || fix.AltitudeFt == nil { return }
	shape := shapeOfReplay( zone )
	aside := shape.Distance( shape.Plane.Flatten( fix.Point ) )
	above := math.Max( 0 , *fix.AltitudeFt - rule.ElevationFt ) * geo.MetersPerFt
	heard.Db = Loudness( rule.Kind , math.Hypot( aside , above ) )
	wanted := Wanted{ HeardAboveDb: rule.HeardAboveDb , IgnoreHeight: rule.IgnoreHeight }
	reach_above := above
	if rule.IgnoreHeight { reach_above = 0 }
	heard.ReachM , heard.Audible = Reach( rule.Kind , reach_above , rule.HeardAboveDb )
	heard.ReachM = math.Round( heard.ReachM / reachEveryM ) * reachEveryM
	heard.Near = aside <= audibleMostM
	heard.Counts = wanted.level( rule.Kind , aside , above ) >= rule.HeardAboveDb || ( rule.OverheadCounts && aside == 0 )
	if rule.Mode == models.ModeOverhead { heard.Counts = aside == 0 }
	if rule.MaxAltitudeFt > 0 && *fix.AltitudeFt > rule.MaxAltitudeFt { heard.Counts = false }
	known = true
	return
}

// HearableArea is the outline of where an aircraft is heard from a zone's edge
// with that reach.
func HearableArea( zone *models.ReplayZone , reach_m float64 ) ( outline []geo.Point ) {
	outline = shapeOfReplay( zone ).Grown( reach_m )
	return
}

// shapeOfReplay is the zone to measure from.
func shapeOfReplay( zone *models.ReplayZone ) ( shape *Shape ) {
	if zone.Shape == models.ShapePolygon {
		shape = NewPolygon( zone.Points )
	} else {
		shape = NewCircle( zone.Center , zone.RadiusM )
	}
	return
}

// AroundPass is the part of a flown path that belongs to the pass an alert was
// about. What comes after is a flight that may well come back.
func AroundPass( alert *models.FlyoverAlert , flown []models.ReplayFix ) ( part []models.ReplayFix ) {
	part = flown
	for index := range flown {
		if flown[ index ].At.After( alert.PassAt.Add( ReplayAfter ) ) {
			part = flown[ :index ]
			return
		}
	}
	return
}

// SameFlight is whether an aircraft with an alert's address is still on the
// flight it was on then.
func SameFlight( alert *models.FlyoverAlert , aircraft *adsb.Aircraft ) ( same bool ) {
	// An alert is named by the callsign when there was one.
	named := alert.Name != alert.Registration && strings.EqualFold( alert.Name , alert.Hex ) == false
	same = aircraft.Hex == alert.Hex && ( named == false || aircraft.Flight == "" || aircraft.Flight == alert.Name )
	return
}

// FollowArea is the circle to ask about to keep hearing an aircraft that is
// here. It stays the same over some of the way, so that following one does not
// look like a new place every few seconds.
func FollowArea( here geo.Point ) ( area adsb.Area ) {
	area = adsb.Area{ Lat: math.Round( here.Lat * 2 ) / 2 , Lon: math.Round( here.Lon * 2 ) / 2 , RadiusNm: 45 }
	return
}

// Closest is where a flown path came nearest to a zone's edge, and how near.
// Over the zone, where the distance is 0, it is the point nearest its middle.
// found is false when the path ends before it starts going away again.
func Closest( zone *models.ReplayZone , flown []models.ReplayFix ) ( nearest models.ReplayFix , distance_m float64 , found bool ) {
	if zone == nil || len( flown ) < 2 { return }
	shape := shapeOfReplay( zone )
	least := math.Inf( 1 )
	last := 0.0
	for index := 1; index < len( flown ); index++ {
		from , to := &flown[ index - 1 ] , &flown[ index ]
		a , b := shape.Plane.Flatten( from.Point ) , shape.Plane.Flatten( to.Point )
		pieces := math.Ceil( math.Hypot( b.X - a.X , b.Y - a.Y ) / joinEveryM ) + 1
		for piece := 0.0; piece <= pieces; piece++ {
			part := piece / pieces
			spot := geo.XY{ X: a.X + part * ( b.X - a.X ) , Y: a.Y + part * ( b.Y - a.Y ) }
			aside := shape.Distance( spot )
			away := aside + math.Hypot( spot.X , spot.Y ) / 1e6
			last = away
			if away >= least { continue }
			least , distance_m = away , aside
			nearest = models.ReplayFix{ Point: shape.Plane.Unflatten( spot ) , At: from.At.Add( time.Duration( part * float64( to.At.Sub( from.At ) ) ) ) , AltitudeFt: from.AltitudeFt }
			if from.AltitudeFt != nil && to.AltitudeFt != nil {
				feet := math.Round( *from.AltitudeFt + part * ( *to.AltitudeFt - *from.AltitudeFt ) )
				nearest.AltitudeFt = &feet
			}
		}
	}
	found = last > least
	return
}

// VisitOf is the visit an alert's pass became, when the aircraft was seen
// coming past, else nil.
func VisitOf( alert *models.FlyoverAlert , hours []*models.TrafficHour ) ( visit *models.Visit ) {
	for _ , hour := range hours {
		for index := range hour.Visits {
			each := &hour.Visits[ index ]
			if each.Hex != alert.Hex || each.At.Sub( alert.PassAt ).Abs() > visitNear { continue }
			if visit == nil || each.At.Sub( alert.PassAt ).Abs() < visit.At.Sub( alert.PassAt ).Abs() { visit = each }
		}
	}
	return
}

// Estimate is a straight line for an alert from before flights were recorded,
// through where it passed the zone. visit, when there is one, gives the
// heading it really had. The line is empty when it is not known which side it
// passed on.
func Estimate( alert *models.FlyoverAlert , settings *models.ZoneSettings , visit *models.Visit ) ( line []geo.Point ) {
	zone := models.ReplayZoneOf( settings )
	if zone == nil { return }
	shape := shapeOfReplay( zone )
	heading , aside := geo.Normalize( alert.FromDeg + 180 ) , 0.0
	toward := 0.0
	switch {
	case visit != nil:
		heading , aside = visit.TrackDeg , visit.AwayM
		// It came from one side of its own line through the middle, and that
		// is the side it passed on.
		toward = geo.Normalize( heading - 90 )
		if geo.Turn( heading + 180 , alert.FromDeg ) < 0 { toward = geo.Normalize( heading + 90 ) }
		if zone.Shape == models.ShapePolygon && aside > 0 {
			// AwayM is to the edge, so out to the furthest corner that way.
			angle , furthest := toward * math.Pi / 180 , math.Inf( -1 )
			for _ , corner := range shape.Polygon { furthest = math.Max( furthest , corner.X * math.Sin( angle ) + corner.Y * math.Cos( angle ) ) }
			aside += furthest
		}
	case alert.Overhead == false:
		return
	}
	middle := geo.Move( shape.Plane.Origin , toward , aside )
	line = []geo.Point{ geo.Move( middle , heading + 180 , estimateM ) , middle , geo.Move( middle , heading , estimateM ) }
	return
}
