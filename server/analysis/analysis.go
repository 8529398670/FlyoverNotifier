// Package analysis turns what has flown near a zone (models.TrafficHour) into
// what can be said about it: the busy hours, the usual aircraft, and the
// flights that keep coming back and when the next is due.
//
//   - analysis.go counts;
//   - regulars.go finds the flights that come back.
//
// Rates are for each hour watched, never for each hour on the clock: a zone is
// not always watched, and an hour nobody watched says nothing.
package analysis

import (
	math "math"
	sort "sort"
	time "time"

	models "flyovernotifier/server/models"
)

const (
	// countsMost is how long each list of the most seen may be.
	countsMost = 10
	// rateLeast is how many hours must have been watched at some time of day
	// before a rate for it is worth saying.
	rateLeast = 0.5
)

// Options is what to look at.
type Options struct {
	// WithinM is how close to the zone's edge counts, 0 for over it.
	WithinM  float64
	Location *time.Location
	Now      time.Time
}

// Slot is one hour of the day, or of the week.
type Slot struct {
	// Weekday is 0 for Sunday.
	Weekday int
	Hour    int
	Visits  int
	Watched float64
}

// Rate is visits in an hour watched. known is false with too little watched.
func ( slot *Slot ) Rate() ( rate float64 , known bool ) {
	if known = slot.Watched >= rateLeast; known { rate = float64( slot.Visits ) / slot.Watched }
	return
}

// Count is one line of a most seen list. Example is the latest visit in it.
type Count struct {
	Key     string
	Count   int
	Example *models.Visit
}

type Report struct {
	// Since is the first hour watched, zero for never.
	Since        time.Time
	WatchedHours float64
	WatchedDays  int
	Visits       int
	Overhead     int
	Military     int
	Aircraft     int
	// MedianAltitudeFt is 0 without visits.
	MedianAltitudeFt float64
	Hours            [ 24 ]Slot
	// Week is by weekday, then hour.
	Week          [ 7 ][ 24 ]Slot
	Types         []Count
	Flights       []Count
	Registrations []Count
	// Directions is how many were flying toward each eighth of the compass,
	// north first.
	Directions [ 8 ]int
	Regulars   []Regular
}

// PerDay is the visits in a whole day of watching.
func ( report *Report ) PerDay() ( rate float64 ) {
	if report.WatchedHours > 0 { rate = float64( report.Visits ) * 24 / report.WatchedHours }
	return
}

// Busiest is the hour of the day with the most visits for the time watched.
// found is false until there is one.
func ( report *Report ) Busiest() ( hour int , found bool ) {
	most := 0.0
	for index := range report.Hours {
		if rate , known := report.Hours[ index ].Rate(); known && rate > most { hour , most , found = index , rate , true }
	}
	return
}

// seen is a visit that counts, with its local time.
type seen struct {
	visit *models.Visit
	local time.Time
}

// Of works out everything from a zone's hours.
func Of( zone *models.Zone , hours []*models.TrafficHour , options Options ) ( report *Report ) {
	report = &Report{}
	for hour := range 24 {
		report.Hours[ hour ].Hour = hour
		for weekday := range 7 { report.Week[ weekday ][ hour ] = Slot{ Weekday: weekday , Hour: hour } }
	}
	watched := watchedHours{}
	days := map[ string ]bool{}
	visits := []seen{}
	for _ , record := range hours {
		local := record.Hour.In( options.Location )
		if record.WatchedSeconds > 0 {
			if report.Since.IsZero() { report.Since = record.Hour }
			length := record.WatchedSeconds / 3600
			report.WatchedHours += length
			report.Hours[ local.Hour() ].Watched += length
			report.Week[ local.Weekday() ][ local.Hour() ].Watched += length
			watched[ record.Hour.Unix() / 3600 ] += length
			days[ dayOf( local ) ] = true
		}
		for index := range record.Visits {
			visit := &record.Visits[ index ]
			if zone.VisitDistance( visit ) > options.WithinM { continue }
			visits = append( visits , seen{ visit , visit.At.In( options.Location ) } )
		}
	}
	sort.SliceStable( visits , func( i int , j int ) bool { return visits[ i ].visit.At.Before( visits[ j ].visit.At ) } )
	report.WatchedDays , report.Visits = len( days ) , len( visits )

	types , flights , registrations , aircraft := tally{} , tally{} , tally{} , map[ string ]bool{}
	altitudes := []float64{}
	for _ , each := range visits {
		visit := each.visit
		report.Hours[ each.local.Hour() ].Visits++
		report.Week[ each.local.Weekday() ][ each.local.Hour() ].Visits++
		if zone.VisitDistance( visit ) == 0 { report.Overhead++ }
		if visit.Military { report.Military++ }
		aircraft[ visit.Hex ] = true
		altitudes = append( altitudes , visit.AltitudeFt )
		report.Directions[ int( math.Round( visit.TrackDeg / 45 ) ) % 8 ]++
		types.add( visit.Type , visit )
		flights.add( visit.Flight , visit )
		registrations.add( visit.Registration , visit )
	}
	report.Aircraft = len( aircraft )
	if len( altitudes ) > 0 {
		sort.Float64s( altitudes )
		report.MedianAltitudeFt = at( altitudes , 0.5 )
	}
	report.Types , report.Flights , report.Registrations = types.most() , flights.most() , registrations.most()
	report.Regulars = regulars( visits , watched , report.Since , options )
	return
}

// at is the value that part of the way through a sorted list.
func at( sorted []float64 , part float64 ) ( value float64 ) {
	value = sorted[ int( math.Round( part * float64( len( sorted ) - 1 ) ) ) ]
	return
}

func dayOf( local time.Time ) ( day string ) {
	day = local.Format( "2006-01-02" )
	return
}

type tally map[ string ]*Count

func ( counts tally ) add( key string , visit *models.Visit ) {
	if key == "" { return }
	if counts[ key ] == nil { counts[ key ] = &Count{ Key: key } }
	counts[ key ].Count++
	counts[ key ].Example = visit
}

func ( counts tally ) most() ( list []Count ) {
	list = []Count{}
	for _ , count := range counts { list = append( list , *count ) }
	sort.Slice( list , func( i int , j int ) bool {
		a , b := list[ i ] , list[ j ]
		return a.Count > b.Count || ( a.Count == b.Count && a.Key < b.Key )
	} )
	if len( list ) > countsMost { list = list[ :countsMost ] }
	return
}
