package models

import (
	errors "errors"
	sort "sort"
	strings "strings"
	time "time"

	db "flyovernotifier/server/db"
	encryption "flyovernotifier/server/encryption"
)

// FlyoverAlert is one aircraft one person was warned about, as it was
// predicted at that moment.
type FlyoverAlert struct {
	ID           string    `json:"id"`
	UserID       uint64    `json:"user_id"`
	ZoneID       string    `json:"zone_id"`
	ZoneName     string    `json:"zone_name"`
	Hex          string    `json:"hex"`
	Name         string    `json:"name"`
	Registration string    `json:"registration"`
	Type         string    `json:"type"`
	Description  string    `json:"description"`
	// Category is the emitter category, empty on alerts from before it was kept.
	Category     string    `json:"category,omitempty"`
	Military     bool      `json:"military"`
	CreatedAt    time.Time `json:"created_at"`
	// PassAt is when it was expected to be nearest.
	PassAt     time.Time `json:"pass_at"`
	DistanceM  float64   `json:"distance_m"`
	AltitudeFt float64   `json:"altitude_ft"`
	FromDeg    float64   `json:"from_deg"`
	LoudestDb  float64   `json:"loudest_db"`
	Overhead   bool      `json:"overhead"`
	// Quiet is an alert that fell in the zone's quiet hours: kept, not sent.
	Quiet bool `json:"quiet"`
	// Recorded is whether its flight was followed: see AlertReplay. Alerts from
	// before that was done have none.
	Recorded bool `json:"recorded,omitempty"`
	// PlaneAlertID and PlaneAlertName are the plane alert it came from, empty
	// for one a zone sent. The zone is then the one it was nearest to, and
	// DistanceM and AltitudeFt are as it was at that moment, not at PassAt.
	PlaneAlertID   string `json:"plane_alert_id,omitempty"`
	PlaneAlertName string `json:"plane_alert_name,omitempty"`
	// Event is which of AirportEvents it is about, empty for a plane alert that
	// is not about an airport. ZoneName is then the airport and ZoneID empty.
	// LandsAt is when it should land there, zero when not known.
	Event   string    `json:"event,omitempty"`
	LandsAt time.Time `json:"lands_at,omitzero"`
}

// SaveFlyoverAlert gives the alert its id and stores it.
func SaveFlyoverAlert( store *db.Store , alert *FlyoverAlert ) ( err error ) {
	alert.ID = encryption.GenerateURLToken( 12 )
	err = store.Put( db.BucketFlyoverAlerts , []byte( alert.ID ) , alert )
	return
}

// ListFlyoverAlerts is one person's alerts, or everyone's with 0, newest first.
func ListFlyoverAlerts( store *db.Store , user_id uint64 ) ( alerts []*FlyoverAlert , err error ) {
	alerts = []*FlyoverAlert{}
	err = store.ForEach( db.BucketFlyoverAlerts , func() any { return &FlyoverAlert{} } , func( _ []byte , item any ) bool {
		if alert := item.( *FlyoverAlert ); user_id == 0 || alert.UserID == user_id { alerts = append( alerts , alert ) }
		return true
	} )
	sort.Slice( alerts , func( i int , j int ) bool { return alerts[ i ].CreatedAt.After( alerts[ j ].CreatedAt ) } )
	return
}

// Units a person reads distances and heights in.
const (
	UnitsUS     = "us"
	UnitsMetric = "metric"
)

// IPBKeyMax is the longest iPB user key accepted.
const IPBKeyMax = 200

var ErrIPBKey = errors.New( "an iPB key is at most 200 characters, with no spaces" )

// FlyoverPrefs is what a person sets once for all their zones. The iPB user
// key is sealed on its own: with the owner's app token it is all a send needs.
type FlyoverPrefs struct {
	UserID uint64 `json:"user_id"`
	Units  string `json:"units"`
	IPBKey string `json:"ipb_key,omitempty"`
	// PushoverKey is who Pushover sends to. PushoverToken is the person's own
	// app token, used in place of the owner's. Both are sealed, as above.
	PushoverKey   string `json:"pushover_key,omitempty"`
	PushoverToken string `json:"pushover_token,omitempty"`
	// SourcesOff is the aircraft sources this person does not want. Those not
	// named are wanted, and so is one added later.
	SourcesOff []string `json:"sources_off,omitempty"`
	// OwnSourcesOnly also hides positions from those sources that were asked
	// for someone else on the server.
	OwnSourcesOnly bool `json:"own_sources_only,omitempty"`
	// PlaceProvider is who finds the places they search for (server/places),
	// "" for whichever is the default.
	PlaceProvider string `json:"place_provider,omitempty"`
}

// GetFlyoverPrefs is a person's choices, or the defaults.
func GetFlyoverPrefs( store *db.Store , user_id uint64 ) ( prefs *FlyoverPrefs , err error ) {
	prefs = &FlyoverPrefs{ UserID: user_id , Units: UnitsUS }
	err = store.Get( db.BucketFlyoverPrefs , encryption.Uint64ToBytes( user_id ) , prefs )
	if errors.Is( err , db.ErrNotFound ) { err = nil }
	return
}

// OpenIPBKey is the person's iPB user key, "" when they have not set one.
func ( prefs *FlyoverPrefs ) OpenIPBKey( store *db.Store ) ( key string , err error ) {
	key , err = openFlyover( store , prefs.IPBKey )
	return
}

// OpenPushover is the person's Pushover user key and own app token, each ""
// when they have not set it.
func ( prefs *FlyoverPrefs ) OpenPushover( store *db.Store ) ( key string , token string , err error ) {
	if key , err = openFlyover( store , prefs.PushoverKey ); err != nil { return }
	token , err = openFlyover( store , prefs.PushoverToken )
	return
}

// changePrefs reads and writes in one transaction.
func changePrefs( store *db.Store , user_id uint64 , mutate func( prefs *FlyoverPrefs ) ) ( err error ) {
	id := encryption.Uint64ToBytes( user_id )
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		prefs := &FlyoverPrefs{ UserID: user_id , Units: UnitsUS }
		tx_err = tx.Get( db.BucketFlyoverPrefs , id , prefs )
		if tx_err != nil && errors.Is( tx_err , db.ErrNotFound ) == false { return }
		mutate( prefs )
		tx_err = tx.Put( db.BucketFlyoverPrefs , id , prefs )
		return
	} )
	return
}

func SetUnits( store *db.Store , user_id uint64 , units string ) ( err error ) {
	err = changePrefs( store , user_id , func( prefs *FlyoverPrefs ) { prefs.Units = units } )
	return
}

// SetSourceChoice stores which aircraft sources a person does not want, and
// whether they see only the ones they do.
func SetSourceChoice( store *db.Store , user_id uint64 , off []string , own_only bool ) ( err error ) {
	err = changePrefs( store , user_id , func( prefs *FlyoverPrefs ) { prefs.SourcesOff , prefs.OwnSourcesOnly = off , own_only } )
	return
}

// SetIPBKey stores the person's iPB user key; "" removes it.
func SetIPBKey( store *db.Store , user_id uint64 , key string ) ( err error ) {
	key = strings.TrimSpace( key )
	if len( key ) > IPBKeyMax || strings.ContainsAny( key , " \t\r\n" ) {
		err = ErrIPBKey
		return
	}
	sealed , err := sealFlyover( store , key )
	if err != nil { return }
	err = changePrefs( store , user_id , func( prefs *FlyoverPrefs ) { prefs.IPBKey = sealed } )
	return
}

// SetPushover stores the person's Pushover user key and own app token; ""
// removes one.
func SetPushover( store *db.Store , user_id uint64 , key string , token string ) ( err error ) {
	sealed_key , err := sealFlyover( store , key )
	if err != nil { return }
	sealed_token , err := sealFlyover( store , token )
	if err != nil { return }
	err = changePrefs( store , user_id , func( prefs *FlyoverPrefs ) { prefs.PushoverKey , prefs.PushoverToken = sealed_key , sealed_token } )
	return
}

// PurgeFlyover removes alerts older than keep, zones past their undo window, and
// everything left behind by an account that is gone.
func PurgeFlyover( store *db.Store , keep time.Duration ) ( removed int , err error ) {
	users , err := ListUsers( store )
	if err != nil { return }
	here := map[ uint64 ]bool{}
	for _ , user := range users { here[ user.ID ] = true }
	oldest := time.Now().Add( -keep )
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		removed = 0
		kept := map[ string ]bool{}
		for _ , each := range []struct {
			bucket string
			fresh  func() any
			gone   func( item any ) bool
		}{
			{ db.BucketZones , func() any { return &Zone{} } , func( item any ) bool {
				zone := item.( *Zone )
				return here[ zone.UserID ] == false || zone.deletedLongAgo()
			} },
			{ db.BucketPlaneAlerts , func() any { return &PlaneAlert{} } , func( item any ) bool {
				alert := item.( *PlaneAlert )
				return here[ alert.UserID ] == false || alert.deletedLongAgo()
			} },
			{ db.BucketSavedMaps , func() any { return &SavedMap{} } , func( item any ) bool {
				saved := item.( *SavedMap )
				kept[ saved.ID ] = here[ saved.UserID ] && saved.deletedLongAgo() == false
				return kept[ saved.ID ] == false
			} },
			// After the maps, whose links they are.
			{ db.BucketMapLinks , func() any { return &MapLink{} } , func( item any ) bool { return kept[ item.( *MapLink ).MapID ] == false } },
			{ db.BucketPlaceSearches , func() any { return &placeSearches{} } , func( item any ) bool { return here[ item.( *placeSearches ).UserID ] == false } },
			{ db.BucketFlyoverAlerts , func() any { return &FlyoverAlert{} } , func( item any ) bool {
				alert := item.( *FlyoverAlert )
				return here[ alert.UserID ] == false || alert.CreatedAt.Before( oldest )
			} },
			{ db.BucketAlertReplays , func() any { return &AlertReplay{} } , func( item any ) bool {
				replay := item.( *AlertReplay )
				return here[ replay.UserID ] == false || replay.CreatedAt.Before( oldest )
			} },
			{ db.BucketFlyoverPrefs , func() any { return &FlyoverPrefs{} } , func( item any ) bool { return here[ item.( *FlyoverPrefs ).UserID ] == false } },
			{ db.BucketSources , func() any { return &SourceRecord{} } , func( item any ) bool {
				record := item.( *SourceRecord )
				return record.UserID != 0 && here[ record.UserID ] == false
			} },
			{ db.BucketPushSubscriptions , func() any { return &PushSubscription{} } , func( item any ) bool { return here[ item.( *PushSubscription ).UserID ] == false } },
		} {
			count , delete_err := tx.DeleteWhere( each.bucket , each.fresh , func( _ []byte , item any ) bool { return each.gone( item ) } )
			if delete_err != nil {
				tx_err = delete_err
				return
			}
			removed += count
		}
		searches , tx_err := dropExpiredSearchesTx( tx , time.Now() )
		removed += searches
		return
	} )
	return
}
