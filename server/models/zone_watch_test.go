package models

import (
	testing "testing"
	time "time"
)

func TestAZoneAlertsWhenItSays( t *testing.T ) {
	// 2026-12-14 is a Monday.
	at := func( hour int ) time.Time { return time.Date( 2026 , 12 , 14 , hour , 0 , 0 , 0 , time.UTC ) }
	zone := func( when string ) *Zone {
		return &Zone{ ZoneSettings: ZoneSettings{ Enabled: true , AlertWhen: when , Windows: []AlertWindow{ { Days: []int{ 1 } , From: "12:00" , To: "14:00" } } , TimeZone: "UTC" } }
	}
	for _ , each := range []struct{ when string; hour int; want bool }{
		{ "" , 3 , true } , { WhenAny , 3 , true } , { WhenTimes , 13 , true } , { WhenTimes , 14 , false } , { WhenStarted , 13 , false },
	} {
		if zone( each.when ).AlertsAt( at( each.hour ) ) != each.want { t.Errorf( "%q at %d: not %v" , each.when , each.hour , each.want ) }
	}

	until := at( 5 )
	for _ , when := range []string{ WhenAny , WhenTimes , WhenStarted } {
		watched := zone( when )
		watched.WatchUntil , watched.QuietFrom , watched.QuietTo = &until , "00:00" , "23:59"
		if watched.AlertsAt( at( 4 ) ) == false || watched.Loud( at( 4 ) ).Quiet( at( 4 ) ) { t.Errorf( "%q: a watched zone alerts, and is not quiet" , when ) }
		if watched.Quiet( at( 4 ) ) == false { t.Error( "the zone itself was changed" ) }
		if watched.Loud( until ).Quiet( until ) == false { t.Error( "a watch that is over does not end quiet hours" ) }
	}
	watched := zone( WhenStarted )
	watched.WatchUntil = &until
	if watched.AlertsAt( until ) { t.Error( "a watch ends" ) }
}

func TestAZonesWindows( t *testing.T ) {
	location , err := time.LoadLocation( "America/New_York" )
	if err != nil { t.Fatal( err ) }
	// 2026-12-14 is a Monday.
	at := func( day int , hour int , minute int ) time.Time { return time.Date( 2026 , 12 , day , hour , minute , 30 , 0 , location ).UTC() }
	windows , err := checkWindows( []AlertWindow{ { Days: []int{ 5 , 1 , 1 } , From: "7:00" , To: "09:00" } , { Days: []int{ 6 } , From: "22:00" , To: "02:00" } } , "America/New_York" )
	if err != nil || len( windows[ 0 ].Days ) != 2 || windows[ 0 ].From != "07:00" { t.Fatalf( "%v %v" , windows , err ) }
	zone := &Zone{ ZoneSettings: ZoneSettings{ AlertWhen: WhenTimes , Windows: windows , TimeZone: "America/New_York" } }
	for moment , want := range map[ time.Time ]bool{
		at( 14 , 6 , 59 ): false , at( 14 , 7 , 0 ): true , at( 14 , 8 , 59 ): true , at( 14 , 9 , 0 ): false,
		at( 15 , 8 , 0 ): false , at( 18 , 8 , 0 ): true,
		at( 19 , 21 , 0 ): false , at( 19 , 23 , 0 ): true , at( 20 , 1 , 0 ): true , at( 20 , 2 , 0 ): false , at( 19 , 1 , 0 ): false,
	} {
		if zone.AlertsAt( moment ) != want { t.Errorf( "%s: not %v" , moment.In( location ) , want ) }
	}
	if zone.AlertsWithin( at( 14 , 6 , 56 ) , 3 * time.Minute ) || zone.AlertsWithin( at( 14 , 6 , 57 ) , 3 * time.Minute ) == false { t.Error( "it is watched as long ahead as it warns" ) }

	for _ , wrong := range [][]AlertWindow{ { { Days: []int{} , From: "07:00" , To: "09:00" } } , { { Days: []int{ 7 } , From: "07:00" , To: "09:00" } } , { { Days: []int{ 1 } , From: "07:00" , To: "" } } , make( []AlertWindow , MaxWindows + 1 ) } {
		if _ , err := checkWindows( wrong , "America/New_York" ); err != ErrWindows { t.Errorf( "%v: %v" , wrong , err ) }
	}
	if _ , err := checkWindows( windows , "" ); err != ErrWindows { t.Error( "windows need a time zone" ) }
}
