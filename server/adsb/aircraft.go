// Package adsb asks the ADS-B services for the aircraft around the places
// people watch, and keeps the latest position of each one.
//
//   - aircraft.go is one aircraft and reading a service's answer;
//   - medical.go is which aircraft are air ambulances;
//   - sources.go is the services: how each is asked, and how often;
//   - areas.go turns the places into as few questions as possible;
//   - feed.go does the asking and holds the result;
//   - departure.go asks where one aircraft's flight began, and its track since;
//   - trail.go joins that to the positions the feed has heard;
//   - locate.go finds aircraft by address, wherever they are.
//
// Every service here answers in the readsb / ADSBExchange v2 shape, so there
// is one parser.
package adsb

import (
	json "encoding/json"
	errors "errors"
	io "io"
	math "math"
	strings "strings"
	time "time"
)

// maxAnswerBytes bounds one answer: 250 NM around the busiest airspace is
// about 1 MB.
const maxAnswerBytes = 16 * 1024 * 1024

// militaryFlag is bit 0 of dbFlags.
const militaryFlag = 1

var ErrBadAnswer = errors.New( "the answer was not an aircraft list" )

// Aircraft is one aircraft at one moment. Altitudes are feet above sea level,
// speeds knots, tracks degrees clockwise from true north.
type Aircraft struct {
	Hex          string
	Flight       string
	Registration string
	// Type is the ICAO type designator ("C17"), Description the long name
	// where the service gives one, Category the emitter category ("A5").
	Type        string
	Description string
	Category    string
	Military    bool
	// Owner is who it is registered to, where the service says, and Medical
	// whether that, its callsign or its registration makes it an air ambulance.
	// HiddenOwner is whether the owner only holds it for somebody (medical.go).
	Owner       string
	Medical     bool
	HiddenOwner bool
	Lat         float64
	Lon         float64
	AltitudeFt  float64
	// HasAltitude is false when the aircraft reported none.
	HasAltitude bool
	OnGround    bool
	SpeedKt     float64
	TrackDeg    float64
	// HasVector is whether both speed and track are known: without them
	// there is nothing to predict from.
	HasVector bool
	RateFpm   float64
	// TurnDps is how fast the track is changing, degrees a second, worked
	// out by the feed from successive reports.
	TurnDps float64
	// SeenAt is when the position was true, by this server's clock.
	SeenAt time.Time
	// Source is which service the position came from.
	Source string
}

// Name is what to call it: the callsign, else the registration, else the
// 24-bit address.
func ( aircraft *Aircraft ) Name() ( name string ) {
	switch {
	case aircraft.Flight != "":
		name = aircraft.Flight
	case aircraft.Registration != "":
		name = aircraft.Registration
	default:
		name = strings.ToUpper( aircraft.Hex )
	}
	return
}

// altitude reads a field that is a number, or the word "ground".
type altitude struct {
	feet   float64
	known  bool
	ground bool
}

func ( value *altitude ) UnmarshalJSON( raw []byte ) ( err error ) {
	if len( raw ) > 0 && raw[ 0 ] == '"' {
		value.ground = strings.Contains( string( raw ) , "ground" )
		return
	}
	if string( raw ) == "null" { return }
	if err = json.Unmarshal( raw , &value.feet ); err != nil { return }
	value.known = true
	return
}

type reported struct {
	Hex          string   `json:"hex"`
	Flight       string   `json:"flight"`
	Registration string   `json:"r"`
	Type         string   `json:"t"`
	Description  string   `json:"desc"`
	Category     string   `json:"category"`
	Owner        string   `json:"ownOp"`
	Flags        int      `json:"dbFlags"`
	BaroAltitude altitude `json:"alt_baro"`
	GeomAltitude altitude `json:"alt_geom"`
	Speed        *float64 `json:"gs"`
	Track        *float64 `json:"track"`
	BaroRate     *float64 `json:"baro_rate"`
	GeomRate     *float64 `json:"geom_rate"`
	Lat          *float64 `json:"lat"`
	Lon          *float64 `json:"lon"`
	SeenPosition *float64 `json:"seen_pos"`
}

// Parse reads an answer received at received. Aircraft without a position are
// left out, and one odd entry does not lose the rest.
func Parse( body io.Reader , source string , received time.Time ) ( list []*Aircraft , err error ) {
	answer := struct {
		AC       *[]json.RawMessage `json:"ac"`
		Aircraft *[]json.RawMessage `json:"aircraft"`
	}{}
	if json.NewDecoder( io.LimitReader( body , maxAnswerBytes ) ).Decode( &answer ) != nil {
		err = ErrBadAnswer
		return
	}
	rows := answer.AC
	if rows == nil { rows = answer.Aircraft }
	if rows == nil {
		err = ErrBadAnswer
		return
	}
	list = []*Aircraft{}
	for _ , raw := range *rows {
		row := reported{}
		if json.Unmarshal( raw , &row ) != nil { continue }
		if aircraft := row.aircraft( source , received ); aircraft != nil { list = append( list , aircraft ) }
	}
	return
}

func ( row *reported ) aircraft( source string , received time.Time ) ( aircraft *Aircraft ) {
	if row.Hex == "" || row.Lat == nil || row.Lon == nil { return }
	if math.Abs( *row.Lat ) > 90 || math.Abs( *row.Lon ) > 180 { return }
	aircraft = &Aircraft{
		Hex:          strings.ToLower( strings.TrimSpace( row.Hex ) ),
		Flight:       strings.TrimSpace( row.Flight ),
		Registration: strings.TrimSpace( row.Registration ),
		Type:         strings.ToUpper( strings.TrimSpace( row.Type ) ),
		Description:  strings.TrimSpace( row.Description ),
		Category:     strings.ToUpper( row.Category ),
		Military:     row.Flags & militaryFlag != 0,
		Owner:        strings.TrimSpace( row.Owner ),
		Lat:          *row.Lat,
		Lon:          *row.Lon,
		OnGround:     row.BaroAltitude.ground,
		SeenAt:       received,
		Source:       source,
	}
	aircraft.Medical , aircraft.HiddenOwner = aircraft.medical() , aircraft.hiddenOwner()
	// Height above the sea as GPS sees it is nearer the truth at low level
	// than pressure altitude, which moves with the weather.
	switch {
	case row.GeomAltitude.known:
		aircraft.AltitudeFt , aircraft.HasAltitude = row.GeomAltitude.feet , true
	case row.BaroAltitude.known:
		aircraft.AltitudeFt , aircraft.HasAltitude = row.BaroAltitude.feet , true
	}
	if row.Speed != nil && row.Track != nil {
		aircraft.SpeedKt , aircraft.TrackDeg , aircraft.HasVector = *row.Speed , *row.Track , true
	}
	switch {
	case row.BaroRate != nil:
		aircraft.RateFpm = *row.BaroRate
	case row.GeomRate != nil:
		aircraft.RateFpm = *row.GeomRate
	}
	if row.SeenPosition != nil && *row.SeenPosition > 0 {
		aircraft.SeenAt = received.Add( -time.Duration( *row.SeenPosition * float64( time.Second ) ) )
	}
	return
}
