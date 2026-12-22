package models

import (
	errors "errors"
	regexp "regexp"
	slices "slices"
	sort "sort"
	strings "strings"
	time "time"
	utf8 "unicode/utf8"

	db "flyovernotifier/server/db"
	encryption "flyovernotifier/server/encryption"
	geo "flyovernotifier/server/geo"
)

// A saved map is a named view: where it opens, and which of the person's zones
// and plane alerts it shows. It only picks. The zones and alerts belong to the
// account, can be on several maps or on none, and nothing about a map changes
// what they alert about or whether they do.
//
// The buckets are saved_maps, map_links and map_slugs. An older kind of map
// was in "maps" and "map_shares", which migration 1 deletes: those names stay
// unused, or restoring an old backup would delete the new ones.

const (
	MaxSavedMapsPerUser = 50
	SavedMapNameMax     = 80
)

var (
	ErrSavedMapLimit = errors.New( "you already have the most maps allowed" )
	ErrSavedMapName  = errors.New( "a map needs a name of 1-80 characters" )
	ErrSavedMapView  = errors.New( "the part of the world it shows is not valid" )
	ErrSavedMapItem  = errors.New( "no such zone or plane alert" )
)

// MapView is the box a map opens on, so that it fits any screen. West is more
// than East when it crosses the 180th meridian.
type MapView struct {
	South float64 `json:"south" jsonschema:"minimum=-90,maximum=90"`
	West  float64 `json:"west" jsonschema:"minimum=-180,maximum=180"`
	North float64 `json:"north" jsonschema:"minimum=-90,maximum=90"`
	East  float64 `json:"east" jsonschema:"minimum=-180,maximum=180"`
}

func ( MapView ) APIName() ( name string ) { name = "MapView"; return }

func ( view MapView ) valid() ( ok bool ) {
	ok = geo.Point{ Lat: view.South , Lon: view.West }.Valid() && geo.Point{ Lat: view.North , Lon: view.East }.Valid() && view.South < view.North && view.West != view.East
	return
}

// SavedMapSettings is everything a person chooses about a map.
type SavedMapSettings struct {
	Name string  `json:"name"`
	View MapView `json:"view"`
	// The zones and plane alerts on it. One that was deleted stays in the
	// list and is left out when it is read, so that restoring it puts it back.
	ZoneIDs       []string `json:"zone_ids"`
	PlaneAlertIDs []string `json:"plane_alert_ids"`
}

type SavedMap struct {
	ID     string `json:"id"`
	UserID uint64 `json:"user_id"`
	SavedMapSettings
	CreatedAt time.Time `json:"created_at"`
	SoftDelete
}

// Check cleans the settings and says what is wrong with them.
func ( settings *SavedMapSettings ) Check() ( err error ) {
	settings.Name = strings.TrimSpace( settings.Name )
	if settings.Name == "" || utf8.RuneCountInString( settings.Name ) > SavedMapNameMax {
		err = ErrSavedMapName
		return
	}
	if settings.View.valid() == false { err = ErrSavedMapView }
	return
}

// ListSavedMaps is one person's, by name. Deleted ones are left out.
func ListSavedMaps( store *db.Store , user_id uint64 ) ( maps []*SavedMap , err error ) {
	maps = []*SavedMap{}
	err = store.ForEach( db.BucketSavedMaps , func() any { return &SavedMap{} } , func( _ []byte , item any ) bool {
		if each := item.( *SavedMap ); each.UserID == user_id && each.Deleted() == false { maps = append( maps , each ) }
		return true
	} )
	sort.Slice( maps , func( i int , j int ) bool {
		a , b := strings.ToLower( maps[ i ].Name ) , strings.ToLower( maps[ j ].Name )
		return a < b || ( a == b && maps[ i ].ID < maps[ j ].ID )
	} )
	return
}

// GetSavedMap is one map, whoever's it is. A deleted one is db.ErrNotFound.
func GetSavedMap( store *db.Store , id string ) ( saved *SavedMap , err error ) {
	found := &SavedMap{}
	if err = store.Get( db.BucketSavedMaps , []byte( id ) , found ); err != nil { return }
	if found.Deleted() {
		err = db.ErrNotFound
		return
	}
	saved = found
	return
}

func ownSavedMapTx( tx *db.Tx , user_id uint64 , id string ) ( saved *SavedMap , err error ) {
	saved = &SavedMap{}
	err = tx.Get( db.BucketSavedMaps , []byte( id ) , saved )
	if err == nil && saved.UserID != user_id { err = db.ErrNotFound }
	return
}

func roomForSavedMapTx( tx *db.Tx , user_id uint64 ) ( err error ) {
	count := 0
	err = tx.ForEach( db.BucketSavedMaps , func() any { return &SavedMap{} } , func( _ []byte , item any ) bool {
		if each := item.( *SavedMap ); each.UserID == user_id && each.Deleted() == false { count++ }
		return true
	} )
	if err == nil && count >= MaxSavedMapsPerUser { err = ErrSavedMapLimit }
	return
}

// zoneStateTx and planeAlertStateTx are whether an id is the person's own, and
// whether it is deleted.
func zoneStateTx( tx *db.Tx , user_id uint64 , id string ) ( own bool , deleted bool ) {
	zone := &Zone{}
	own = tx.Get( db.BucketZones , []byte( id ) , zone ) == nil && zone.UserID == user_id
	deleted = zone.Deleted()
	return
}

func planeAlertStateTx( tx *db.Tx , user_id uint64 , id string ) ( own bool , deleted bool ) {
	alert := &PlaneAlert{}
	own = tx.Get( db.BucketPlaneAlerts , []byte( id ) , alert ) == nil && alert.UserID == user_id
	deleted = alert.Deleted()
	return
}

// pickedTx is the ids to keep: those asked for, which have to be the person's
// own, and those of old that are deleted, which nobody could have asked for.
func pickedTx( tx *db.Tx , user_id uint64 , asked []string , old []string , state func( *db.Tx , uint64 , string ) ( bool , bool ) ) ( ids []string , err error ) {
	ids = []string{}
	for _ , id := range asked {
		if slices.Contains( ids , id ) { continue }
		if own , deleted := state( tx , user_id , id ); own == false || deleted {
			err = ErrSavedMapItem
			return
		}
		ids = append( ids , id )
	}
	for _ , id := range old {
		if own , deleted := state( tx , user_id , id ); own && deleted && slices.Contains( ids , id ) == false { ids = append( ids , id ) }
	}
	return
}

func ( saved *SavedMap ) chooseTx( tx *db.Tx , settings SavedMapSettings ) ( err error ) {
	if settings.ZoneIDs , err = pickedTx( tx , saved.UserID , settings.ZoneIDs , saved.ZoneIDs , zoneStateTx ); err != nil { return }
	if settings.PlaneAlertIDs , err = pickedTx( tx , saved.UserID , settings.PlaneAlertIDs , saved.PlaneAlertIDs , planeAlertStateTx ); err != nil { return }
	saved.SavedMapSettings = settings
	return
}

// CreateSavedMap stores settings that passed Check.
func CreateSavedMap( store *db.Store , user_id uint64 , settings SavedMapSettings ) ( saved *SavedMap , err error ) {
	created := &SavedMap{ ID: encryption.GenerateURLToken( mapEndingBytes ) , UserID: user_id , CreatedAt: time.Now().UTC() }
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		if tx_err = roomForSavedMapTx( tx , user_id ); tx_err != nil { return }
		if tx_err = created.chooseTx( tx , settings ); tx_err != nil { return }
		tx_err = tx.Put( db.BucketSavedMaps , []byte( created.ID ) , created )
		return
	} )
	if err == nil { saved = created }
	return
}

// changeSavedMap changes one of the person's own that is not deleted.
func changeSavedMap( store *db.Store , user_id uint64 , id string , change func( tx *db.Tx , found *SavedMap ) error ) ( saved *SavedMap , err error ) {
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		found , tx_err := ownSavedMapTx( tx , user_id , id )
		if tx_err != nil { return }
		if found.Deleted() {
			tx_err = db.ErrNotFound
			return
		}
		if tx_err = change( tx , found ); tx_err != nil { return }
		saved = found
		tx_err = tx.Put( db.BucketSavedMaps , []byte( id ) , found )
		return
	} )
	if err != nil { saved = nil }
	return
}

// UpdateSavedMap replaces the settings of one of the person's own.
func UpdateSavedMap( store *db.Store , user_id uint64 , id string , settings SavedMapSettings ) ( saved *SavedMap , err error ) {
	saved , err = changeSavedMap( store , user_id , id , func( tx *db.Tx , found *SavedMap ) error { return found.chooseTx( tx , settings ) } )
	return
}

// SavedMapItem is one zone or one plane alert: the other id is empty.
type SavedMapItem struct {
	ZoneID       string
	PlaneAlertID string
}

// PutOnSavedMap puts one zone or plane alert on a map, or takes it off, and
// leaves the rest as it is.
func PutOnSavedMap( store *db.Store , user_id uint64 , id string , item SavedMapItem , on bool ) ( saved *SavedMap , err error ) {
	saved , err = changeSavedMap( store , user_id , id , func( tx *db.Tx , found *SavedMap ) ( tx_err error ) {
		list , item_id , state := &found.ZoneIDs , item.ZoneID , zoneStateTx
		if item.PlaneAlertID != "" { list , item_id , state = &found.PlaneAlertIDs , item.PlaneAlertID , planeAlertStateTx }
		if own , deleted := state( tx , user_id , item_id ); own == false || deleted {
			tx_err = ErrSavedMapItem
			return
		}
		*list = slices.DeleteFunc( *list , func( each string ) bool { return each == item_id } )
		if on { *list = append( *list , item_id ) }
		return
	} )
	return
}

// DeleteSavedMap marks one deleted, and leaves what was on it alone. It can be
// put back for RestoreWindow.
func DeleteSavedMap( store *db.Store , user_id uint64 , id string ) ( err error ) {
	_ , err = changeSavedMap( store , user_id , id , func( _ *db.Tx , found *SavedMap ) error {
		found.markDeleted( user_id )
		return nil
	} )
	return
}

// RestoreSavedMap puts a deleted one back.
func RestoreSavedMap( store *db.Store , user_id uint64 , id string ) ( err error ) {
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		found , tx_err := ownSavedMapTx( tx , user_id , id )
		if tx_err != nil { return }
		if tx_err = roomForSavedMapTx( tx , user_id ); tx_err != nil { return }
		if tx_err = found.unmarkDeleted( user_id , false , 0 ); tx_err != nil { return }
		tx_err = tx.Put( db.BucketSavedMaps , []byte( id ) , found )
		return
	} )
	return
}

// ---- links

// Who can open a map at its address, besides its owner. Always read-only.
const (
	MapPrivate  = "private"
	MapSignedIn = "signed_in"
	MapAnyone   = "anyone"
)

const (
	// mapEndingBytes makes a random ending of 16 characters.
	mapEndingBytes = 12
	mapEndingMin   = 3
	mapEndingMax   = 40
)

var (
	ErrMapAccess = errors.New( "who can open it is private, signed_in or anyone" )
	ErrMapEnding = errors.New( "an ending is 3-40 lowercase letters, digits and dashes" )
	ErrMapTaken  = errors.New( "that ending is taken" )
)

var mapEndingPattern = regexp.MustCompile( `^[a-z0-9]([a-z0-9-]*[a-z0-9])?$` )

// MapLink is the address of one map and who can open it, kept by the map's id
// beside it. It is not part of the map, so a copy of a map starts private with
// an address of its own. A map without one is private, and its ending is its id.
type MapLink struct {
	MapID  string `json:"map_id"`
	UserID uint64 `json:"user_id"`
	Ending string `json:"ending"`
	Access string `json:"access"`
}

// mapSlug says in control.db which map an ending is for, so that an ending is
// one map's on the whole server. The link is what counts: an entry the map's
// own link does not agree with is left over, and can be taken.
type mapSlug struct {
	Scope string `json:"scope"`
	MapID string `json:"map_id"`
}

// NewMapEnding is a random one.
func NewMapEnding() ( ending string ) { ending = encryption.GenerateURLToken( mapEndingBytes ); return }

// CheckMapEnding cleans an ending someone typed.
func CheckMapEnding( typed string ) ( ending string , err error ) {
	ending = strings.ToLower( strings.TrimSpace( typed ) )
	if len( ending ) < mapEndingMin || len( ending ) > mapEndingMax || mapEndingPattern.MatchString( ending ) == false { err = ErrMapEnding }
	return
}

func ValidMapAccess( access string ) ( ok bool ) {
	ok = access == MapPrivate || access == MapSignedIn || access == MapAnyone
	return
}

// MapLinkOf is a map's link.
func MapLinkOf( store *db.Store , saved *SavedMap ) ( link MapLink , err error ) {
	err = store.Get( db.BucketMapLinks , []byte( saved.ID ) , &link )
	if errors.Is( err , db.ErrNotFound ) { link , err = MapLink{ MapID: saved.ID , UserID: saved.UserID , Ending: saved.ID , Access: MapPrivate } , nil }
	return
}

// SaveMapLink stores the link of one of the person's own maps.
func SaveMapLink( store *db.Store , link MapLink ) ( err error ) {
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		saved , tx_err := ownSavedMapTx( tx , link.UserID , link.MapID )
		if tx_err == nil && saved.Deleted() { tx_err = db.ErrNotFound }
		if tx_err == nil { tx_err = tx.Put( db.BucketMapLinks , []byte( link.MapID ) , &link ) }
		return
	} )
	return
}

// MapAt is the map control.db says an ending is for, "" for none.
func MapAt( control *db.Store , ending string ) ( scope string , map_id string , err error ) {
	entry := &mapSlug{}
	err = control.Get( db.BucketMapSlugs , []byte( ending ) , entry )
	if errors.Is( err , db.ErrNotFound ) { err = nil }
	scope , map_id = entry.Scope , entry.MapID
	return
}

// SetMapAt gives an ending to a map.
func SetMapAt( control *db.Store , ending string , scope string , map_id string ) ( err error ) {
	err = control.Put( db.BucketMapSlugs , []byte( ending ) , &mapSlug{ scope , map_id } )
	return
}

// DropMapAt gives an ending up.
func DropMapAt( control *db.Store , ending string ) ( err error ) {
	err = control.Delete( db.BucketMapSlugs , []byte( ending ) )
	return
}

// MapUses is whether a map in this database still has an ending, also while it
// can be restored.
func MapUses( store *db.Store , map_id string , ending string ) ( used bool , err error ) {
	link := &MapLink{}
	err = store.Get( db.BucketMapLinks , []byte( map_id ) , link )
	used = err == nil && link.Ending == ending
	if errors.Is( err , db.ErrNotFound ) { err = nil }
	return
}

// CreateMapWithZones makes new zones and a map with them on it, or neither.
func CreateMapWithZones( store *db.Store , user_id uint64 , name string , view MapView , zones []ZoneSettings ) ( saved *SavedMap , err error ) {
	now := time.Now().UTC()
	created := &SavedMap{ ID: encryption.GenerateURLToken( mapEndingBytes ) , UserID: user_id , CreatedAt: now }
	created.Name , created.View , created.ZoneIDs , created.PlaneAlertIDs = name , view , []string{} , []string{}
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		if tx_err = roomForSavedMapTx( tx , user_id ); tx_err != nil { return }
		count , tx_err := countZonesTx( tx , user_id )
		if tx_err != nil { return }
		if count + len( zones ) > MaxZonesPerUser {
			tx_err = ErrZoneLimit
			return
		}
		created.ZoneIDs = []string{}
		for _ , settings := range zones {
			zone := &Zone{ ID: encryption.GenerateURLToken( 12 ) , UserID: user_id , ZoneSettings: settings , CreatedAt: now }
			if tx_err = tx.Put( db.BucketZones , []byte( zone.ID ) , zone ); tx_err != nil { return }
			created.ZoneIDs = append( created.ZoneIDs , zone.ID )
		}
		tx_err = tx.Put( db.BucketSavedMaps , []byte( created.ID ) , created )
		return
	} )
	if err == nil { saved = created }
	return
}
