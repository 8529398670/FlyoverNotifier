package models

import (
	errors "errors"
	slices "slices"
	time "time"

	db "flyovernotifier/server/db"
)

// When a map's zones alert: any time, only in its windows, or only while a
// watch someone started is running. What counts is when an aircraft reaches
// the zone, not when it was first seen coming.

const (
	MaxMapWindows   = 10
	MaxWatchMinutes = 24 * 60
)

var ErrMapWindows = errors.New( "alert times need days from 0 (Sunday) to 6, a start and an end as HH:MM, and a known time zone; a map has at most 10" )

// AlertWindow is a time of day on some days of the week, in the map's time
// zone. One whose end is not after its start runs into the next day.
type AlertWindow struct {
	Days []int  `json:"days" jsonschema:"maxItems=7" jsonschema_description:"The days it starts on: 0 is Sunday, 6 Saturday."`
	From string `json:"from" jsonschema_description:"HH:MM."`
	To   string `json:"to" jsonschema_description:"HH:MM. When it is not after from, it is the next day's."`
}

// checkWindows cleans the windows and says whether they make sense.
func checkWindows( windows []AlertWindow , time_zone string ) ( result []AlertWindow , err error ) {
	if len( windows ) == 0 { return }
	if _ , zone_err := time.LoadLocation( time_zone ); zone_err != nil || time_zone == "" || len( windows ) > MaxMapWindows {
		err = ErrMapWindows
		return
	}
	for _ , window := range windows {
		from , from_err := time.Parse( "15:04" , window.From )
		to , to_err := time.Parse( "15:04" , window.To )
		days := slices.Clone( window.Days )
		slices.Sort( days )
		days = slices.Compact( days )
		if from_err != nil || to_err != nil || len( days ) == 0 || days[ 0 ] < 0 || days[ len( days ) - 1 ] > 6 {
			result , err = nil , ErrMapWindows
			return
		}
		// Written out in full, since they are compared as text.
		result = append( result , AlertWindow{ Days: days , From: from.Format( "15:04" ) , To: to.Format( "15:04" ) } )
	}
	return
}

// holds is whether a moment, already in the map's time zone, is in the window.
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

// Started is whether a watch someone started is still running at a moment.
func ( saved *SavedMap ) Started( at time.Time ) ( result bool ) {
	result = saved.WatchUntil != nil && at.Before( *saved.WatchUntil )
	return
}

// AlertsAt is whether an aircraft reaching one of the map's zones at a moment
// is alerted about.
func ( saved *SavedMap ) AlertsAt( at time.Time ) ( result bool ) {
	if saved.Started( at ) {
		result = true
		return
	}
	if saved.Alerts == false || len( saved.Windows ) == 0 {
		result = saved.Alerts
		return
	}
	location , err := time.LoadLocation( saved.TimeZone )
	if err != nil { return }
	local := at.In( location )
	result = slices.ContainsFunc( saved.Windows , func( window AlertWindow ) bool { return window.holds( local ) } )
	return
}

// AlertsWithin is whether AlertsAt is true at any time from now until ahead
// has passed: whether the map's zones need watching yet.
func ( saved *SavedMap ) AlertsWithin( now time.Time , ahead time.Duration ) ( result bool ) {
	// A window is at least a minute long.
	for at := now; result == false && at.After( now.Add( ahead ) ) == false; at = at.Add( time.Minute ) { result = saved.AlertsAt( at ) }
	return
}

// WatchMap starts a watch of one of the person's own maps for that long from
// now, in place of any that is running. None at all stops it.
func WatchMap( store *db.Store , user_id uint64 , map_id string , length time.Duration , now time.Time ) ( updated *SavedMap , err error ) {
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		found , tx_err := getMapTx( tx , user_id , map_id )
		if tx_err != nil { return }
		found.WatchUntil = nil
		if length > 0 {
			until := now.Add( length ).UTC()
			found.WatchUntil = &until
		}
		updated = found
		tx_err = tx.Put( db.BucketMaps , []byte( map_id ) , found )
		return
	} )
	if err != nil { updated = nil }
	return
}
