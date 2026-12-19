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

// A saved map is a named view of the sky: where the map opens, the zones that
// belong to it, and how their alerts are sent. A zone need not be in one.

const (
	MaxMapsPerUser = 50
	MapNameMax     = 80
	MapZoomMin     = 3
	MapZoomMax     = 18
)

var (
	ErrMapLimit = errors.New( "you already have the most maps allowed" )
	ErrMapName  = errors.New( "a map needs a name of 1-80 characters" )
	ErrMapPlace = errors.New( "the map's position is not valid" )
	ErrNoMap    = errors.New( "no such map" )
)

// MapSettings is everything a person chooses about a map.
type MapSettings struct {
	Name   string    `json:"name"`
	Center geo.Point `json:"center"`
	Zoom   float64   `json:"zoom"`
	// Alerts off pauses every zone of the map, whatever the zones say, except
	// while a watch is running. Windows narrow it to some times; none is any
	// time. See map_watch.go.
	Alerts  bool          `json:"alerts"`
	Windows []AlertWindow `json:"windows,omitempty"`
	// Push to TimeZone are for the zones that use the map's notifications,
	// and mean what they do in ZoneSettings. TimeZone is the windows' too.
	Push      bool   `json:"push"`
	IPB       bool   `json:"ipb"`
	Pushover  bool   `json:"pushover,omitempty"`
	Urgency   string `json:"urgency,omitempty"`
	Sound     string `json:"sound,omitempty"`
	QuietFrom string `json:"quiet_from"`
	QuietTo   string `json:"quiet_to"`
	TimeZone  string `json:"time_zone"`
}

type SavedMap struct {
	ID     string `json:"id"`
	UserID uint64 `json:"user_id"`
	MapSettings
	// WatchUntil is when the watch someone started ends, nil for none.
	WatchUntil *time.Time `json:"watch_until,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	SoftDelete
}

// Check cleans the settings and says what is wrong with them.
func ( settings *MapSettings ) Check() ( err error ) {
	settings.Name = strings.TrimSpace( settings.Name )
	switch {
	case settings.Name == "" || utf8.RuneCountInString( settings.Name ) > MapNameMax:
		err = ErrMapName
	case settings.Center.Valid() == false:
		err = ErrMapPlace
	default:
		settings.Zoom = math.Min( math.Max( settings.Zoom , MapZoomMin ) , MapZoomMax )
		if err = CheckSound( settings.Sound ); err != nil { return }
		if settings.Windows , err = checkWindows( settings.Windows , settings.TimeZone ); err != nil { return }
		err = checkQuiet( settings.QuietFrom , settings.QuietTo , settings.TimeZone )
	}
	return
}

// Under is the zone as its map has it: with the map's notifications when it
// uses them, and switched off when the map's alerts are, unless the zone says
// itself when it alerts. A running watch of either was asked for, so it is
// neither off nor quiet. in is nil for a zone in no map, which keeps its own.
// Windows are left to AlertsAt, which wants the zone as it was.
func ( zone *Zone ) Under( in *SavedMap , now time.Time ) ( result *Zone ) {
	copied := *zone
	result = &copied
	started := zone.Started( now ) || ( in != nil && in.Started( now ) )
	if in != nil && in.Alerts == false && started == false && zone.AlertWhen == WhenMap { result.Enabled = false }
	if in != nil && zone.UseMapAlerts {
		result.Push , result.IPB , result.Pushover = in.Push , in.IPB , in.Pushover
		result.Urgency , result.Sound = in.Urgency , in.Sound
		result.QuietFrom , result.QuietTo = in.QuietFrom , in.QuietTo
		// The zone's own windows need one too.
		if in.QuietFrom != "" { result.TimeZone = in.TimeZone }
	}
	if started { result.QuietFrom , result.QuietTo = "" , "" }
	return
}

// ListMaps is one person's maps, or everyone's with 0, by name. Deleted ones
// are left out.
func ListMaps( store *db.Store , user_id uint64 ) ( maps []*SavedMap , err error ) {
	maps = []*SavedMap{}
	err = store.ForEach( db.BucketMaps , func() any { return &SavedMap{} } , func( _ []byte , item any ) bool {
		each := item.( *SavedMap )
		if each.Deleted() == false && ( user_id == 0 || each.UserID == user_id ) { maps = append( maps , each ) }
		return true
	} )
	sort.Slice( maps , func( i int , j int ) bool {
		a , b := strings.ToLower( maps[ i ].Name ) , strings.ToLower( maps[ j ].Name )
		return a < b || ( a == b && maps[ i ].ID < maps[ j ].ID )
	} )
	return
}

// MapsByID is ListMaps, to look a zone's map up in.
func MapsByID( store *db.Store , user_id uint64 ) ( result map[ string ]*SavedMap , err error ) {
	maps , err := ListMaps( store , user_id )
	result = map[ string ]*SavedMap{}
	for _ , each := range maps { result[ each.ID ] = each }
	return
}

// getMapTx is one of the person's own live maps. Anyone else's, or a deleted
// one, is ErrNoMap.
func getMapTx( tx *db.Tx , user_id uint64 , map_id string ) ( found *SavedMap , err error ) {
	loaded := &SavedMap{}
	err = tx.Get( db.BucketMaps , []byte( map_id ) , loaded )
	if errors.Is( err , db.ErrNotFound ) || ( err == nil && ( loaded.UserID != user_id || loaded.Deleted() ) ) { err = ErrNoMap }
	if err == nil { found = loaded }
	return
}

// ChooseMap stores which saved map the person's devices show, "" for none.
func ChooseMap( store *db.Store , user_id uint64 , map_id string ) ( err error ) {
	id := encryption.Uint64ToBytes( user_id )
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		if map_id != "" {
			if _ , tx_err = getMapTx( tx , user_id , map_id ); tx_err != nil { return }
		}
		prefs := &FlyoverPrefs{ UserID: user_id , Units: UnitsUS }
		tx_err = tx.Get( db.BucketFlyoverPrefs , id , prefs )
		if tx_err != nil && errors.Is( tx_err , db.ErrNotFound ) == false { return }
		prefs.ChosenMap = map_id
		tx_err = tx.Put( db.BucketFlyoverPrefs , id , prefs )
		return
	} )
	return
}

func countMapsTx( tx *db.Tx , user_id uint64 ) ( count int , err error ) {
	err = tx.ForEach( db.BucketMaps , func() any { return &SavedMap{} } , func( _ []byte , item any ) bool {
		if each := item.( *SavedMap ); each.UserID == user_id && each.Deleted() == false { count++ }
		return true
	} )
	return
}

// zonesOfMapTx is the person's zones in a map, deleted ones included.
func zonesOfMapTx( tx *db.Tx , user_id uint64 , map_id string ) ( zones []*Zone , err error ) {
	err = tx.ForEach( db.BucketZones , func() any { return &Zone{} } , func( _ []byte , item any ) bool {
		if zone := item.( *Zone ); zone.UserID == user_id && zone.MapID == map_id { zones = append( zones , zone ) }
		return true
	} )
	return
}

// CreateMap stores settings that passed Check, and puts the person's zones
// named in zone_ids in the map. Those keep their own notifications.
func CreateMap( store *db.Store , user_id uint64 , settings MapSettings , zone_ids []string ) ( created *SavedMap , err error ) {
	made := &SavedMap{ ID: encryption.GenerateURLToken( 12 ) , UserID: user_id , MapSettings: settings , CreatedAt: time.Now().UTC() }
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		count , tx_err := countMapsTx( tx , user_id )
		if tx_err != nil { return }
		if count >= MaxMapsPerUser {
			tx_err = ErrMapLimit
			return
		}
		for _ , zone_id := range zone_ids {
			zone := &Zone{}
			if tx_err = tx.Get( db.BucketZones , []byte( zone_id ) , zone ); tx_err != nil { return }
			if zone.UserID != user_id || zone.Deleted() {
				tx_err = db.ErrNotFound
				return
			}
			zone.MapID , zone.UseMapAlerts = made.ID , false
			if tx_err = tx.Put( db.BucketZones , []byte( zone.ID ) , zone ); tx_err != nil { return }
		}
		tx_err = tx.Put( db.BucketMaps , []byte( made.ID ) , made )
		return
	} )
	if err == nil { created = made }
	return
}

// UpdateMap replaces the settings of one of the person's own maps. What keep
// names stays as it was.
func UpdateMap( store *db.Store , user_id uint64 , map_id string , settings MapSettings , keep Keep ) ( updated *SavedMap , err error ) {
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		found , tx_err := getMapTx( tx , user_id , map_id )
		if tx_err != nil { return }
		if keep.Pushover { settings.Pushover = found.Pushover }
		if keep.Urgency { settings.Urgency = found.Urgency }
		if keep.Sound { settings.Sound = found.Sound }
		found.MapSettings = settings
		updated = found
		tx_err = tx.Put( db.BucketMaps , []byte( map_id ) , found )
		return
	} )
	if err != nil { updated = nil }
	return
}

// DeleteMap marks one of the person's own maps deleted, for RestoreWindow.
// Its zones are deleted with it, or with keep_zones stay behind in no map,
// alerting the way they did, but at any time: a watch and the windows are the
// map's alone.
func DeleteMap( store *db.Store , user_id uint64 , map_id string , keep_zones bool ) ( err error ) {
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		found , tx_err := getMapTx( tx , user_id , map_id )
		if tx_err != nil { return }
		zones , tx_err := zonesOfMapTx( tx , user_id , map_id )
		if tx_err != nil { return }
		found.markDeleted( user_id )
		unwatched := *found
		unwatched.WatchUntil = nil
		for _ , zone := range zones {
			if zone.Deleted() { continue }
			if keep_zones {
				// A watch of the zone goes on, but is not written into its
				// settings.
				until := zone.WatchUntil
				zone.WatchUntil = nil
				zone = zone.Under( &unwatched , time.Now() )
				zone.WatchUntil = until
				zone.MapID , zone.UseMapAlerts = "" , false
			} else {
				// The map's own mark: restoring the map looks for it.
				zone.SoftDelete = found.SoftDelete
			}
			if tx_err = tx.Put( db.BucketZones , []byte( zone.ID ) , zone ); tx_err != nil { return }
		}
		tx_err = tx.Put( db.BucketMaps , []byte( map_id ) , found )
		return
	} )
	return
}

// RestoreMap puts a deleted map back, with the zones that were deleted along
// with it. One deleted earlier on its own stays deleted.
func RestoreMap( store *db.Store , user_id uint64 , map_id string ) ( err error ) {
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		found := &SavedMap{}
		if tx_err = tx.Get( db.BucketMaps , []byte( map_id ) , found ); tx_err != nil { return }
		if found.UserID != user_id {
			tx_err = db.ErrNotFound
			return
		}
		deleted_at := found.DeletedAt
		if tx_err = found.unmarkDeleted( user_id , false , 0 ); tx_err != nil { return }
		maps , tx_err := countMapsTx( tx , user_id )
		if tx_err != nil { return }
		if maps >= MaxMapsPerUser {
			tx_err = ErrMapLimit
			return
		}
		live , tx_err := countZonesTx( tx , user_id )
		if tx_err != nil { return }
		zones , tx_err := zonesOfMapTx( tx , user_id , map_id )
		if tx_err != nil { return }
		for _ , zone := range zones {
			if zone.Deleted() == false || zone.DeletedAt.Equal( *deleted_at ) == false { continue }
			if live++; live > MaxZonesPerUser {
				tx_err = ErrZoneLimit
				return
			}
			zone.SoftDelete = SoftDelete{}
			if tx_err = tx.Put( db.BucketZones , []byte( zone.ID ) , zone ); tx_err != nil { return }
		}
		tx_err = tx.Put( db.BucketMaps , []byte( map_id ) , found )
		return
	} )
	return
}
