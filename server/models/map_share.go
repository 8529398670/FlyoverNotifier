package models

import (
	errors "errors"
	time "time"

	db "flyovernotifier/server/db"
	encryption "flyovernotifier/server/encryption"
)

// A shared map opens, read-only, for anyone signed in on this server who has
// its address. That it is shared is kept apart from the map, so a copy of a
// map, a mirrored one, or one that moved with its owner is never shared
// until someone shares it there.

type mapShare struct {
	MapID     string    `json:"map_id"`
	UserID    uint64    `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
}

// SharedMaps is which of a person's maps are shared, by id.
func SharedMaps( store *db.Store , user_id uint64 ) ( shared map[ string ]bool , err error ) {
	shared = map[ string ]bool{}
	err = store.ForEach( db.BucketMapShares , func() any { return &mapShare{} } , func( _ []byte , item any ) bool {
		if each := item.( *mapShare ); each.UserID == user_id { shared[ each.MapID ] = true }
		return true
	} )
	return
}

// SetMapShared shares one of the person's own maps, or stops sharing it.
func SetMapShared( store *db.Store , user_id uint64 , map_id string , shared bool ) ( found *SavedMap , err error ) {
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		if found , tx_err = getMapTx( tx , user_id , map_id ); tx_err != nil { return }
		if shared {
			tx_err = tx.Put( db.BucketMapShares , []byte( map_id ) , &mapShare{ MapID: map_id , UserID: user_id , CreatedAt: time.Now().UTC() } )
			return
		}
		if tx_err = tx.Delete( db.BucketMapShares , []byte( map_id ) ); errors.Is( tx_err , db.ErrNotFound ) { tx_err = nil }
		return
	} )
	if err != nil { found = nil }
	return
}

// OpenSharedMap is a shared map and its zones. One that is unknown, deleted,
// not shared, or whose owner is switched off or gone is ErrNoMap.
func OpenSharedMap( store *db.Store , map_id string ) ( found *SavedMap , zones []*Zone , err error ) {
	share , loaded := &mapShare{} , &SavedMap{}
	err = store.Get( db.BucketMapShares , []byte( map_id ) , share )
	if err == nil { err = store.Get( db.BucketMaps , []byte( map_id ) , loaded ) }
	if err == nil {
		owner , owner_err := GetUser( store , loaded.UserID )
		if owner_err != nil {
			err = owner_err
		} else if owner.Disabled() || loaded.Deleted() || loaded.UserID != share.UserID {
			err = ErrNoMap
		}
	}
	if errors.Is( err , db.ErrNotFound ) { err = ErrNoMap }
	if err != nil { return }
	all , err := ListZones( store , loaded.UserID )
	if err != nil { return }
	zones = []*Zone{}
	for _ , zone := range all {
		if zone.MapID == map_id { zones = append( zones , zone ) }
	}
	found = loaded
	return
}

// ImportMap makes a person a map of their own with its zones, all of it or
// none. The settings have passed Check.
func ImportMap( store *db.Store , user_id uint64 , settings MapSettings , zones []ZoneSettings ) ( created *SavedMap , err error ) {
	now := time.Now().UTC()
	made := &SavedMap{ ID: encryption.GenerateURLToken( 12 ) , UserID: user_id , MapSettings: settings , CreatedAt: now }
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		maps , tx_err := countMapsTx( tx , user_id )
		if tx_err != nil { return }
		if maps >= MaxMapsPerUser {
			tx_err = ErrMapLimit
			return
		}
		have , tx_err := countZonesTx( tx , user_id )
		if tx_err != nil { return }
		if have + len( zones ) > MaxZonesPerUser {
			tx_err = ErrZoneLimit
			return
		}
		if tx_err = tx.Put( db.BucketMaps , []byte( made.ID ) , made ); tx_err != nil { return }
		for _ , each := range zones {
			each.MapID , each.UseMapAlerts = made.ID , true
			zone := &Zone{ ID: encryption.GenerateURLToken( 12 ) , UserID: user_id , ZoneSettings: each , CreatedAt: now }
			if tx_err = tx.Put( db.BucketZones , []byte( zone.ID ) , zone ); tx_err != nil { return }
		}
		return
	} )
	if err == nil { created = made }
	return
}
