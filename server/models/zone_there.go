package models

import (
	errors "errors"
	slices "slices"
	time "time"

	db "flyovernotifier/server/db"
	geo "flyovernotifier/server/geo"
)

// Zones that alert only while the person is there (WhenThere). When someone
// has arrived or left is worked out from their positions in
// server/flyover/arrive.go; here it is kept, so a zone goes on alerting once
// their page is closed. Where they were is never written down.

// What counts as being there.
const (
	// ThereEnter is crossing the zone's border.
	ThereEnter = "enter"
	// ThereArrive is staying near its middle.
	ThereArrive = "arrive"
)

const (
	ThereDistanceMinM = 10
	ThereDistanceMaxM = 5000
	ThereSecondsMax   = 600
	// ThereSecondsUsual and thereDistanceUsualM, 200 feet, are for nobody saying.
	ThereSecondsUsual   = 10
	thereDistanceUsualM = 61
)

var ErrZoneThere = errors.New( "there_on must be enter or arrive, there_distance_m 10-5000 and there_seconds 0-600; a zone that follows you cannot wait for you to get there" )

// Arrival is one device that is at a zone. UserID is whose: an account's copy
// takes its zones as they are, and nobody has arrived at those.
type Arrival struct {
	UserID   uint64    `json:"user_id"`
	DeviceID string    `json:"device_id"`
	At       time.Time `json:"at"`
}

// checkThere cleans what counts as being there.
func ( settings *ZoneSettings ) checkThere() ( err error ) {
	if settings.AlertWhen != WhenThere {
		settings.ThereOn , settings.ThereDistanceM , settings.ThereSeconds , settings.ThereKeepGPS = "" , 0 , 0 , false
		return
	}
	if settings.ThereOn == "" { settings.ThereOn = ThereEnter }
	settings.ThereDistanceM = settings.ThereDistanceOr()
	known := settings.ThereOn == ThereEnter || settings.ThereOn == ThereArrive
	near := settings.ThereDistanceM >= ThereDistanceMinM && settings.ThereDistanceM <= ThereDistanceMaxM
	if known == false || near == false || settings.ThereSeconds < 0 || settings.ThereSeconds > ThereSecondsMax || settings.Shape == ShapeFollow { err = ErrZoneThere }
	return
}

// ThereDistanceOr is how near the middle counts, for a zone that does not say.
func ( settings *ZoneSettings ) ThereDistanceOr() ( meters float64 ) {
	meters = settings.ThereDistanceM
	if meters == 0 { meters = thereDistanceUsualM }
	return
}

// sameThere is whether two settings agree on where the zone is and what counts
// as being there. The name, how it alerts and the rest do not matter.
func ( settings *ZoneSettings ) sameThere( other *ZoneSettings ) ( same bool ) {
	same = settings.WhenOr() == other.WhenOr() && settings.ThereOn == other.ThereOn && settings.ThereDistanceM == other.ThereDistanceM && settings.ThereSeconds == other.ThereSeconds &&
		settings.Shape == other.Shape && settings.Center == other.Center && settings.RadiusM == other.RadiusM && slices.EqualFunc( settings.Points , other.Points , func( a geo.Point , b geo.Point ) bool { return a == b } )
	return
}

// HasArrived is whether that device is at the zone.
func ( zone *Zone ) HasArrived( device string ) ( result bool ) {
	result = slices.ContainsFunc( zone.Arrivals , func( each Arrival ) bool { return each.DeviceID == device } )
	return
}

// ArrivedAt is since when anyone has been there, nil for nobody.
func ( zone *Zone ) ArrivedAt() ( at *time.Time ) {
	if len( zone.Arrivals ) > 0 { at = &zone.Arrivals[ 0 ].At }
	return
}

// ownArrivals drops those that came with a copy of someone else's zone.
func ( zone *Zone ) ownArrivals() {
	zone.Arrivals = slices.DeleteFunc( zone.Arrivals , func( each Arrival ) bool { return each.UserID != zone.UserID } )
}

// pauses is whether a zone that follows is left out while someone is at this
// one: only one around the device that arrived, or around any device.
func ( zone *Zone ) pauses( follower *Zone ) ( result bool ) {
	result = zone.Enabled && zone.WhenOr() == WhenThere && zone.ThereKeepGPS == false && len( zone.Arrivals ) > 0 &&
		follower.Shape == ShapeFollow && follower.UserID == zone.UserID && ( follower.DeviceID == "" || zone.HasArrived( follower.DeviceID ) )
	return
}

// pauseFollowers fills in PausedBy of every zone in a list.
func pauseFollowers( zones []*Zone ) {
	for _ , there := range zones {
		if len( there.Arrivals ) == 0 { continue }
		for _ , zone := range zones {
			if zone.PausedBy == "" && there.pauses( zone ) { zone.PausedBy = there.ID }
		}
	}
}

// MoveArrivals writes down that a device is now at one of the person's own
// zones, and at none of the others. arrived is empty for a device that is
// nowhere. gone are other devices to forget everywhere.
func MoveArrivals( store *db.Store , user_id uint64 , device string , arrived string , gone func( device string ) bool , now time.Time ) ( err error ) {
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		changed := []*Zone{}
		tx_err = tx.ForEach( db.BucketZones , func() any { return &Zone{} } , func( _ []byte , item any ) bool {
			zone := item.( *Zone )
			if zone.UserID != user_id || zone.Deleted() { return true }
			zone.ownArrivals()
			before := len( zone.Arrivals )
			here := zone.ID == arrived && zone.WhenOr() == WhenThere
			zone.Arrivals = slices.DeleteFunc( zone.Arrivals , func( each Arrival ) bool {
				if each.DeviceID == device { return here == false }
				return gone( each.DeviceID )
			} )
			adds := here && zone.HasArrived( device ) == false
			if adds || len( zone.Arrivals ) != before {
				if adds { zone.Arrivals = append( zone.Arrivals , Arrival{ UserID: user_id , DeviceID: device , At: now.UTC() } ) }
				changed = append( changed , zone )
			}
			return true
		} )
		for _ , zone := range changed {
			if tx_err != nil { return }
			tx_err = tx.Put( db.BucketZones , []byte( zone.ID ) , zone )
		}
		return
	} )
	return
}

// LeaveZone says that nobody is at one of the person's own zones any more.
func LeaveZone( store *db.Store , user_id uint64 , zone_id string , now time.Time ) ( updated *Zone , err error ) {
	err = store.UpdateValue( db.BucketZones , []byte( zone_id ) , func() any { return &Zone{} } , func( item any ) ( mutate_err error ) {
		found := item.( *Zone )
		if found.UserID != user_id || found.Deleted() {
			mutate_err = db.ErrNotFound
			return
		}
		found.settle( now )
		found.Arrivals = nil
		updated = found
		return
	} )
	if err != nil { updated = nil }
	return
}
