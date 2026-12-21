package flyover

import (
	log "log"
	math "math"
	slices "slices"
	sync "sync"
	time "time"

	adsb "flyovernotifier/server/adsb"
	config "flyovernotifier/server/config"
	db "flyovernotifier/server/db"
	flights "flyovernotifier/server/flights"
	geo "flyovernotifier/server/geo"
	instances "flyovernotifier/server/instances"
	models "flyovernotifier/server/models"
)

const (
	// lookEvery is how often the zones are checked against the aircraft.
	lookEvery = 5 * time.Second
	// cooldown is how long an aircraft must have stopped counting for a zone
	// before it can alert there again: a circling one alerts once.
	cooldown = 15 * time.Minute
	// A pass is confirmed when this many position reports in a row, over at
	// least confirmFor, all predict it: an aircraft in a turn points at a zone
	// for a moment without ever going there.
	agreeing   = 3
	confirmFor = 20 * time.Second
	// confirmEarly is how long before the warning time a pass is first looked
	// for, so that confirming it does not use up the warning.
	confirmEarly = 45 * time.Second
	// Light aircraft and helicopters turn as they like, so their passes are
	// only believed this close to starting.
	wanderingWithin = 30 * time.Second
	// One first heard this close has no time to be confirmed in full, and
	// needs only agreeingLate reports.
	soon         = 15 * time.Second
	agreeingLate = 2
	// fastestKt is what the questions to the sources allow for.
	fastestKt = 600
	// aroundNm is how far around a person aircraft are shown.
	aroundNm = 40
	// lookLeast is the least time between two looks, however often people
	// move their maps.
	lookLeast = time.Second
)

// Alerter sends what the engine decided. It must not block: see server/push.
type Alerter func( scope string , alert *models.FlyoverAlert , ways models.AlertWays )

// sighting is one aircraft at one zone, or at the places of one plane alert.
type sighting struct {
	// reports is how many in a row predicted the pass, from firstFix to lastFix.
	reports  int
	firstFix time.Time
	lastFix  time.Time
	// counted is when it last counted for the zone, alerted when it was told.
	counted time.Time
	alerted time.Time
}

type sightingKey struct {
	// zone is a zone's id, or a plane alert's.
	zone string
	hex  string
	// event is which of models.AirportEvents it is about, else empty.
	event string
}

// Engine checks every zone against every aircraft, every few seconds.
type Engine struct {
	manager  *instances.Manager
	settings *config.Holder
	feed     *adsb.Feed
	live     *Live
	views    *Views
	alert    Alerter
	// Tell nudges open pages when there are new alerts (server/changes).
	Tell func( scope string , topic string )

	// Arrivals knows what aircraft do at airports, set by main.go. Nil is fine:
	// alerts about airports then tell only about what comes near.
	Arrivals *flights.Arrivals

	// Only look touches these, from one goroutine.
	sightings map[ sightingKey ]*sighting
	// started is when plane alerts were first checked since the server started.
	started time.Time
	seeded    map[ string ]bool
	traffic   *traffic
	// recordings is the flights of the latest alerts (replay.go).
	recordings []*recording

	stop chan struct{}
	done sync.WaitGroup
}

func NewEngine( manager *instances.Manager , settings *config.Holder , feed *adsb.Feed , live *Live , views *Views , alert Alerter ) ( engine *Engine ) {
	engine = &Engine{
		manager:   manager,
		settings:  settings,
		feed:      feed,
		live:      live,
		views:     views,
		alert:     alert,
		sightings: map[ sightingKey ]*sighting{},
		seeded:    map[ string ]bool{},
		traffic:   newTraffic(),
		stop:      make( chan struct{} ),
	}
	return
}

// Start begins looking, on its own goroutine for the same reason as the feed.
func ( engine *Engine ) Start() {
	engine.done.Add( 1 )
	go func() {
		defer engine.done.Done()
		ticker := time.NewTicker( lookEvery )
		defer ticker.Stop()
		for {
			engine.safely()
			select {
			case <-engine.stop:
				return
			case <-ticker.C:
			case <-engine.views.wake:
				// Someone moved their map: do not make them wait for a tick.
				select {
				case <-engine.stop:
					return
				case <-time.After( lookLeast ):
				}
			}
		}
	}()
}

func ( engine *Engine ) Close() {
	close( engine.stop )
	engine.done.Wait()
	engine.keepTraffic( time.Now() )
	engine.keepReplays()
}

// safely keeps one bad look from ending all the ones after it.
func ( engine *Engine ) safely() {
	defer func() {
		if failure := recover(); failure != nil { log.Printf( "[flyover] a look failed: %v" , failure ) }
	}()
	engine.look( time.Now() )
}

// WantedFor is what a zone asks for, and where it is. ok is false for a zone
// that follows someone whose position is not known.
func WantedFor( zone *models.Zone , spot Spot , has_spot bool ) ( wanted Wanted , ok bool ) {
	wanted = Wanted{
		ElevationFt:   zone.ElevationFt,
		Overhead:      zone.Mode == models.ModeOverhead,
		HeardAboveDb:  zone.HeardAbove(),
		MaxAltitudeFt: zone.MaxAltitudeFt,
		MilitaryOverhead: zone.MilitaryOverhead(),
		IgnoreHeight:     zone.IgnoreHeight,
		Lead:          zone.Lead(),
		Steady:        zone.SteadyOnly(),
		TurnsFor:      time.Duration( zone.SteadyTurnOr() ) * time.Second,
		AnywayWithin:  time.Duration( zone.SteadyAnywaySeconds ) * time.Second,
	}
	switch zone.Shape {
	case models.ShapePolygon:
		if len( zone.Points ) < 3 { return }
		wanted.Shape = NewPolygon( zone.Points )
	case models.ShapeFollow:
		if has_spot == false { return }
		if spot.HasElevation { wanted.ElevationFt = spot.ElevationFt }
		wanted.Shape = NewCircle( spot.Point , zone.RadiusM )
	default:
		wanted.Shape = NewCircle( zone.Center , zone.RadiusM )
	}
	ok = true
	return
}

// AreaFor is the circle of aircraft that could matter to a zone.
func AreaFor( wanted Wanted ) ( area adsb.Area ) {
	reach := ( wanted.Shape.ReachM + audibleMostM ) / geo.MetersPerNm + ( wanted.Lead + confirmEarly ).Hours() * fastestKt
	area = adsb.Area{ Lat: wanted.Shape.Plane.Origin.Lat , Lon: wanted.Shape.Plane.Origin.Lon , RadiusNm: int( math.Min( math.Ceil( reach ) , adsb.MaxRadiusNm ) ) }
	return
}

// AroundArea is the circle of aircraft shown to a person around where they are.
func AroundArea( spot Spot ) ( area adsb.Area ) {
	area = adsb.Area{ Lat: spot.Lat , Lon: spot.Lon , RadiusNm: aroundNm }
	return
}

// ChoiceOf is the aircraft sources a person wants.
func ChoiceOf( prefs *models.FlyoverPrefs ) ( choice adsb.Choice ) {
	choice = adsb.NewChoice( prefs.SourcesOff , prefs.OwnSourcesOnly )
	return
}

func ( engine *Engine ) look( now time.Time ) {
	if engine.settings.Get().Flyover.Enabled == false {
		engine.feed.Watch( nil )
		return
	}
	// Merged once for everyone who sees the same sources.
	merged := map[ adsb.Choice ][]adsb.Aircraft{}
	aircraft := func( choice adsb.Choice ) ( list []adsb.Aircraft ) {
		list , known := merged[ choice.Seen() ]
		if known == false {
			list = engine.feed.Aircraft( choice )
			merged[ choice.Seen() ] = list
		}
		return
	}
	askers := []adsb.Asker{}
	failures := engine.manager.EachScope( func( scope string , store *db.Store ) ( err error ) {
		// The control database holds no zones.
		if scope == instances.ControlScope { return }
		found , err := engine.lookAt( scope , store , aircraft , now )
		askers = append( askers , found... )
		return
	} )
	for scope , failure := range failures { log.Printf( "[flyover] %s: %v" , scope , failure ) }
	engine.feed.Watch( askers )
	engine.forget( now )
}

// lookAt checks one instance's zones and answers what its people need asked.
func ( engine *Engine ) lookAt( scope string , store *db.Store , aircraft func( adsb.Choice ) []adsb.Aircraft , now time.Time ) ( askers []adsb.Asker , err error ) {
	engine.follow( scope , store , aircraft , now )
	zones , err := models.ListZones( store , 0 )
	if err != nil { return }
	located := engine.live.People( scope )
	viewing := engine.views.Of( scope )
	alerts , err := models.ListPlaneAlerts( store , 0 )
	if err != nil { return }
	// An airport's needs no zone.
	airports := slices.ContainsFunc( alerts , func( alert *models.PlaneAlert ) bool { return alert.Enabled && alert.Airport != nil } )
	if len( zones ) == 0 && len( located ) == 0 && len( viewing ) == 0 && airports == false { return }
	users , err := models.ListUsers( store )
	if err != nil { return }
	active := map[ uint64 ]bool{}
	for _ , user := range users { active[ user.ID ] = user.Disabled() == false }
	if err = engine.seed( scope , store , now ); err != nil { return }
	records , err := models.SourcesWithKeys( store )
	if err != nil { return }
	areas := map[ uint64 ][]adsb.Area{}
	learning := map[ uint64 ][]adsb.Area{}
	choices := map[ uint64 ]adsb.Choice{}
	choiceOf := func( user_id uint64 ) ( choice adsb.Choice , choice_err error ) {
		choice , known := choices[ user_id ]
		if known { return }
		prefs , choice_err := models.GetFlyoverPrefs( store , user_id )
		if choice_err != nil { return }
		choice = ChoiceOf( prefs )
		choices[ user_id ] = choice
		return
	}
	for _ , user_id := range located {
		spot , fresh := engine.live.Get( scope , user_id )
		if fresh == false || active[ user_id ] == false { continue }
		areas[ user_id ] = append( areas[ user_id ] , AroundArea( spot ) )
	}
	told := false
	for _ , zone := range zones {
		if zone.Enabled == false || active[ zone.UserID ] == false { continue }
		zone = zone.Loud( now )
		// A zone that is on learns all the time, whenever it alerts.
		alerting := zone.AlertsWithin( now , zone.Lead() )
		if alerting == false && zone.TrafficPlace() == "" { continue }
		spot , has_spot := engine.live.For( scope , zone )
		wanted , ok := WantedFor( zone , spot , has_spot )
		if ok == false { continue }
		area := []adsb.Area{ AreaFor( wanted ) }
		if alerting {
			areas[ zone.UserID ] = append( areas[ zone.UserID ] , area... )
		} else {
			learning[ zone.UserID ] = append( learning[ zone.UserID ] , area... )
		}
		choice , choice_err := choiceOf( zone.UserID )
		if choice_err != nil {
			err = choice_err
			return
		}
		seen := aircraft( choice )
		engine.traffic.observe( scope , zone , seen , engine.feed.Waiting( area , choice ) == false && engine.feed.Healthy( area , choice ) , now )
		if alerting == false { continue }
		early := wanted
		early.Lead += confirmEarly
		for index := range seen {
			each := &seen[ index ]
			if Unwanted( zone , each ) != "" { continue }
			pass , found := Predict( each , early , now )
			if found == false {
				engine.missed( zone , each )
				continue
			}
			if zone.AlertsAt( now.Add( pass.StartsIn ) ) == false { continue }
			if engine.due( zone , each , &pass , wanted.Lead , now ) == false { continue }
			alert := newAlert( zone , each , &pass , now )
			alert.Recorded = true
			if save_err := models.SaveFlyoverAlert( store , alert ); save_err != nil {
				err = save_err
				return
			}
			engine.sightings[ sightingKey{ zone.ID , each.Hex , "" } ].alerted = now
			engine.record( scope , alert , zone , each , &pass , choice , now )
			told = true
			if alert.Quiet == false { engine.alert( scope , alert , zone.Ways() ) }
		}
	}
	found , err := engine.planeAlerts( scope , store , alerts , zones , active , choiceOf , aircraft , areas , learning , now )
	if err != nil { return }
	told = told || found
	// Someone with a map open is an asker, with or without areas of their own.
	for user_id := range viewing {
		if _ , has := areas[ user_id ]; has == false && active[ user_id ] { areas[ user_id ] = nil }
	}
	for user_id := range learning {
		if _ , has := areas[ user_id ]; has == false { areas[ user_id ] = nil }
	}
	for user_id , wanted := range areas {
		choice , choice_err := choiceOf( user_id )
		if choice_err != nil {
			err = choice_err
			return
		}
		askers = append( askers , adsb.Asker{ Areas: wanted , Views: viewing[ user_id ] , Learning: learning[ user_id ] , Choice: choice , Keys: engine.keysFor( scope , store , records , user_id ) } )
	}
	if told && engine.Tell != nil { engine.Tell( scope , "flyover_alerts" ) }
	// What was learned is not worth stopping the alerts for.
	if engine.traffic.due( scope , now ) {
		if traffic_err := engine.saveTraffic( scope , store , now ); traffic_err != nil { log.Printf( "[flyover] %s: what flew near was not kept: %v" , scope , traffic_err ) }
	}
	return
}

// keysFor is the keys a person's questions go out with: their own, else their
// instance's. A source with neither is left out, and is asked with the
// server's.
func ( engine *Engine ) keysFor( scope string , store *db.Store , records map[ uint64 ]map[ string ]*models.SourceRecord , user_id uint64 ) ( keys map[ string ]adsb.Key ) {
	keys = map[ string ]adsb.Key{}
	add := func( holder string , holder_id uint64 ) {
		for name , record := range records[ holder_id ] {
			// One that cannot be read goes in empty, and shows as failing.
			secret , _ := record.OpenKey( store )
			keys[ name ] = adsb.Key{ Holder: holder , Secret: secret , Spend: engine.spender( scope , holder_id ) }
		}
	}
	add( adsb.InstanceHolder( scope ) , 0 )
	add( adsb.PersonHolder( scope , user_id ) , user_id )
	return
}

// spender counts requests in the database the key is in, which is borrowed
// each time: the feed asks long after this look is over.
func ( engine *Engine ) spender( scope string , holder_id uint64 ) ( spend func( string , int , int , time.Time ) ( bool , error ) ) {
	spend = func( name string , cost int , daily int , now time.Time ) ( ok bool , err error ) {
		store , release , err := engine.manager.Acquire( scope )
		if err != nil { return }
		defer release()
		ok , err = models.SpendSource( store , holder_id , name , cost , daily , now )
		return
	}
	return
}

// seed remembers the last few minutes' alerts once per scope, so a restart
// does not repeat them.
func ( engine *Engine ) seed( scope string , store *db.Store , now time.Time ) ( err error ) {
	if engine.seeded[ scope ] { return }
	alerts , err := models.ListFlyoverAlerts( store , 0 )
	if err != nil { return }
	for _ , alert := range alerts {
		ago := now.Sub( alert.CreatedAt )
		if ago > planeSeenBefore { break }
		if alert.PlaneAlertID != "" {
			// It may have been there ever since.
			engine.sightings[ sightingKey{ alert.PlaneAlertID , alert.Hex , alert.Event } ] = &sighting{ counted: now , alerted: alert.CreatedAt }
			continue
		}
		if ago > cooldown { continue }
		key := sightingKey{ alert.ZoneID , alert.Hex , "" }
		if engine.sightings[ key ] == nil { engine.sightings[ key ] = &sighting{ counted: alert.CreatedAt , alerted: alert.CreatedAt } }
	}
	engine.seeded[ scope ] = true
	return
}

// due is whether this is the moment to alert about a predicted pass: it is
// confirmed, and within the warning time.
func ( engine *Engine ) due( zone *models.Zone , aircraft *adsb.Aircraft , pass *Pass , lead time.Duration , now time.Time ) ( result bool ) {
	key := sightingKey{ zone.ID , aircraft.Hex , "" }
	seen := engine.sightings[ key ]
	if seen == nil {
		seen = &sighting{}
		engine.sightings[ key ] = seen
	}
	if seen.alerted.IsZero() == false && now.Sub( seen.counted ) > cooldown { *seen = sighting{} }
	if aircraft.SeenAt.After( seen.lastFix ) {
		if seen.reports == 0 { seen.firstFix = aircraft.SeenAt }
		seen.lastFix = aircraft.SeenAt
		seen.reports++
	}
	seen.counted = now
	if seen.alerted.IsZero() == false || pass.StartsIn > lead { return }
	if wanders( KindOf( aircraft ) ) && pass.StartsIn > wanderingWithin { return }
	result = seen.reports >= agreeing && seen.lastFix.Sub( seen.firstFix ) >= confirmFor
	if pass.StartsIn < soon && seen.reports >= agreeingLate { result = true }
	return
}

// wanders is whether a kind of aircraft seldom holds a course for long.
func wanders( kind string ) ( result bool ) {
	result = kind == KindPiston || kind == KindHelicopter
	return
}

// missed starts the count of agreeing reports again.
func ( engine *Engine ) missed( zone *models.Zone , aircraft *adsb.Aircraft ) {
	if seen := engine.sightings[ sightingKey{ zone.ID , aircraft.Hex , "" } ]; seen != nil { seen.reports = 0 }
}

func ( engine *Engine ) forget( now time.Time ) {
	for key , seen := range engine.sightings {
		if now.Sub( seen.counted ) > key.away() { delete( engine.sightings , key ) }
	}
}

func newAlert( zone *models.Zone , aircraft *adsb.Aircraft , pass *Pass , now time.Time ) ( alert *models.FlyoverAlert ) {
	alert = &models.FlyoverAlert{
		UserID:       zone.UserID,
		ZoneID:       zone.ID,
		ZoneName:     zone.Name,
		Hex:          aircraft.Hex,
		Name:         aircraft.Name(),
		Registration: aircraft.Registration,
		Type:         aircraft.Type,
		Description:  aircraft.Description,
		Category:     aircraft.Category,
		Military:     aircraft.Military,
		CreatedAt:    now.UTC(),
		PassAt:       now.Add( pass.ClosestIn ).UTC(),
		DistanceM:    math.Round( pass.DistanceM ),
		AltitudeFt:   math.Round( pass.AltitudeFt ),
		FromDeg:      math.Round( pass.FromDeg ),
		LoudestDb:    math.Round( pass.LoudestDb ),
		Overhead:     pass.Overhead(),
		Quiet:        zone.Quiet( now ),
	}
	return
}
