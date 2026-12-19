package models

import (
	time "time"

	db "flyovernotifier/server/db"
	geo "flyovernotifier/server/geo"
)

// ReplayFix is where an aircraft was, or was expected to be, at a moment. The
// names are short because there are many.
type ReplayFix struct {
	geo.Point
	At time.Time `json:"t"`
	// AltitudeFt is nil when the aircraft reported none.
	AltitudeFt *float64 `json:"a,omitempty"`
}

// ReplayZone is the shape of a zone as it was when it alerted.
type ReplayZone struct {
	Shape   string      `json:"shape"`
	Center  geo.Point   `json:"center"`
	RadiusM float64     `json:"radius_m"`
	Points  []geo.Point `json:"points,omitempty"`
}

// ReplayRule is what a zone counted as a pass when it alerted.
type ReplayRule struct {
	Mode string `json:"mode"`
	// Kind is what the aircraft was taken to sound like, and HeardAboveDb how
	// loud that had to be at the zone's edge.
	Kind         string  `json:"kind"`
	HeardAboveDb float64 `json:"heard_above_db"`
	// ElevationFt is left at 0 for a zone that follows a person: it would say
	// something about where they were.
	ElevationFt   float64 `json:"elevation_ft"`
	MaxAltitudeFt float64 `json:"max_altitude_ft,omitempty"`
	// OverheadCounts is whether crossing the zone was enough for this aircraft,
	// and IgnoreHeight whether its height was left out of how loud it was.
	OverheadCounts bool `json:"overhead_counts,omitempty"`
	IgnoreHeight   bool `json:"ignore_height,omitempty"`
}

// AlertReplay is the flight behind one alert: the path that was predicted when
// it was sent, and the one that was flown, up to a little after the pass.
type AlertReplay struct {
	AlertID   string    `json:"alert_id"`
	UserID    uint64    `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	// Zone is nil for one that follows a person: where people are is never
	// written down (server/flyover/live.go).
	Zone      *ReplayZone `json:"zone,omitempty"`
	// Rule is nil on recordings from before it was kept.
	Rule      *ReplayRule `json:"rule,omitempty"`
	Predicted []ReplayFix `json:"predicted"`
	Flown     []ReplayFix `json:"flown"`
	// Done is false while it is still being recorded.
	Done bool `json:"done"`
}

// ReplayZoneOf is nil for a zone that follows.
func ReplayZoneOf( settings *ZoneSettings ) ( zone *ReplayZone ) {
	if settings.Shape == ShapeFollow { return }
	zone = &ReplayZone{ Shape: settings.Shape , Center: settings.Center , RadiusM: settings.RadiusM , Points: settings.Points }
	return
}

// Middle is a point to measure the zone from: a circle's center, or the
// average of a polygon's corners.
func ( zone *ReplayZone ) Middle() ( middle geo.Point ) {
	middle = zone.Center
	if len( zone.Points ) == 0 { return }
	middle = geo.Point{}
	for _ , point := range zone.Points {
		middle.Lat += point.Lat / float64( len( zone.Points ) )
		middle.Lon += point.Lon / float64( len( zone.Points ) )
	}
	return
}

func SaveAlertReplay( store *db.Store , replay *AlertReplay ) ( err error ) {
	err = store.Put( db.BucketAlertReplays , []byte( replay.AlertID ) , replay )
	return
}

// GetAlertReplay answers db.ErrNotFound for an alert without one.
func GetAlertReplay( store *db.Store , alert_id string ) ( replay *AlertReplay , err error ) {
	found := &AlertReplay{}
	if err = store.Get( db.BucketAlertReplays , []byte( alert_id ) , found ); err != nil { return }
	replay = found
	return
}

// GetFlyoverAlert is one of a person's own alerts, or db.ErrNotFound.
func GetFlyoverAlert( store *db.Store , user_id uint64 , alert_id string ) ( alert *FlyoverAlert , err error ) {
	found := &FlyoverAlert{}
	if err = store.Get( db.BucketFlyoverAlerts , []byte( alert_id ) , found ); err != nil { return }
	if found.UserID != user_id {
		err = db.ErrNotFound
		return
	}
	alert = found
	return
}
