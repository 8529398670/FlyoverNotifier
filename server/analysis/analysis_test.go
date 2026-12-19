package analysis

import (
	testing "testing"
	time "time"

	geo "flyovernotifier/server/geo"
	models "flyovernotifier/server/models"
)

var zone = &models.Zone{ ID: "z" , ZoneSettings: models.ZoneSettings{ Shape: models.ShapeCircle , Center: geo.Point{ Lat: 42 , Lon: -71 } , RadiusM: 1000 } }

// watch makes a record for every hour of the days before now for which on says
// yes, and puts each visit in its hour.
func watch( now time.Time , days int , on func( local time.Time ) bool , visits []models.Visit ) ( hours []*models.TrafficHour ) {
	by_hour := map[ int64 ]*models.TrafficHour{}
	for when := now.AddDate( 0 , 0 , -days ).UTC().Truncate( time.Hour ); when.Before( now ); when = when.Add( time.Hour ) {
		record := &models.TrafficHour{ Hour: when }
		if on( when.In( now.Location() ) ) { record.WatchedSeconds = 3600 }
		by_hour[ when.Unix() ] = record
		hours = append( hours , record )
	}
	for _ , visit := range visits {
		record := by_hour[ visit.At.UTC().Truncate( time.Hour ).Unix() ]
		record.Visits = append( record.Visits , visit )
	}
	return
}

func always( time.Time ) ( on bool ) { on = true; return }

func visit( flight string , at time.Time ) ( made models.Visit ) {
	made = models.Visit{ Hex: flight , Flight: flight , Type: "B738" , At: at , AwayM: 2000 , AltitudeFt: 9000 , TrackDeg: 350 }
	return
}

func find( report *Report , name string ) ( found []Regular ) {
	for _ , each := range report.Regulars {
		if each.Name == name { found = append( found , each ) }
	}
	return
}

func TestWhatKeepsComingBack( t *testing.T ) {
	boston , err := time.LoadLocation( "America/New_York" )
	if err != nil { t.Fatal( err ) }
	// Across the end of summer time on November 1, so the same hour on the
	// clock is another one in UTC.
	now := time.Date( 2026 , 11 , 12 , 12 , 0 , 0 , 0 , boston )
	visits := []models.Visit{}
	for days := 1; days <= 28; days++ {
		day := now.AddDate( 0 , 0 , -days )
		on := func( hour int , minute int ) ( when time.Time ) { when = time.Date( day.Year() , day.Month() , day.Day() , hour , minute , 0 , 0 , boston ); return }
		visits = append( visits , visit( "DAILY" , on( 14 , 10 + days % 5 ) ) )
		// Either side of midnight.
		visits = append( visits , visit( "NIGHT" , on( 23 , 50 + 5 * ( days % 4 ) ) ) )
		// Twice a day is two regulars.
		visits = append( visits , visit( "TWICE" , on( 8 , 0 ) ) , visit( "TWICE" , on( 18 , 0 ) ) )
		if day.Weekday() == time.Saturday { visits = append( visits , visit( "WEEKLY" , on( 10 , 0 ) ) ) }
		// At any hour, so never at a usual one.
		visits = append( visits , visit( "ROAMS" , on( days * 7 % 24 , 30 ) ) )
		if days > 26 { visits = append( visits , visit( "RARE" , on( 9 , 0 ) ) ) }
	}
	report := Of( zone , watch( now , 30 , always , visits ) , Options{ WithinM: 5000 , Location: boston , Now: now } )

	daily := find( report , "DAILY" )
	if len( daily ) != 1 || daily[ 0 ].SeenDays != 28 || daily[ 0 ].WatchedDays != 28 || daily[ 0 ].Chance < 0.9 { t.Fatalf( "daily: %+v" , daily ) }
	if daily[ 0 ].Minute != 14 * 60 + 12 || daily[ 0 ].NextAt.Equal( time.Date( 2026 , 11 , 12 , 14 , 12 , 0 , 0 , boston ) ) == false { t.Fatalf( "daily: %+v" , daily[ 0 ] ) }
	night := find( report , "NIGHT" )
	if len( night ) != 1 || night[ 0 ].SeenDays != 28 || night[ 0 ].Early < 23 * 60 || night[ 0 ].Late > 60 { t.Fatalf( "night: %+v" , night ) }
	if len( find( report , "TWICE" ) ) != 2 { t.Fatalf( "twice: %+v" , find( report , "TWICE" ) ) }
	weekly := find( report , "WEEKLY" )
	if len( weekly ) != 1 || weekly[ 0 ].SeenDays != 4 || weekly[ 0 ].NextAt.Weekday() != time.Saturday { t.Fatalf( "weekly: %+v" , weekly ) }
	for _ , name := range []string{ "ROAMS" , "RARE" } {
		if found := find( report , name ); len( found ) != 0 { t.Fatalf( "%s: %+v" , name , found ) }
	}
}

// A flight that stopped coming stops being expected, unless it is only that
// nobody was watching.
func TestWhatStoppedComing( t *testing.T ) {
	now := time.Date( 2026 , 6 , 30 , 12 , 0 , 0 , 0 , time.UTC )
	visits := []models.Visit{}
	for days := 15; days <= 30; days++ { visits = append( visits , visit( "GONE" , time.Date( 2026 , 6 , 30 - days , 15 , 0 , 0 , 0 , time.UTC ) ) ) }
	options := Options{ WithinM: 5000 , Location: time.UTC , Now: now }
	if found := find( Of( zone , watch( now , 31 , always , visits ) , options ) , "GONE" ); len( found ) != 0 { t.Fatalf( "still expected: %+v" , found ) }
	until := now.AddDate( 0 , 0 , -14 )
	if found := find( Of( zone , watch( now , 31 , func( local time.Time ) bool { return local.Before( until ) } , visits ) , options ) , "GONE" ); len( found ) != 1 || found[ 0 ].WatchedDays != 16 { t.Fatalf( "not watched: %+v" , found ) }
}

func TestCounts( t *testing.T ) {
	now := time.Date( 2026 , 6 , 30 , 12 , 0 , 0 , 0 , time.UTC )
	when := func( days int , hour int ) ( at time.Time ) { at = time.Date( 2026 , 6 , 30 - days , hour , 5 , 0 , 0 , time.UTC ); return }
	over , far := visit( "OVER" , when( 1 , 9 ) ) , visit( "FAR" , when( 1 , 9 ) )
	over.AwayM , far.AwayM = 900 , 6100
	visits := []models.Visit{ over , far , visit( "A" , when( 2 , 20 ) ) , visit( "A" , when( 3 , 20 ) ) }
	// 20:00 is watched on every day, the rest only on the last two.
	hours := watch( now , 10 , func( local time.Time ) bool { return local.Hour() == 20 || local.After( now.AddDate( 0 , 0 , -2 ) ) } , visits )
	report := Of( zone , hours , Options{ WithinM: 5000 , Location: time.UTC , Now: now } )
	if report.Visits != 3 || report.Overhead != 1 || report.Aircraft != 2 || report.Directions[ 0 ] != 3 { t.Fatalf( "%+v" , report ) }
	if report.Types[ 0 ].Count != 3 || report.Flights[ 0 ].Key != "A" { t.Fatalf( "%+v %+v" , report.Types , report.Flights ) }
	// More were seen at 20:00, but it was watched for longer.
	if hour , found := report.Busiest(); found == false || hour != 9 { t.Fatalf( "busiest %d %v" , hour , found ) }
	if over_only := Of( zone , hours , Options{ Location: time.UTC , Now: now } ); over_only.Visits != 1 { t.Fatalf( "over: %d" , over_only.Visits ) }
	if empty := Of( zone , nil , Options{ Location: time.UTC , Now: now } ); empty.Since.IsZero() == false || len( empty.Regulars ) != 0 { t.Fatalf( "%+v" , empty ) }
}
