package db

import (
	fmt "fmt"
	time "time"
)

// mapsIntoZones ends saved maps. A zone used to take its notifications, quiet
// hours and alert times from the map it was in; each now holds its own, so
// every zone gets what its map had and alerts as it did before. The maps
// themselves, and which were shared, are then dropped.
//
// The bucket and field names are written out: they are gone from the code.
func mapsIntoZones( tx *Tx ) ( err error ) {
	maps := map[ string ]map[ string ]any{}
	if tx.tx.Bucket( []byte( "maps" ) ) != nil {
		err = tx.EachRecord( "maps" , func( key []byte , record map[ string ]any ) ( changed bool , visit_err error ) {
			maps[ string( key ) ] = record
			return
		} )
		if err != nil { return }
	}
	err = tx.EachRecord( BucketZones , func( _ []byte , zone map[ string ]any ) ( changed bool , visit_err error ) {
		in := maps[ textOf( zone , "map_id" ) ]
		// A deleted map no longer counted, except for a zone deleted with it,
		// which can still be put back.
		if in != nil && fmt.Sprint( in[ "user_id" ] ) == fmt.Sprint( zone[ "user_id" ] ) && ( in[ "deleted_at" ] == nil || zone[ "deleted_at" ] != nil ) { takeFromMap( zone , in ) }
		if textOf( zone , "alert_when" ) == "" { zone[ "alert_when" ] = "any" }
		delete( zone , "map_id" )
		delete( zone , "use_map_alerts" )
		changed = true
		return
	} )
	if err != nil { return }
	for _ , name := range []string{ "maps" , "map_shares" } {
		if tx.tx.Bucket( []byte( name ) ) == nil { continue }
		if err = tx.tx.DeleteBucket( []byte( name ) ); err != nil { return }
	}
	return
}

func takeFromMap( zone map[ string ]any , in map[ string ]any ) {
	windows , _ := zone[ "windows" ].( []any )
	if using , _ := zone[ "use_map_alerts" ].( bool ); using {
		for _ , field := range []string{ "push" , "ipb" , "pushover" , "urgency" , "sound" , "quiet_from" , "quiet_to" } {
			if value , has := in[ field ]; has { zone[ field ] = value } else { delete( zone , field ) }
		}
		// A zone has one time zone, for its windows and its quiet hours. Where
		// the two differ, the windows keep theirs.
		if textOf( in , "quiet_from" ) != "" && len( windows ) == 0 { zone[ "time_zone" ] = in[ "time_zone" ] }
	}
	if textOf( zone , "alert_when" ) == "" {
		alerts , _ := in[ "alerts" ].( bool )
		map_windows , _ := in[ "windows" ].( []any )
		switch {
		case alerts == false:
			zone[ "alert_when" ] = "started"
		case len( map_windows ) > 0:
			zone[ "alert_when" ] , zone[ "windows" ] , zone[ "time_zone" ] = "times" , map_windows , in[ "time_zone" ]
		default:
			zone[ "alert_when" ] = "any"
		}
	}
	// A watch of the map was one of all its zones.
	if until := timeOf( in , "watch_until" ); until.After( timeOf( zone , "watch_until" ) ) { zone[ "watch_until" ] = in[ "watch_until" ] }
}

func textOf( record map[ string ]any , field string ) ( text string ) {
	text , _ = record[ field ].( string )
	return
}

// timeOf is the zero time when there is none.
func timeOf( record map[ string ]any , field string ) ( at time.Time ) {
	at , _ = time.Parse( time.RFC3339Nano , textOf( record , field ) )
	return
}
