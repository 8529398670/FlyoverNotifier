package models

import (
	testing "testing"
	time "time"
)

func TestAMapAlertsInItsWindowsAndWhileWatched( t *testing.T ) {
	location , err := time.LoadLocation( "America/New_York" )
	if err != nil { t.Fatal( err ) }
	// 2026-12-14 is a Monday.
	at := func( day int , hour int , minute int ) time.Time { return time.Date( 2026 , 12 , day , hour , minute , 30 , 0 , location ).UTC() }
	windows , err := checkWindows( []AlertWindow{ { Days: []int{ 5 , 1 , 1 } , From: "7:00" , To: "09:00" } , { Days: []int{ 6 } , From: "22:00" , To: "02:00" } } , "America/New_York" )
	if err != nil || len( windows[ 0 ].Days ) != 2 || windows[ 0 ].From != "07:00" { t.Fatalf( "%v %v" , windows , err ) }
	saved := &SavedMap{ MapSettings: MapSettings{ Alerts: true , Windows: windows , TimeZone: "America/New_York" } }
	for moment , want := range map[ time.Time ]bool{
		at( 14 , 6 , 59 ): false , at( 14 , 7 , 0 ): true , at( 14 , 8 , 59 ): true , at( 14 , 9 , 0 ): false,
		at( 15 , 8 , 0 ): false , at( 18 , 8 , 0 ): true,
		at( 19 , 21 , 0 ): false , at( 19 , 23 , 0 ): true , at( 20 , 1 , 0 ): true , at( 20 , 2 , 0 ): false , at( 19 , 1 , 0 ): false,
	} {
		if saved.AlertsAt( moment ) != want { t.Errorf( "%s: not %v" , moment.In( location ) , want ) }
	}
	if ( &Zone{} ).AlertsWithin( saved , at( 14 , 6 , 56 ) , 3 * time.Minute ) || ( &Zone{} ).AlertsWithin( saved , at( 14 , 6 , 57 ) , 3 * time.Minute ) == false { t.Error( "it is watched as long ahead as it warns" ) }

	until := at( 15 , 12 , 0 )
	saved.Alerts , saved.WatchUntil = false , &until
	if saved.AlertsAt( at( 15 , 11 , 59 ) ) == false || saved.AlertsAt( until ) || saved.AlertsAt( at( 14 + 7 , 8 , 0 ) ) { t.Error( "a watch alerts until it ends, and no longer" ) }
	zone := &Zone{ ZoneSettings: ZoneSettings{ Enabled: true , QuietFrom: "00:00" , QuietTo: "23:59" , TimeZone: "America/New_York" } }
	if under := zone.Under( saved , at( 15 , 11 , 0 ) ); under.Enabled == false || under.Quiet( at( 15 , 11 , 0 ) ) { t.Error( "a watched zone is on, and not quiet" ) }
	if zone.Under( saved , at( 15 , 13 , 0 ) ).Enabled { t.Error( "it goes back to being off" ) }
	zone.Enabled = false
	if zone.Under( saved , at( 15 , 11 , 0 ) ).Enabled { t.Error( "a zone that is off stays off" ) }

	for _ , wrong := range [][]AlertWindow{ { { Days: []int{} , From: "07:00" , To: "09:00" } } , { { Days: []int{ 7 } , From: "07:00" , To: "09:00" } } , { { Days: []int{ 1 } , From: "07:00" , To: "" } } , make( []AlertWindow , MaxMapWindows + 1 ) } {
		if _ , err := checkWindows( wrong , "America/New_York" ); err != ErrMapWindows { t.Errorf( "%v: %v" , wrong , err ) }
	}
	if _ , err := checkWindows( windows , "" ); err != ErrMapWindows { t.Error( "windows need a time zone" ) }
}
