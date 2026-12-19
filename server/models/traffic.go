package models

import (
	sha256 "crypto/sha256"
	hex "encoding/hex"
	json "encoding/json"
	errors "errors"
	math "math"
	strings "strings"
	time "time"

	db "flyovernotifier/server/db"
)

// What flies near each zone, for the Analysis screen (server/analysis). One
// record is one hour at one zone: the aircraft that came past, and for how
// long anyone was looking, so that an hour nobody watched is not taken for a
// quiet one.
//
// The key is the zone, where it was, and the hour. A zone that is moved starts
// over, and one moved back finds what it had.

// TrafficNearM is how far from a zone's edge an aircraft is still kept.
const TrafficNearM = 16100

// trafficHourLayout sorts as text in the order of time.
const trafficHourLayout = "2006010215"

// Visit is one aircraft coming past a zone, at its closest. The names are
// short because there are many.
type Visit struct {
	Hex          string    `json:"h"`
	Flight       string    `json:"f,omitempty"`
	Registration string    `json:"r,omitempty"`
	Type         string    `json:"t,omitempty"`
	Description  string    `json:"d,omitempty"`
	Category     string    `json:"c,omitempty"`
	Military     bool      `json:"m,omitempty"`
	At           time.Time `json:"at"`
	// AwayM is to the middle of a circle, so that resizing one keeps what it
	// learned, and to the edge of a polygon. See ZoneSettings.VisitDistance.
	AwayM      float64 `json:"w"`
	AltitudeFt float64 `json:"a"`
	TrackDeg   float64 `json:"k"`
}

// Name is the callsign, else the registration, else the 24-bit address.
func ( visit *Visit ) Name() ( name string ) {
	switch {
	case visit.Flight != "":
		name = visit.Flight
	case visit.Registration != "":
		name = visit.Registration
	default:
		name = strings.ToUpper( visit.Hex )
	}
	return
}

// TrafficHour is one record. Hour is UTC.
type TrafficHour struct {
	ZoneID         string    `json:"zone_id"`
	Place          string    `json:"place"`
	Hour           time.Time `json:"hour"`
	WatchedSeconds float64   `json:"watched_seconds"`
	Visits         []Visit   `json:"visits"`
}

func trafficPrefix( zone_id string , place string ) ( prefix string ) {
	prefix = zone_id + "/" + place + "/"
	return
}

func ( hour *TrafficHour ) key() ( key []byte ) {
	key = []byte( trafficPrefix( hour.ZoneID , hour.Place ) + hour.Hour.UTC().Format( trafficHourLayout ) )
	return
}

// TrafficPlace stands for where the zone is, empty for one that moves about.
func ( settings *ZoneSettings ) TrafficPlace() ( place string ) {
	var raw []byte
	switch settings.Shape {
	case ShapeCircle:
		raw , _ = json.Marshal( settings.Center )
	case ShapePolygon:
		raw , _ = json.Marshal( settings.Points )
	default:
		return
	}
	sum := sha256.Sum256( raw )
	place = hex.EncodeToString( sum[ :6 ] )
	return
}

// VisitDistance is how far from the zone's edge a visit came, 0 for over it.
func ( settings *ZoneSettings ) VisitDistance( visit *Visit ) ( meters float64 ) {
	meters = visit.AwayM
	if settings.Shape == ShapeCircle { meters = math.Max( 0 , meters - settings.RadiusM ) }
	return
}

// sameVisit is how close together two visits by one aircraft are one: a
// restart in the middle of a visit writes it twice.
const sameVisit = 10 * time.Minute

func ( hour *TrafficHour ) add( visit Visit ) {
	for index := range hour.Visits {
		known := &hour.Visits[ index ]
		if known.Hex != visit.Hex || visit.At.Sub( known.At ).Abs() > sameVisit { continue }
		if visit.AwayM < known.AwayM { *known = visit }
		return
	}
	hour.Visits = append( hour.Visits , visit )
}

// SaveTraffic adds to what each hour already holds.
func SaveTraffic( store *db.Store , hours []*TrafficHour ) ( err error ) {
	if len( hours ) == 0 { return }
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		for _ , fresh := range hours {
			kept := &TrafficHour{ ZoneID: fresh.ZoneID , Place: fresh.Place , Hour: fresh.Hour }
			if tx_err = tx.Get( db.BucketZoneTraffic , fresh.key() , kept ); tx_err != nil && errors.Is( tx_err , db.ErrNotFound ) == false { return }
			kept.WatchedSeconds = math.Min( 3600 , kept.WatchedSeconds + fresh.WatchedSeconds )
			for _ , visit := range fresh.Visits { kept.add( visit ) }
			if tx_err = tx.Put( db.BucketZoneTraffic , fresh.key() , kept ); tx_err != nil { return }
		}
		return
	} )
	return
}

// ListTraffic is what is known about a zone where it is now, oldest first.
func ListTraffic( store *db.Store , zone *Zone , since time.Time ) ( hours []*TrafficHour , err error ) {
	place := zone.TrafficPlace()
	if place == "" { return }
	prefix := trafficPrefix( zone.ID , place )
	err = store.ForEachFrom( db.BucketZoneTraffic , []byte( prefix ) , []byte( prefix + since.UTC().Format( trafficHourLayout ) ) , func() any { return &TrafficHour{} } , func( _ []byte , item any ) bool {
		hours = append( hours , item.( *TrafficHour ) )
		return true
	} )
	return
}

// PurgeTraffic removes hours older than keep, and those of zones that are
// gone for good. Run it after PurgeFlyover, which is what removes the zones.
func PurgeTraffic( store *db.Store , keep time.Duration ) ( removed int , err error ) {
	oldest := time.Now().Add( -keep ).UTC().Format( trafficHourLayout )
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		here := map[ string ]bool{}
		tx_err = tx.ForEach( db.BucketZones , func() any { return &Zone{} } , func( _ []byte , item any ) bool {
			here[ item.( *Zone ).ID ] = true
			return true
		} )
		if tx_err != nil { return }
		removed , tx_err = tx.DeleteKeys( db.BucketZoneTraffic , func( key []byte ) bool {
			parts := strings.Split( string( key ) , "/" )
			return len( parts ) != 3 || here[ parts[ 0 ] ] == false || parts[ 2 ] < oldest
		} )
		return
	} )
	return
}
