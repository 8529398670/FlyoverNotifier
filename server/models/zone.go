package models

import (
	errors "errors"
	math "math"
	sort "sort"
	strings "strings"
	time "time"
	utf8 "unicode/utf8"

	db "flyovernotifier/server/db"
	encryption "flyovernotifier/server/encryption"
	geo "flyovernotifier/server/geo"
)

// A zone is a place someone watches: a circle, a polygon, or a circle around
// wherever they are.
const (
	ShapeCircle  = "circle"
	ShapePolygon = "polygon"
	ShapeFollow  = "follow"
)

// What a zone alerts for.
const (
	// ModeHearing: probably loud enough to hear from the zone.
	ModeHearing = "hearing"
	// ModeOverhead: the path crosses the zone.
	ModeOverhead = "overhead"
	// ModeMilitary: ModeHearing, for military aircraft only.
	ModeMilitary = "military"
)

const (
	MaxZonesPerUser  = 100
	ZoneNameMax      = 80
	ZonePointsMax    = 100
	ZoneRadiusMinM   = 50
	ZoneRadiusMaxM   = 80000
	// zoneReachMaxM is how far a polygon's corners may be from its middle.
	zoneReachMaxM    = 120000
)

var (
	ErrZoneLimit    = errors.New( "you already have the most zones allowed" )
	ErrZoneName     = errors.New( "a zone needs a name of 1-80 characters" )
	ErrZonePlace    = errors.New( "the zone's position is not valid" )
	ErrZonePolygon  = errors.New( "a polygon needs 3-100 corners, no more than 120 km from its middle" )
	ErrZoneQuiet    = errors.New( "quiet hours need a start and an end as HH:MM, and a known time zone" )
)

// ZoneSettings is everything a person chooses about a zone.
type ZoneSettings struct {
	Name  string `json:"name"`
	Shape string `json:"shape"`
	// Center is the middle of a circle. A polygon has Points instead, and a
	// zone that follows has neither.
	Center  geo.Point   `json:"center"`
	RadiusM float64     `json:"radius_m"`
	Points  []geo.Point `json:"points"`

	Mode        string `json:"mode"`
	Sensitivity int    `json:"sensitivity"`
	// HeardAboveDb is the least estimated level that counts as hearable. 0 is
	// from before it could be chosen, or from a caller who gave a Sensitivity:
	// see HeardAbove.
	HeardAboveDb float64 `json:"heard_above_db,omitempty"`
	LeadMinutes  float64 `json:"lead_minutes"`
	// MaxAltitudeFt is above sea level; 0 is no limit.
	MaxAltitudeFt float64 `json:"max_altitude_ft"`
	ElevationFt   float64 `json:"elevation_ft"`
	// Turning is whether an aircraft still in a turn counts by where it is
	// expected to straighten. Off, as it is for a zone from before there was a
	// choice, it has to be coming however the turn ends: see SteadyOnly.
	Turning bool `json:"turning,omitempty"`
	// SteadyTurnSeconds is how long a turn might still go on, for SteadyOnly.
	// 0 is from before it could be chosen: see SteadyTurnOr.
	SteadyTurnSeconds int `json:"steady_turn_seconds,omitempty"`
	// SteadyAnywaySeconds is how soon a pass has to start for an aircraft to
	// count while it is still turning. 0 is never.
	SteadyAnywaySeconds int `json:"steady_anyway_seconds,omitempty"`
	// MilitaryByEar is whether a military aircraft that crosses the zone has to
	// be loud enough like any other. Off, as it is for a zone from before there
	// was a choice, crossing it is enough: see MilitaryOverhead.
	MilitaryByEar bool `json:"military_by_ear,omitempty"`
	// IgnoreHeight judges how loud an aircraft is by how far to the side it
	// passes alone, as if it flew at the ground.
	IgnoreHeight bool `json:"ignore_height,omitempty"`
	// Filter is which aircraft it alerts about, empty for all of them.
	Filter ZoneFilter `json:"filter,omitzero"`
	// QuietFrom and QuietTo are HH:MM in TimeZone, both empty for none. An
	// alert in between is kept in the history and not sent.
	QuietFrom string `json:"quiet_from"`
	QuietTo   string `json:"quiet_to"`
	TimeZone  string `json:"time_zone"`
	Enabled   bool   `json:"enabled"`
	Push      bool   `json:"push"`
	IPB       bool   `json:"ipb"`
	Pushover  bool   `json:"pushover,omitempty"`
	// Urgency is for Pushover and iPB. Empty is from before there was a
	// choice, and means high: see UrgencyOr.
	Urgency   string `json:"urgency,omitempty"`
	// Sound is what Pushover plays, empty for the person's usual one.
	Sound     string `json:"sound,omitempty"`
	// AlertWhen is when the zone alerts: see zone_watch.go. Windows are for
	// WhenTimes, in TimeZone. WatchMinutes is how long a watch of it was last
	// asked to be.
	AlertWhen    string        `json:"alert_when,omitempty"`
	Windows      []AlertWindow `json:"windows,omitempty"`
	WatchMinutes int           `json:"watch_minutes,omitempty"`
	// ThereOn is what counts as being there, for WhenThere: see zone_there.go.
	// ThereDistanceM and ThereSeconds are how near the middle and for how long,
	// for ThereArrive. ThereKeepGPS leaves zones that follow the person on too.
	ThereOn        string  `json:"there_on,omitempty"`
	ThereDistanceM float64 `json:"there_distance_m,omitempty"`
	ThereSeconds   int     `json:"there_seconds,omitempty"`
	ThereKeepGPS   bool    `json:"there_keep_gps,omitempty"`
}

type Zone struct {
	ID     string `json:"id"`
	UserID uint64 `json:"user_id"`
	ZoneSettings
	// DeviceID is the one device a zone that follows goes around, as that
	// device named itself, and DeviceName what to call it. Empty for one that
	// goes around whichever device said last where it is. Not settings: a copy
	// someone else makes has none.
	DeviceID   string    `json:"device_id,omitempty"`
	DeviceName string    `json:"device_name,omitempty"`
	// WatchUntil is when the watch someone started ends, nil for none.
	WatchUntil *time.Time `json:"watch_until,omitempty"`
	// Switches is when the zone switches itself over, from on to off or back,
	// soonest first: see zone_switch.go. SwitchMinutes is how long it was last
	// switched for.
	Switches      []time.Time `json:"switches,omitempty"`
	SwitchMinutes int         `json:"switch_minutes,omitempty"`
	// Arrivals is which of the person's devices are there, for WhenThere, and
	// ThereSetAt when what counts as there was last changed.
	Arrivals   []Arrival `json:"arrivals,omitempty"`
	ThereSetAt time.Time `json:"there_set_at,omitzero"`
	// PausedBy is the zone someone is at while this one, which follows them, is
	// left out for it. ListZones fills it in.
	PausedBy string `json:"-"`
	CreatedAt time.Time `json:"created_at"`
	SoftDelete
}

func init() {
	RegisterUserDataRecords( UserDataRecords{ Name: "zones" , Bucket: db.BucketZones , NameMax: ZoneNameMax } )
	// After the zones, which they point at.
	RegisterUserDataRecords( UserDataRecords{ Name: "plane_alerts" , Bucket: db.BucketPlaneAlerts , NameMax: PlaneAlertNameMax , Links: map[ string ]string{ "zone_id": "zones" } } )
	// After both, which it lists.
	RegisterUserDataRecords( UserDataRecords{ Name: "saved_maps" , Bucket: db.BucketSavedMaps , NameMax: SavedMapNameMax , Links: map[ string ]string{ "zone_ids": "zones" , "plane_alert_ids": "plane_alerts" } } )
	RegisterUserDataNotCopied( "map_links" , "a map's address belongs to that map: a copy starts private, with its own" )
	RegisterUserDataNotCopied( "flyover_alerts" , "a history of what one person was told" )
	RegisterUserDataNotCopied( "alert_replays" , "the flights behind what one person was told" )
	RegisterUserDataNotCopied( "zone_traffic" , "what has flown near one person's own zones, learned again for a copy" )
	RegisterUserDataNotCopied( "push_devices" , "a subscription belongs to one person's own phone or browser" )
	RegisterUserDataNotCopied( "place_searches" , "what one person searched the map for" )
	RegisterUserDataNotCopied( "source_keys" , "a key belongs to the person who was given it" )
}

// Check cleans the settings and says what is wrong with them. What one shape
// does not use is emptied. The limits a request already checked (the modes,
// the ranges) are not repeated.
func ( settings *ZoneSettings ) Check() ( err error ) {
	settings.Name = strings.TrimSpace( settings.Name )
	if settings.Name == "" || utf8.RuneCountInString( settings.Name ) > ZoneNameMax {
		err = ErrZoneName
		return
	}
	switch settings.Shape {
	case ShapeCircle:
		settings.Points = nil
		if settings.Center.Valid() == false { err = ErrZonePlace }
	case ShapeFollow:
		settings.Points , settings.Center = nil , geo.Point{}
	case ShapePolygon:
		settings.Center , settings.RadiusM = geo.Point{} , 0
		err = checkPolygon( settings.Points )
	default:
		err = ErrZonePlace
	}
	if err != nil { return }
	if settings.Shape != ShapePolygon {
		settings.RadiusM = math.Min( math.Max( settings.RadiusM , ZoneRadiusMinM ) , ZoneRadiusMaxM )
	}
	if err = settings.Filter.Check(); err != nil { return }
	if err = CheckSound( settings.Sound ); err != nil { return }
	if err = settings.checkWhen(); err != nil { return }
	err = checkQuiet( settings.QuietFrom , settings.QuietTo , settings.TimeZone )
	return
}

// SteadyOnly is whether an aircraft that is turning is left out until it is
// coming however its turn ends.
func ( settings *ZoneSettings ) SteadyOnly() ( result bool ) {
	result = settings.Turning == false
	return
}

// MilitaryOverhead is whether a military aircraft that crosses the zone counts
// however quiet it is.
func ( settings *ZoneSettings ) MilitaryOverhead() ( result bool ) {
	result = settings.MilitaryByEar == false
	return
}

// steadyTurnUsual is how long a turn might go on unless the zone says.
const steadyTurnUsual = 90

// SteadyTurnOr is SteadyTurnSeconds, for a zone from before there was one too.
func ( settings *ZoneSettings ) SteadyTurnOr() ( seconds int ) {
	seconds = settings.SteadyTurnSeconds
	if seconds == 0 { seconds = steadyTurnUsual }
	return
}

// Sensitivities run from 1, only what is loud, to 5, anything that might be
// made out somewhere quiet. They are round numbers for a level in dB.
const (
	SensitivityMin     = 1
	SensitivityDefault = 3
	SensitivityMax     = 5

	sensitivityNormalDb = 48
	sensitivityStepDb   = 6
)

// The levels a zone can ask for, and the warning times.
const (
	HeardAboveMinDb = 20
	HeardAboveMaxDb = 90
	LeadMinutesMin  = 0.5
	LeadMinutesMax  = 20
)

// SensitivityDb is the level that counts as heard at a sensitivity.
func SensitivityDb( sensitivity int ) ( db float64 ) {
	db = sensitivityNormalDb + sensitivityStepDb * float64( SensitivityDefault - min( max( sensitivity , SensitivityMin ) , SensitivityMax ) )
	return
}

// HeardAbove is the level that counts as heard at the zone's edge.
func ( settings *ZoneSettings ) HeardAbove() ( db float64 ) {
	db = settings.HeardAboveDb
	if db == 0 { db = SensitivityDb( settings.Sensitivity ) }
	return
}

// SensitivityOr is the sensitivity nearest to the level the zone asks for.
func ( settings *ZoneSettings ) SensitivityOr() ( sensitivity int ) {
	nearest := SensitivityDefault - int( math.Round( ( settings.HeardAbove() - sensitivityNormalDb ) / sensitivityStepDb ) )
	sensitivity = min( max( nearest , SensitivityMin ) , SensitivityMax )
	return
}

// Lead is how long before a pass to warn.
func ( settings *ZoneSettings ) Lead() ( length time.Duration ) {
	length = time.Duration( settings.LeadMinutes * float64( time.Minute ) )
	return
}

// checkQuiet is whether quiet hours make sense. None at all do.
func checkQuiet( from string , to string , time_zone string ) ( err error ) {
	if from == "" && to == "" { return }
	_ , from_err := time.Parse( "15:04" , from )
	_ , to_err := time.Parse( "15:04" , to )
	_ , zone_err := time.LoadLocation( time_zone )
	if from_err != nil || to_err != nil || zone_err != nil || time_zone == "" { err = ErrZoneQuiet }
	return
}

func checkPolygon( points []geo.Point ) ( err error ) {
	if len( points ) < 3 || len( points ) > ZonePointsMax {
		err = ErrZonePolygon
		return
	}
	middle := geo.Point{}
	for _ , point := range points {
		if point.Valid() == false {
			err = ErrZonePlace
			return
		}
		middle.Lat += point.Lat / float64( len( points ) )
		middle.Lon += point.Lon / float64( len( points ) )
	}
	for _ , point := range points {
		if geo.Distance( middle , point ) > zoneReachMaxM {
			err = ErrZonePolygon
			return
		}
	}
	return
}

// Quiet is whether now is inside the zone's quiet hours, which may run past
// midnight.
func ( settings *ZoneSettings ) Quiet( now time.Time ) ( quiet bool ) {
	quiet = quietAt( settings.QuietFrom , settings.QuietTo , settings.TimeZone , now )
	return
}

func quietAt( from string , to string , time_zone string , now time.Time ) ( quiet bool ) {
	if from == "" || to == "" || from == to { return }
	location , err := time.LoadLocation( time_zone )
	if err != nil { return }
	clock := now.In( location ).Format( "15:04" )
	if from < to {
		quiet = clock >= from && clock < to
	} else {
		quiet = clock >= from || clock < to
	}
	return
}

// ListZones is one person's zones, or everyone's with 0, by name. Deleted
// ones are left out.
func ListZones( store *db.Store , user_id uint64 ) ( zones []*Zone , err error ) {
	zones = []*Zone{}
	now := time.Now()
	err = store.ForEach( db.BucketZones , func() any { return &Zone{} } , func( _ []byte , item any ) bool {
		zone := item.( *Zone )
		if zone.Deleted() == false && ( user_id == 0 || zone.UserID == user_id ) {
			zone.settle( now )
			zone.ownArrivals()
			zones = append( zones , zone )
		}
		return true
	} )
	pauseFollowers( zones )
	sort.Slice( zones , func( i int , j int ) bool {
		a , b := strings.ToLower( zones[ i ].Name ) , strings.ToLower( zones[ j ].Name )
		return a < b || ( a == b && zones[ i ].ID < zones[ j ].ID )
	} )
	return
}

// countZonesTx is how many live zones a person has.
func countZonesTx( tx *db.Tx , user_id uint64 ) ( count int , err error ) {
	err = tx.ForEach( db.BucketZones , func() any { return &Zone{} } , func( _ []byte , item any ) bool {
		if zone := item.( *Zone ); zone.UserID == user_id && zone.Deleted() == false { count++ }
		return true
	} )
	return
}

// ZoneDevice is the device a zone goes around. Empty is none.
type ZoneDevice struct {
	ID   string
	Name string
}

// follow ties a zone to a device. Only a zone that follows can be.
func ( zone *Zone ) follow( device ZoneDevice ) {
	if zone.Shape != ShapeFollow || device.ID == "" { device = ZoneDevice{} }
	zone.DeviceID , zone.DeviceName = device.ID , device.Name
}

// CreateZone stores settings that passed Check.
func CreateZone( store *db.Store , user_id uint64 , settings ZoneSettings , device ZoneDevice ) ( zone *Zone , err error ) {
	created := &Zone{ ID: encryption.GenerateURLToken( 12 ) , UserID: user_id , ZoneSettings: settings , CreatedAt: time.Now().UTC() }
	created.follow( device )
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		count , tx_err := countZonesTx( tx , user_id )
		if tx_err != nil { return }
		if count >= MaxZonesPerUser {
			tx_err = ErrZoneLimit
			return
		}
		tx_err = tx.Put( db.BucketZones , []byte( created.ID ) , created )
		return
	} )
	if err == nil { zone = created }
	return
}

// UpdateZone replaces the settings of one of the person's own zones. Anyone
// else's is db.ErrNotFound. What keep names stays as it was, whatever settings
// say, and so does the device when device is nil.
func UpdateZone( store *db.Store , user_id uint64 , zone_id string , settings ZoneSettings , device *ZoneDevice , keep Keep ) ( zone *Zone , err error ) {
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		found := &Zone{}
		if tx_err = tx.Get( db.BucketZones , []byte( zone_id ) , found ); tx_err != nil { return }
		if found.UserID != user_id || found.Deleted() {
			tx_err = db.ErrNotFound
			return
		}
		found.settle( time.Now() )
		// Switching it by hand is for good.
		if settings.Enabled != found.Enabled { found.Switches = nil }
		if keep.Pushover { settings.Pushover = found.Pushover }
		if keep.Urgency { settings.Urgency = found.Urgency }
		if keep.Sound { settings.Sound = found.Sound }
		if keep.Heard { settings.Sensitivity , settings.HeardAboveDb = found.Sensitivity , found.HeardAboveDb }
		if keep.Steady { settings.Turning = found.Turning }
		if keep.SteadyTurn { settings.SteadyTurnSeconds = found.SteadyTurnSeconds }
		if keep.SteadyAnyway { settings.SteadyAnywaySeconds = found.SteadyAnywaySeconds }
		if keep.MilitaryOverhead { settings.MilitaryByEar = found.MilitaryByEar }
		if keep.IgnoreHeight { settings.IgnoreHeight = found.IgnoreHeight }
		if keep.Filter { settings.Filter = found.Filter }
		if keep.When {
			settings.AlertWhen , settings.Windows , settings.WatchMinutes = found.AlertWhen , found.Windows , found.WatchMinutes
			// The windows are in this time zone.
			if len( found.Windows ) > 0 { settings.TimeZone = found.TimeZone }
			settings.ThereOn , settings.ThereDistanceM , settings.ThereSeconds , settings.ThereKeepGPS = found.ThereOn , found.ThereDistanceM , found.ThereSeconds , found.ThereKeepGPS
			// Made to follow, it has nowhere to wait at.
			if settings.Shape == ShapeFollow && settings.WhenOr() == WhenThere {
				settings.AlertWhen = WhenAny
				if tx_err = settings.checkThere(); tx_err != nil { return }
			}
		} else if settings.AlertWhen != found.AlertWhen {
			// Choosing when it alerts ends a watch from before.
			found.WatchUntil = nil
		}
		if settings.WatchMinutes != found.WatchMinutes { found.SwitchMinutes = 0 }
		found.ownArrivals()
		// Being there meant something else before.
		if settings.sameThere( &found.ZoneSettings ) == false { found.Arrivals , found.ThereSetAt = nil , time.Now().UTC() }
		found.ZoneSettings = settings
		if device == nil { device = &ZoneDevice{ ID: found.DeviceID , Name: found.DeviceName } }
		found.follow( *device )
		zone = found
		tx_err = tx.Put( db.BucketZones , []byte( zone_id ) , found )
		return
	} )
	if err != nil { zone = nil }
	return
}

// DeleteZone marks one of the person's own zones deleted. It can be put back
// for RestoreWindow.
func DeleteZone( store *db.Store , user_id uint64 , zone_id string ) ( err error ) {
	err = store.UpdateValue( db.BucketZones , []byte( zone_id ) , func() any { return &Zone{} } , func( item any ) ( mutate_err error ) {
		found := item.( *Zone )
		if found.UserID != user_id || found.markDeleted( user_id ) == false { mutate_err = db.ErrNotFound }
		return
	} )
	return
}

// RestoreZone puts a deleted zone back.
func RestoreZone( store *db.Store , user_id uint64 , zone_id string ) ( err error ) {
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		found := &Zone{}
		if tx_err = tx.Get( db.BucketZones , []byte( zone_id ) , found ); tx_err != nil { return }
		if found.UserID != user_id {
			tx_err = db.ErrNotFound
			return
		}
		count , tx_err := countZonesTx( tx , user_id )
		if tx_err != nil { return }
		if count >= MaxZonesPerUser {
			tx_err = ErrZoneLimit
			return
		}
		if tx_err = found.unmarkDeleted( user_id , false , 0 ); tx_err != nil { return }
		tx_err = tx.Put( db.BucketZones , []byte( zone_id ) , found )
		return
	} )
	return
}
