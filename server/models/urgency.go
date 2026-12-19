package models

import (
	errors "errors"

	db "flyovernotifier/server/db"
)

// How hard an alert through Pushover or iPB tries to be noticed. A device's
// own notifications have no such choice.
const (
	UrgencyQuiet     = "quiet"
	UrgencyNormal    = "normal"
	UrgencyHigh      = "high"
	UrgencyEmergency = "emergency"
)

// UrgencyOr is the urgency, or high for one saved before there was a choice.
func UrgencyOr( urgency string ) ( result string ) {
	result = urgency
	if result == "" { result = UrgencyHigh }
	return
}

// Keep names what a change said nothing about, which stays as it was: Map is
// the map a zone is in, and whether it uses that map's notifications. When is
// when a zone alerts.
type Keep struct {
	Map      bool
	Pushover bool
	Urgency  bool
	Sound    bool
	When     bool
}

// The ways an alert can be sent, as a zone or a map switches them.
const (
	WayPush     = "push"
	WayPushover = "pushover"
	WayIPB      = "ipb"
)

// setWay switches one way and says whether that changed anything.
func setWay( push *bool , pushover *bool , ipb *bool , way string , on bool ) ( changed bool ) {
	field := map[ string ]*bool{ WayPush: push , WayPushover: pushover , WayIPB: ipb }[ way ]
	if field == nil || *field == on { return }
	*field , changed = on , true
	return
}

// SetWayEverywhere switches one way on or off for all of a person's zones and
// maps, or only for those named when zone_ids and map_ids are not both nil. It
// answers with the ones it changed, which is what undoing it has to name.
func SetWayEverywhere( store *db.Store , user_id uint64 , way string , on bool , zone_ids []string , map_ids []string ) ( zones []string , maps []string , err error ) {
	if way != WayPush && way != WayPushover && way != WayIPB {
		err = errors.New( "no such way to send alerts" )
		return
	}
	all := zone_ids == nil && map_ids == nil
	named := map[ string ]bool{}
	for _ , id := range zone_ids { named[ "zone " + id ] = true }
	for _ , id := range map_ids { named[ "map " + id ] = true }
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		zones , maps = []string{} , []string{}
		changed_zones , changed_maps := []*Zone{} , []*SavedMap{}
		tx_err = tx.ForEach( db.BucketZones , func() any { return &Zone{} } , func( _ []byte , item any ) bool {
			zone := item.( *Zone )
			if zone.UserID != user_id || zone.Deleted() || ( all == false && named[ "zone " + zone.ID ] == false ) { return true }
			if setWay( &zone.Push , &zone.Pushover , &zone.IPB , way , on ) { changed_zones = append( changed_zones , zone ) }
			return true
		} )
		if tx_err != nil { return }
		tx_err = tx.ForEach( db.BucketMaps , func() any { return &SavedMap{} } , func( _ []byte , item any ) bool {
			each := item.( *SavedMap )
			if each.UserID != user_id || each.Deleted() || ( all == false && named[ "map " + each.ID ] == false ) { return true }
			if setWay( &each.Push , &each.Pushover , &each.IPB , way , on ) { changed_maps = append( changed_maps , each ) }
			return true
		} )
		if tx_err != nil { return }
		for _ , zone := range changed_zones {
			if tx_err = tx.Put( db.BucketZones , []byte( zone.ID ) , zone ); tx_err != nil { return }
			zones = append( zones , zone.ID )
		}
		for _ , each := range changed_maps {
			if tx_err = tx.Put( db.BucketMaps , []byte( each.ID ) , each ); tx_err != nil { return }
			maps = append( maps , each.ID )
		}
		return
	} )
	return
}
