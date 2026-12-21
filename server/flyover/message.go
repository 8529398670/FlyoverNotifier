package flyover

import (
	fmt "fmt"
	math "math"
	url "net/url"
	strconv "strconv"
	strings "strings"
	time "time"
	unicode "unicode"

	flights "flyovernotifier/server/flights"
	geo "flyovernotifier/server/geo"
	models "flyovernotifier/server/models"
)

const metersPerMile = 1609.344

// Words looks up a string of language.yaml.
type Words func( key string ) string

var compass = []string{ "n" , "ne" , "e" , "se" , "s" , "sw" , "w" , "nw" }

// Link is the page an alert opens: the map at its aircraft, or the replay of
// the alert once the aircraft is out of reach (static/js/flyover_map.js).
func Link( alert *models.FlyoverAlert ) ( path string ) {
	path = "/map?" + url.Values{ "aircraft": { alert.Hex } , "alert": { alert.ID } }.Encode()
	return
}

// MessageUntil is when an alert is no longer worth delivering: once the
// aircraft has passed, or for a chosen one a while after it came near.
func MessageUntil( alert *models.FlyoverAlert ) ( until time.Time ) {
	until = alert.PassAt
	if least := alert.CreatedAt.Add( 10 * time.Minute ); alert.PlaneAlertID != "" && until.Before( least ) { until = least }
	return
}

// Tag is the same for alerts that replace one another on a device.
func Tag( alert *models.FlyoverAlert ) ( tag string ) {
	from := alert.ZoneID
	if alert.PlaneAlertID != "" { from = alert.PlaneAlertID }
	tag = from + "-" + alert.Hex
	return
}

// Text is an alert's title and body, in the person's units. takeoff is where
// and when the aircraft took off, as far as that is known.
func Text( words Words , alert *models.FlyoverAlert , takeoff flights.Takeoff , units string , now time.Time ) ( title string , body string ) {
	registration := alert.Registration
	if registration == "" { registration = alert.Name }
	title_key := "alerts.title"
	if alert.Military { title_key = "alerts.title_military" }
	title = strings.NewReplacer( "{type}" , typeText( words , alert ) , "{registration}" , registration ).Replace( words( title_key ) )

	where , from := "alerts.line_aside" , "alerts.line_from"
	if alert.Overhead { where = "alerts.line_overhead" }
	if alert.PlaneAlertID != "" {
		where , from = "alerts.line_plane_aside" , "alerts.line_plane_where"
		if alert.Overhead { where = "alerts.line_plane_overhead" }
	}
	switch alert.Event {
	case models.EventLanding , models.EventTakeoff , models.EventInbound:
		where , from = "alerts.line_event_" + alert.Event , "alerts.line_airport_where"
		if alert.Overhead { from = "alerts.line_airport_over" }
		if alert.Event == models.EventInbound && alert.LandsAt.After( now ) { where += "_at" }
	}
	direction := compass[ int( math.Round( geo.Normalize( alert.FromDeg ) / 45 ) ) % len( compass ) ]
	fill := strings.NewReplacer(
		"{when}" , whenText( words , alert.PassAt.Sub( now ) ) ,
		"{zone}" , alert.ZoneName ,
		"{direction}" , words( "alerts.from_" + direction ) ,
		"{altitude}" , height( alert.AltitudeFt , units ) ,
		"{distance}" , distance( alert.DistanceM , units ) ,
		"{callsign}" , alert.Name ,
		"{alert}" , alert.PlaneAlertName ,
		"{left}" , lengthText( words , alert.LandsAt.Sub( now ) ) ,
	)
	lines := []string{ fill.Replace( words( where ) ) , fill.Replace( words( from ) ) }
	// Where it took off is what a takeoff is about.
	if alert.Event != models.EventTakeoff { lines = append( lines , takeoffText( words , takeoff , now ) ) }
	// The name is the callsign, or something the title already says.
	bare := func( text string ) string { return strings.ReplaceAll( text , "-" , "" ) }
	if bare( alert.Name ) != bare( registration ) && strings.EqualFold( alert.Name , alert.Hex ) == false { lines = append( lines , fill.Replace( words( "alerts.line_flight" ) ) ) }
	if alert.PlaneAlertID != "" { lines = append( lines , fill.Replace( words( "alerts.line_plane_alert" ) ) ) }
	body = strings.Join( lines , "\n" )
	return
}

func whenText( words Words , left time.Duration ) ( when string ) {
	when = words( "alerts.in_now" )
	switch {
	case left >= 90 * time.Second:
		when = strings.ReplaceAll( words( "alerts.in_minutes" ) , "{count}" , strconv.Itoa( int( math.Round( left.Minutes() ) ) ) )
	case left >= 20 * time.Second:
		when = strings.ReplaceAll( words( "alerts.in_seconds" ) , "{count}" , strconv.Itoa( int( math.Round( left.Seconds() / 10 ) ) * 10 ) )
	}
	return
}

// lengthText is a length of time in hours and minutes, leaving out whichever is
// none, and at least a minute.
func lengthText( words Words , length time.Duration ) ( text string ) {
	minutes := max( 1 , int( math.Round( length.Minutes() ) ) )
	parts := []string{}
	add := func( count int , key string ) {
		switch {
		case count == 1:
			parts = append( parts , words( key ) )
		case count > 1:
			parts = append( parts , strings.ReplaceAll( words( key + "s" ) , "{count}" , strconv.Itoa( count ) ) )
		}
	}
	add( minutes / 60 , "alerts.takeoff_hour" )
	add( minutes % 60 , "alerts.takeoff_minute" )
	text = strings.Join( parts , ", " )
	return
}

// takeoffText leaves out what is not known of where and when.
func takeoffText( words Words , takeoff flights.Takeoff , now time.Time ) ( line string ) {
	key , code , place := "alerts.line_takeoff" , "" , ""
	// "St Louis" is in "St. Louis Lambert".
	plain := func( text string ) string { return strings.ToLower( strings.ReplaceAll( text , "." , "" ) ) }
	if takeoff.At.IsZero() { key += "_undated" }
	if origin := takeoff.Airport; origin == nil {
		key += "_unknown"
	} else {
		code , place = origin.IATA , origin.Name
		if code == "" { code = origin.Code }
		if origin.City != "" && strings.Contains( plain( place ) , plain( origin.City ) ) == false { place = origin.City + ", " + place }
	}
	ago := lengthText( words , now.Sub( takeoff.At ) )
	if takeoff.Estimated { ago = strings.ReplaceAll( words( "alerts.takeoff_about" ) , "{ago}" , ago ) }
	line = strings.NewReplacer( "{ago}" , ago , "{place}" , place , "{code}" , code ).Replace( words( key ) )
	return
}

// typeText is the aircraft's full type name, or its class and type code where
// no source gave the name, in title case.
func typeText( words Words , alert *models.FlyoverAlert ) ( text string ) {
	if alert.Description != "" {
		text = titleCase( alert.Description )
		return
	}
	icon := AlertIcon( alert )
	class := words( "aircraft_icons." + icon )
	switch {
	case icon != IconUnknown:
		text = titleCase( class )
		// The title says so already.
		if alert.Military { text = strings.TrimPrefix( text , titleCase( words( "map.military" ) ) + " " ) }
	case alert.Type == "":
		text = titleCase( words( "alerts.type_unknown" ) )
	}
	text = strings.TrimSpace( text + " " + alert.Type )
	return
}

// smallWords stay small inside a title.
const smallWords = " a an and of or the "

// titleCase starts every word with a capital, and writes the ones the sources
// shout, such as BOMBARDIER, like any other. Codes such as CRJ-900 and short
// names such as ATR stay as they are.
func titleCase( text string ) ( result string ) {
	words := strings.Fields( text )
	for index , word := range words {
		if index > 0 && strings.Contains( smallWords , " " + word + " " ) { continue }
		parts := strings.Split( word , "-" )
		for each , part := range parts { parts[ each ] = titleWord( part ) }
		words[ index ] = strings.Join( parts , "-" )
	}
	result = strings.Join( words , " " )
	return
}

func titleWord( word string ) ( result string ) {
	letters := []rune( word )
	count , shouted := 0 , true
	for _ , letter := range letters {
		if unicode.IsDigit( letter ) { shouted = false }
		if unicode.IsLetter( letter ) {
			count++
			if unicode.IsUpper( letter ) == false { shouted = false }
		}
	}
	if shouted && count > 3 {
		letters = []rune( strings.ToLower( word ) )
		if strings.HasPrefix( word , "MCD" ) { letters[ 2 ] = 'D' }
	}
	for index , letter := range letters {
		if unicode.IsDigit( letter ) { break }
		if unicode.IsLetter( letter ) {
			letters[ index ] = unicode.ToUpper( letter )
			break
		}
	}
	result = string( letters )
	return
}

func height( feet float64 , units string ) ( text string ) {
	if units == models.UnitsMetric {
		text = thousands( math.Round( feet * geo.MetersPerFt / 50 ) * 50 ) + " m"
		return
	}
	text = thousands( math.Round( feet / 100 ) * 100 ) + " ft"
	return
}

func distance( meters float64 , units string ) ( text string ) {
	if units == models.UnitsMetric {
		text = fmt.Sprintf( "%.1f km" , meters / 1000 )
		return
	}
	text = fmt.Sprintf( "%.1f mi" , meters / metersPerMile )
	return
}

func thousands( value float64 ) ( text string ) {
	text = strconv.Itoa( int( value ) )
	for index := len( text ) - 3; index > 0 && text[ index - 1 ] != '-'; index -= 3 { text = text[ :index ] + "," + text[ index: ] }
	return
}
