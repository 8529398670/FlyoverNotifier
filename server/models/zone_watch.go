package models

import (
	errors "errors"
	slices "slices"
	time "time"

	db "flyovernotifier/server/db"
)

// When a zone alerts: any time, only in some windows, only while a watch
// someone started is running, or only while they are there. What counts is when an aircraft reaches the
// zone, not when it was first seen coming.
const (
	WhenAny = "any"
	// WhenTimes is only in the zone's windows.
	WhenTimes = "times"
	// WhenStarted is only while a watch of the zone is running.
	WhenStarted = "started"
	// WhenThere is only while the person is at the zone: see zone_there.go.
	WhenThere = "there"
)

const (
	MaxWindows      = 10
	MaxWatchMinutes = 24 * 60
)

// watchMinutesUsual is how long a zone is watched for until someone says.
const watchMinutesUsual = 60

var (
	ErrZoneWhen = errors.New( "alert_when must be any, times, started or there; times needs at least one window, and watch_minutes must be 1-1440" )
	ErrWindows  = errors.New( "alert times need days from 0 (Sunday) to 6, a start and an end as HH:MM, and a known time zone; there can be at most 10" )
)

// AlertWindow is a time of day on some days of the week, in the time
// zone of the zone that has it. One whose end is not after its start runs into
// the next day.
type AlertWindow struct {
	Days []int  `json:"days" jsonschema:"maxItems=7" jsonschema_description:"The days it starts on: 0 is Sunday, 6 Saturday."`
	From string `json:"from" jsonschema_description:"HH:MM."`
	To   string `json:"to" jsonschema_description:"HH:MM. When it is not after from, it is the next day's."`
}

// checkWindows cleans the windows and says whether they make sense.
func checkWindows( windows []AlertWindow , time_zone string ) ( result []AlertWindow , err error ) {
	if len( windows ) == 0 { return }
	if _ , zone_err := time.LoadLocation( time_zone ); zone_err != nil || time_zone == "" || len( windows ) > MaxWindows {
		err = ErrWindows
		return
	}
	for _ , window := range windows {
		from , from_err := time.Parse( "15:04" , window.From )
		to , to_err := time.Parse( "15:04" , window.To )
		days := slices.Clone( window.Days )
		slices.Sort( days )
		days = slices.Compact( days )
		if from_err != nil || to_err != nil || len( days ) == 0 || days[ 0 ] < 0 || days[ len( days ) - 1 ] > 6 {
			result , err = nil , ErrWindows
			return
		}
		// Written out in full, since they are compared as text.
		result = append( result , AlertWindow{ Days: days , From: from.Format( "15:04" ) , To: to.Format( "15:04" ) } )
	}
	return
}

// holds is whether a moment, already in the zone's time zone, is in the window.
func ( window *AlertWindow ) holds( at time.Time ) ( result bool ) {
	clock , today := at.Format( "15:04" ) , int( at.Weekday() )
	if window.From < window.To {
		result = slices.Contains( window.Days , today ) && clock >= window.From && clock < window.To
		return
	}
	yesterday := ( today + 6 ) % 7
	result = ( slices.Contains( window.Days , today ) && clock >= window.From ) || ( slices.Contains( window.Days , yesterday ) && clock < window.To )
	return
}

// inWindows is whether a moment falls in any of the windows.
func inWindows( windows []AlertWindow , time_zone string , at time.Time ) ( result bool ) {
	location , err := time.LoadLocation( time_zone )
	if err != nil { return }
	local := at.In( location )
	result = slices.ContainsFunc( windows , func( window AlertWindow ) bool { return window.holds( local ) } )
	return
}

// checkWhen cleans when the zone alerts. What the choice does not use is
// emptied.
func ( settings *ZoneSettings ) checkWhen() ( err error ) {
	if settings.WatchMinutes == 0 { settings.WatchMinutes = watchMinutesUsual }
	if settings.WatchMinutes < 1 || settings.WatchMinutes > MaxWatchMinutes {
		err = ErrZoneWhen
		return
	}
	settings.AlertWhen = settings.WhenOr()
	switch settings.AlertWhen {
	case WhenAny , WhenStarted , WhenThere:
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
	if err == nil { err = settings.checkThere() }
	return
}

// WhenOr is AlertWhen, or any time when nobody said.
func ( settings *ZoneSettings ) WhenOr() ( when string ) {
	when = settings.AlertWhen
	if when == "" { when = WhenAny }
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

// Loud is the zone with no quiet hours while a watch of it is running, which
// was asked for.
func ( zone *Zone ) Loud( now time.Time ) ( result *Zone ) {
	copied := *zone
	result = &copied
	if zone.Started( now ) { result.QuietFrom , result.QuietTo = "" , "" }
	return
}

// AlertsAt is whether an aircraft reaching the zone at a moment is alerted
// about. A running watch counts whatever the settings say. Whether the zone is
// switched on is not looked at.
func ( zone *Zone ) AlertsAt( at time.Time ) ( result bool ) {
	if zone.Started( at ) {
		result = true
		return
	}
	switch zone.WhenOr() {
	case WhenAny:
		result = true
	case WhenTimes:
		result = inWindows( zone.Windows , zone.TimeZone , at )
	case WhenThere:
		result = len( zone.Arrivals ) > 0
	}
	if zone.PausedBy != "" { result = false }
	return
}

// AlertsWithin is whether AlertsAt is true at any time from now until ahead
// has passed: whether the zone needs watching yet.
func ( zone *Zone ) AlertsWithin( now time.Time , ahead time.Duration ) ( result bool ) {
	// A window is at least a minute long.
	for at := now; result == false && at.After( now.Add( ahead ) ) == false; at = at.Add( time.Minute ) { result = zone.AlertsAt( at ) }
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
		found.settle( now )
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
