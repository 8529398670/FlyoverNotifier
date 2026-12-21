package models

import (
	errors "errors"
	slices "slices"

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

// Keep names what a change said nothing about, which stays as it was. When
// is when a zone alerts.
type Keep struct {
	Pushover bool
	Urgency  bool
	Sound    bool
	When     bool
	Steady   bool
	// SteadyTurn and SteadyAnyway are the two numbers that go with Steady.
	SteadyTurn   bool
	SteadyAnyway bool
	// MilitaryOverhead and IgnoreHeight are what else can count as hearable.
	MilitaryOverhead bool
	IgnoreHeight     bool
	// Filter is which aircraft it alerts about.
	Filter bool
	// Heard is how loud counts as hearable.
	Heard    bool
}

// The ways an alert can be sent, as a zone switches them.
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

// SetWayEverywhere switches one way on or off for all of a person's zones, or
// only for those named when zone_ids is not nil. It answers with the ones it
// changed, which is what undoing it has to name.
func SetWayEverywhere( store *db.Store , user_id uint64 , way string , on bool , zone_ids []string ) ( zones []string , err error ) {
	if way != WayPush && way != WayPushover && way != WayIPB {
		err = errors.New( "no such way to send alerts" )
		return
	}
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		zones = []string{}
		changed := []*Zone{}
		tx_err = tx.ForEach( db.BucketZones , func() any { return &Zone{} } , func( _ []byte , item any ) bool {
			zone := item.( *Zone )
			if zone.UserID != user_id || zone.Deleted() || ( zone_ids != nil && slices.Contains( zone_ids , zone.ID ) == false ) { return true }
			if setWay( &zone.Push , &zone.Pushover , &zone.IPB , way , on ) { changed = append( changed , zone ) }
			return true
		} )
		if tx_err != nil { return }
		for _ , zone := range changed {
			if tx_err = tx.Put( db.BucketZones , []byte( zone.ID ) , zone ); tx_err != nil { return }
			zones = append( zones , zone.ID )
		}
		return
	} )
	return
}
