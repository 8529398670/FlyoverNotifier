package models

import (
	time "time"

	db "flyovernotifier/server/db"
)

// Switching a zone on or off for a while. Nothing runs when the time is up:
// whoever reads a zone settles it first.

// MaxSwitchMinutes is the longest a zone can be switched for: a year.
const MaxSwitchMinutes = 365 * 24 * 60

// settle makes the switches that are due by now.
func ( zone *Zone ) settle( now time.Time ) {
	for len( zone.Switches ) > 0 && now.Before( zone.Switches[ 0 ] ) == false {
		zone.Enabled , zone.Switches = zone.Enabled == false , zone.Switches[ 1: ]
	}
}

// switchFor turns a settled zone on or off until a moment. From then on it is
// what it would have been: one that is on until five and is turned off for
// half an hour comes back on, and still goes off at five.
func ( zone *Zone ) switchFor( enabled bool , until time.Time ) {
	later := *zone
	later.settle( until )
	zone.Enabled , zone.Switches = enabled , nil
	if later.Enabled != enabled { zone.Switches = append( zone.Switches , until ) }
	zone.Switches = append( zone.Switches , later.Switches... )
}

// SwitchAt is when the zone next switches itself over, nil for never.
func ( zone *Zone ) SwitchAt() ( at *time.Time ) {
	if len( zone.Switches ) > 0 { at = &zone.Switches[ 0 ] }
	return
}

// SwitchMinutesOr is how long to offer to switch it for.
func ( zone *Zone ) SwitchMinutesOr() ( minutes int ) {
	minutes = zone.SwitchMinutes
	if minutes == 0 { minutes = zone.WatchMinutesOr() }
	return
}

// SwitchZone turns one of the person's own zones on or off for that long from
// now. One that only alerts at some times is watched for as long as it is
// turned on, or turning it on could do nothing.
func SwitchZone( store *db.Store , user_id uint64 , zone_id string , enabled bool , length time.Duration , now time.Time ) ( updated *Zone , err error ) {
	err = store.UpdateValue( db.BucketZones , []byte( zone_id ) , func() any { return &Zone{} } , func( item any ) ( mutate_err error ) {
		found := item.( *Zone )
		if found.UserID != user_id || found.Deleted() {
			mutate_err = db.ErrNotFound
			return
		}
		found.settle( now )
		until := now.Add( length ).UTC()
		if enabled && found.WhenOr() != WhenAny { found.WatchUntil = &until }
		if enabled && ( found.WhenOr() == WhenStarted || found.WhenOr() == WhenThere ) {
			// Its watch is what ends. Switched on with none, it
			// is off, or waits for the person to get there.
			found.Enabled , found.Switches = true , nil
		} else { found.switchFor( enabled , until ) }
		found.SwitchMinutes = int( length / time.Minute )
		updated = found
		return
	} )
	if err != nil { updated = nil }
	return
}
