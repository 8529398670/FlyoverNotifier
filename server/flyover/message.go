package flyover

import (
	fmt "fmt"
	math "math"
	url "net/url"
	strconv "strconv"
	strings "strings"
	time "time"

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

// Text is an alert's title and body, in the person's units.
func Text( words Words , alert *models.FlyoverAlert , units string , now time.Time ) ( title string , body string ) {
	kind := alert.Type
	if alert.Description != "" { kind = alert.Description }
	what := alert.Name
	if kind != "" { what += " (" + kind + ")" }
	if alert.Military { what = words( "alerts.military_prefix" ) + " " + what }
	if alert.PlaneAlertID != "" {
		title , body = planeText( words , alert , what , units )
		return
	}
	left := alert.PassAt.Sub( now )
	when := words( "alerts.in_now" )
	switch {
	case left >= 90 * time.Second:
		when = strings.ReplaceAll( words( "alerts.in_minutes" ) , "{count}" , strconv.Itoa( int( math.Round( left.Minutes() ) ) ) )
	case left >= 20 * time.Second:
		when = strings.ReplaceAll( words( "alerts.in_seconds" ) , "{count}" , strconv.Itoa( int( math.Round( left.Seconds() / 10 ) ) * 10 ) )
	}
	title = strings.NewReplacer( "{aircraft}" , what , "{when}" , when ).Replace( words( "alerts.title" ) )

	template := words( "alerts.body_aside" )
	if alert.Overhead { template = words( "alerts.body_overhead" ) }
	body = fill( words , alert , units , template )
	return
}

// planeText is the same for an alert about a chosen aircraft, which says where
// it is and not where it will be.
func planeText( words Words , alert *models.FlyoverAlert , what string , units string ) ( title string , body string ) {
	title = strings.NewReplacer( "{aircraft}" , what , "{distance}" , distance( alert.DistanceM , units ) , "{zone}" , alert.ZoneName ).Replace( words( "alerts.plane_title" ) )
	template := words( "alerts.plane_body" )
	if alert.Overhead {
		title = strings.NewReplacer( "{aircraft}" , what , "{zone}" , alert.ZoneName ).Replace( words( "alerts.plane_title_over" ) )
	}
	body = strings.ReplaceAll( fill( words , alert , units , template ) , "{alert}" , alert.PlaneAlertName )
	return
}

func fill( words Words , alert *models.FlyoverAlert , units string , template string ) ( text string ) {
	from := compass[ int( math.Round( geo.Normalize( alert.FromDeg ) / 45 ) ) % len( compass ) ]
	text = strings.NewReplacer(
		"{zone}" , alert.ZoneName ,
		"{direction}" , words( "alerts.from_" + from ) ,
		"{altitude}" , height( alert.AltitudeFt , units ) ,
		"{distance}" , distance( alert.DistanceM , units ) ,
	).Replace( template )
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
