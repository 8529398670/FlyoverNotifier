package models

import (
	errors "errors"
	time "time"

	db "flyovernotifier/server/db"
)

// When one zone alerts, in place of what its map says.
const (
	// WhenMap follows the map. In no map, that is any time.
	WhenMap = ""
	// WhenAny is any time, even when the map says otherwise.
	WhenAny = "any"
	// WhenTimes is only in the zone's own windows.
	WhenTimes = "times"
	// WhenStarted is only while a watch of the zone is running.
	WhenStarted = "started"
)

// watchMinutesUsual is how long a zone is watched for until someone says.
const watchMinutesUsual = 60

var ErrZoneWhen = errors.New( "alert_when must be empty, any, times or started; times needs at least one window, and watch_minutes must be 1-1440" )

// checkWhen cleans when the zone alerts. What the choice does not use is
// emptied.
func ( settings *ZoneSettings ) checkWhen() ( err error ) {
	if settings.WatchMinutes == 0 { settings.WatchMinutes = watchMinutesUsual }
	if settings.WatchMinutes < 1 || settings.WatchMinutes > MaxWatchMinutes {
		err = ErrZoneWhen
		return
	}
	switch settings.AlertWhen {
	case WhenMap , WhenAny , WhenStarted:
		settings.Windows = nil
	case WhenTimes:
		if len( settings.Windows ) == 0 {
			err = ErrZoneWhen
			return
		}
		settings.Windows , err = checkWindows( settings.Windows , settings.TimeZone )
	default:
		err = ErrZoneWhen
	}
	return
}

// WatchMinutesOr is WatchMinutes, for a zone from before there was one too.
func ( settings *ZoneSettings ) WatchMinutesOr() ( minutes int ) {
	minutes = settings.WatchMinutes
	if minutes == 0 { minutes = watchMinutesUsual }
	return
}

// Started is whether a watch of the zone itself is still running at a moment.
func ( zone *Zone ) Started( at time.Time ) ( result bool ) {
	result = zone.WatchUntil != nil && at.Before( *zone.WatchUntil )
	return
}

// AlertsAt is whether an aircraft reaching the zone at a moment is alerted
// about. in is the zone's map, nil for none. A running watch of either one was
// asked for, so it counts whatever the settings say. Whether the zone is
// switched on is not looked at.
func ( zone *Zone ) AlertsAt( in *SavedMap , at time.Time ) ( result bool ) {
	if zone.Started( at ) || ( in != nil && in.Started( at ) ) {
		result = true
		return
	}
	switch zone.AlertWhen {
	case WhenAny:
		result = true
	case WhenTimes:
		result = inWindows( zone.Windows , zone.TimeZone , at )
	case WhenStarted:
	default:
		result = in == nil || in.AlertsAt( at )
	}
	return
}

// AlertsWithin is whether AlertsAt is true at any time from now until ahead
// has passed: whether the zone needs watching yet.
func ( zone *Zone ) AlertsWithin( in *SavedMap , now time.Time , ahead time.Duration ) ( result bool ) {
	// A window is at least a minute long.
	for at := now; result == false && at.After( now.Add( ahead ) ) == false; at = at.Add( time.Minute ) { result = zone.AlertsAt( in , at ) }
	return
}

// WatchZone starts a watch of one of the person's own zones for that long from
// now, in place of any that is running. None at all stops it.
func WatchZone( store *db.Store , user_id uint64 , zone_id string , length time.Duration , now time.Time ) ( updated *Zone , err error ) {
	err = store.UpdateValue( db.BucketZones , []byte( zone_id ) , func() any { return &Zone{} } , func( item any ) ( mutate_err error ) {
		found := item.( *Zone )
		if found.UserID != user_id || found.Deleted() {
			mutate_err = db.ErrNotFound
			return
		}
		found.WatchUntil = nil
		if length > 0 {
			until := now.Add( length ).UTC()
			found.WatchUntil = &until
		}
		updated = found
		return
	} )
	if err != nil { updated = nil }
	return
}
