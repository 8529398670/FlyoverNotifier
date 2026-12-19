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
	LeadMinutes int    `json:"lead_minutes"`
	// MaxAltitudeFt is above sea level; 0 is no limit.
	MaxAltitudeFt float64 `json:"max_altitude_ft"`
	ElevationFt   float64 `json:"elevation_ft"`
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
	// MapID is the saved map the zone is in, "" for none. UseMapAlerts is
	// whether that map's ways to send, urgency, sound and quiet hours stand in for
	// the zone's own (see Under).
	MapID        string `json:"map_id,omitempty"`
	UseMapAlerts bool   `json:"use_map_alerts,omitempty"`
	// AlertWhen is when the zone alerts: see zone_watch.go. Windows are for
	// WhenTimes, in TimeZone. WatchMinutes is how long a watch of it was last
	// asked to be.
	AlertWhen    string        `json:"alert_when,omitempty"`
	Windows      []AlertWindow `json:"windows,omitempty"`
	WatchMinutes int           `json:"watch_minutes,omitempty"`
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
	CreatedAt time.Time `json:"created_at"`
	SoftDelete
}

func init() {
	// Maps first, so a copied zone can point at the copy of its map.
	RegisterUserDataRecords( UserDataRecords{ Name: "maps" , Bucket: db.BucketMaps , NameMax: MapNameMax } )
	RegisterUserDataRecords( UserDataRecords{ Name: "zones" , Bucket: db.BucketZones , NameMax: ZoneNameMax , Links: map[ string ]string{ "map_id": "maps" } } )
	RegisterUserDataNotCopied( "flyover_alerts" , "a history of what one person was told" )
	RegisterUserDataNotCopied( "alert_replays" , "the flights behind what one person was told" )
	RegisterUserDataNotCopied( "zone_traffic" , "what has flown near one person's own zones, learned again for a copy" )
	RegisterUserDataNotCopied( "push_devices" , "a subscription belongs to one person's own phone or browser" )
	RegisterUserDataNotCopied( "map_shares" , "a copy of a shared map is not shared until its owner shares it" )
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
	if settings.MapID == "" { settings.UseMapAlerts = false }
	if err = CheckSound( settings.Sound ); err != nil { return }
	if err = settings.checkWhen(); err != nil { return }
	err = checkQuiet( settings.QuietFrom , settings.QuietTo , settings.TimeZone )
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
	if settings.QuietFrom == "" || settings.QuietTo == "" || settings.QuietFrom == settings.QuietTo { return }
	location , err := time.LoadLocation( settings.TimeZone )
	if err != nil { return }
	clock := now.In( location ).Format( "15:04" )
	if settings.QuietFrom < settings.QuietTo {
		quiet = clock >= settings.QuietFrom && clock < settings.QuietTo
	} else {
		quiet = clock >= settings.QuietFrom || clock < settings.QuietTo
	}
	return
}

// ListZones is one person's zones, or everyone's with 0, by name. Deleted
// ones are left out.
func ListZones( store *db.Store , user_id uint64 ) ( zones []*Zone , err error ) {
	zones = []*Zone{}
	err = store.ForEach( db.BucketZones , func() any { return &Zone{} } , func( _ []byte , item any ) bool {
		zone := item.( *Zone )
		if zone.Deleted() == false && ( user_id == 0 || zone.UserID == user_id ) { zones = append( zones , zone ) }
		return true
	} )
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
		if settings.MapID != "" {
			if _ , tx_err = getMapTx( tx , user_id , settings.MapID ); tx_err != nil { return }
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
		if keep.Pushover { settings.Pushover = found.Pushover }
		if keep.Urgency { settings.Urgency = found.Urgency }
		if keep.Sound { settings.Sound = found.Sound }
		if keep.When {
			settings.AlertWhen , settings.Windows , settings.WatchMinutes = found.AlertWhen , found.Windows , found.WatchMinutes
			// The windows are in this time zone.
			if len( found.Windows ) > 0 { settings.TimeZone = found.TimeZone }
		} else if settings.AlertWhen != found.AlertWhen {
			// Choosing when it alerts ends a watch from before.
			found.WatchUntil = nil
		}
		if keep.Map {
			settings.MapID , settings.UseMapAlerts = found.MapID , found.UseMapAlerts
		} else if settings.MapID != "" {
			if _ , tx_err = getMapTx( tx , user_id , settings.MapID ); tx_err != nil { return }
		}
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
		if found.MapID != "" {
			if _ , map_err := getMapTx( tx , user_id , found.MapID ); map_err != nil { found.MapID , found.UseMapAlerts = "" , false }
		}
		tx_err = tx.Put( db.BucketZones , []byte( zone_id ) , found )
		return
	} )
	return
}
