package models

import (
	testing "testing"
	time "time"
)

func TestAZoneSaysItselfWhenItAlerts( t *testing.T ) {
	// 2026-12-14 is a Monday.
	at := func( hour int ) time.Time { return time.Date( 2026 , 12 , 14 , hour , 0 , 0 , 0 , time.UTC ) }
	monday := func( from string , to string ) []AlertWindow { return []AlertWindow{ { Days: []int{ 1 } , From: from , To: to } } }
	any_time , off := &SavedMap{ MapSettings: MapSettings{ Alerts: true } } , &SavedMap{}
	mornings := &SavedMap{ MapSettings: MapSettings{ Alerts: true , Windows: monday( "06:00" , "09:00" ) , TimeZone: "UTC" } }
	zone := func( when string ) *Zone {
		return &Zone{ ZoneSettings: ZoneSettings{ Enabled: true , AlertWhen: when , Windows: monday( "12:00" , "14:00" ) , TimeZone: "UTC" } }
	}
	for _ , each := range []struct{ when string; in *SavedMap; hour int; want bool }{
		{ WhenMap , nil , 3 , true } , { WhenMap , off , 3 , false } , { WhenMap , mornings , 7 , true } , { WhenMap , mornings , 13 , false },
		{ WhenAny , nil , 3 , true } , { WhenAny , off , 3 , true } , { WhenAny , mornings , 13 , true },
		{ WhenTimes , nil , 13 , true } , { WhenTimes , nil , 14 , false } , { WhenTimes , any_time , 7 , false } , { WhenTimes , off , 13 , true } , { WhenTimes , mornings , 7 , false },
		{ WhenStarted , nil , 13 , false } , { WhenStarted , any_time , 13 , false },
	} {
		asked := zone( each.when )
		if asked.AlertsAt( each.in , at( each.hour ) ) != each.want { t.Errorf( "%q at %d: not %v" , each.when , each.hour , each.want ) }
		// Switched off under a map only when nothing can alert.
		if each.want && asked.Under( each.in , at( each.hour ) ).Enabled == false { t.Errorf( "%q at %d is off" , each.when , each.hour ) }
	}

	until := at( 5 )
	for _ , when := range []string{ WhenMap , WhenAny , WhenTimes , WhenStarted } {
		watched := zone( when )
		watched.WatchUntil , watched.QuietFrom , watched.QuietTo = &until , "00:00" , "23:59"
		for _ , in := range []*SavedMap{ nil , off } {
			under := watched.Under( in , at( 4 ) )
			if watched.AlertsAt( in , at( 4 ) ) == false || under.Enabled == false || under.Quiet( at( 4 ) ) { t.Errorf( "%q: a watched zone is on, and not quiet" , when ) }
		}
		if watched.Quiet( at( 4 ) ) == false { t.Error( "the zone itself was changed" ) }
	}
	if watched := zone( WhenStarted ); watched.AlertsAt( &SavedMap{ WatchUntil: &until } , at( 4 ) ) == false { t.Error( "a watch of the map is one of all its zones" ) }
	watched := zone( WhenStarted )
	watched.WatchUntil = &until
	if watched.AlertsAt( nil , until ) { t.Error( "a watch ends" ) }

	// The map's notifications do not take the windows' time zone away.
	using := zone( WhenTimes )
	using.UseMapAlerts = true
	if using.Under( any_time , at( 13 ) ).TimeZone != "UTC" { t.Error( "the windows lost their time zone" ) }
}
