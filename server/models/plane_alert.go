package models

import (
	errors "errors"
	regexp "regexp"
	slices "slices"
	sort "sort"
	strings "strings"
	time "time"
	utf8 "unicode/utf8"

	db "flyovernotifier/server/db"
	encryption "flyovernotifier/server/encryption"
)

const (
	MaxPlaneAlertsPerUser = 50
	PlaneAlertNameMax     = 80
	// PlanePatternsMax is how many entries one field can have.
	PlanePatternsMax = 20
	// The distance is from the edge of a zone: up to 250 miles.
	PlaneAlertNearM = 1609.344
	PlaneAlertFarM  = 250 * 1609.344
	// PlaneAlertSettle is how long after a plane alert was made or changed the
	// aircraft already there are only noted. It alerts about those that come.
	PlaneAlertSettle = time.Minute
)

var (
	ErrPlaneAlertLimit   = errors.New( "you already have the most plane alerts allowed" )
	ErrPlaneAlertName    = errors.New( "a name is at most 80 characters" )
	ErrPlaneAlertEmpty   = errors.New( "say which aircraft: a callsign, a type, a class, a registration, or military only" )
	ErrPlaneAlertPattern = errors.New( "each entry is up to 16 letters, digits and dashes, with * for anything and ? for any one character, and not only those" )
	ErrPlaneAlertMany    = errors.New( "each field takes up to 20 entries" )
)

var planePattern = regexp.MustCompile( `^[A-Z0-9*?-]{1,16}$` )

// AlertWays is how an alert is sent.
type AlertWays struct {
	Push     bool
	Pushover bool
	IPB      bool
	Urgency  string
	Sound    string
}

func ( settings *ZoneSettings ) Ways() ( ways AlertWays ) {
	ways = AlertWays{ Push: settings.Push , Pushover: settings.Pushover , IPB: settings.IPB , Urgency: settings.Urgency , Sound: settings.Sound }
	return
}

// PlaneAlertSettings is which aircraft to tell someone about, and how near.
// Every field that says something has to match, and any one entry of it does.
// Callsigns, Types and Registrations are patterns, in capitals: * is any
// characters, ? any one. A registration can be an aircraft's address instead.
type PlaneAlertSettings struct {
	Name          string   `json:"name"`
	Callsigns     []string `json:"callsigns,omitempty"`
	Types         []string `json:"types,omitempty"`
	// Classes are flyover.Icons.
	Classes       []string `json:"classes,omitempty"`
	Registrations []string `json:"registrations,omitempty"`
	MilitaryOnly  bool     `json:"military_only,omitempty"`
	// ZoneID is the zone it has to come near, empty for any that is on.
	ZoneID    string  `json:"zone_id,omitempty"`
	DistanceM float64 `json:"distance_m"`
	// The quiet hours are as a zone's.
	QuietFrom string `json:"quiet_from,omitempty"`
	QuietTo   string `json:"quiet_to,omitempty"`
	TimeZone  string `json:"time_zone,omitempty"`
	Enabled   bool   `json:"enabled"`
	Push      bool   `json:"push"`
	Pushover  bool   `json:"pushover"`
	IPB       bool   `json:"ipb"`
	Urgency   string `json:"urgency,omitempty"`
	Sound     string `json:"sound,omitempty"`
}

type PlaneAlert struct {
	ID     string `json:"id"`
	UserID uint64 `json:"user_id"`
	PlaneAlertSettings
	CreatedAt time.Time `json:"created_at"`
	// ChangedAt is when what it matches or where last changed.
	ChangedAt time.Time `json:"changed_at"`
	SoftDelete
}

func ( settings *PlaneAlertSettings ) Ways() ( ways AlertWays ) {
	ways = AlertWays{ Push: settings.Push , Pushover: settings.Pushover , IPB: settings.IPB , Urgency: settings.Urgency , Sound: settings.Sound }
	return
}

// Quiet is whether now is inside the quiet hours.
func ( settings *PlaneAlertSettings ) Quiet( now time.Time ) ( quiet bool ) {
	quiet = quietAt( settings.QuietFrom , settings.QuietTo , settings.TimeZone , now )
	return
}

// cleanPatterns is the entries in capitals, without the empty and repeated ones.
func cleanPatterns( entries []string ) ( cleaned []string , err error ) {
	for _ , entry := range entries {
		entry = strings.ToUpper( strings.Join( strings.Fields( entry ) , "" ) )
		if entry == "" || slices.Contains( cleaned , entry ) { continue }
		if planePattern.MatchString( entry ) == false || strings.Trim( entry , "*?-" ) == "" {
			err = ErrPlaneAlertPattern
			return
		}
		cleaned = append( cleaned , entry )
	}
	if len( cleaned ) > PlanePatternsMax { err = ErrPlaneAlertMany }
	return
}

// Check cleans the settings and says what is wrong with them. Whether the
// classes exist is for the caller, who knows them.
func ( settings *PlaneAlertSettings ) Check() ( err error ) {
	for _ , field := range []*[]string{ &settings.Callsigns , &settings.Types , &settings.Registrations } {
		if *field , err = cleanPatterns( *field ); err != nil { return }
	}
	said := slices.Concat( settings.Callsigns , settings.Types , settings.Registrations , settings.Classes )
	if len( said ) == 0 && settings.MilitaryOnly == false {
		err = ErrPlaneAlertEmpty
		return
	}
	settings.Name = strings.TrimSpace( settings.Name )
	if settings.Name == "" {
		settings.Name = strings.Join( said , ", " )
		if settings.Name == "" { settings.Name = "military" }
		if runes := []rune( settings.Name ); len( runes ) > PlaneAlertNameMax { settings.Name = string( runes[ :PlaneAlertNameMax ] ) }
	}
	if utf8.RuneCountInString( settings.Name ) > PlaneAlertNameMax {
		err = ErrPlaneAlertName
		return
	}
	settings.DistanceM = min( max( settings.DistanceM , PlaneAlertNearM ) , PlaneAlertFarM )
	if err = CheckSound( settings.Sound ); err != nil { return }
	err = checkQuiet( settings.QuietFrom , settings.QuietTo , settings.TimeZone )
	return
}

// sameTarget is whether both tell about the same aircraft in the same places.
func ( settings *PlaneAlertSettings ) sameTarget( other *PlaneAlertSettings ) ( same bool ) {
	same = slices.Equal( settings.Callsigns , other.Callsigns ) && slices.Equal( settings.Types , other.Types ) && slices.Equal( settings.Classes , other.Classes ) && slices.Equal( settings.Registrations , other.Registrations ) &&
		settings.MilitaryOnly == other.MilitaryOnly && settings.ZoneID == other.ZoneID && settings.DistanceM == other.DistanceM && settings.Enabled == other.Enabled
	return
}

// ListPlaneAlerts is one person's, or everyone's with 0, by name. Deleted ones
// are left out.
func ListPlaneAlerts( store *db.Store , user_id uint64 ) ( alerts []*PlaneAlert , err error ) {
	alerts = []*PlaneAlert{}
	err = store.ForEach( db.BucketPlaneAlerts , func() any { return &PlaneAlert{} } , func( _ []byte , item any ) bool {
		alert := item.( *PlaneAlert )
		if alert.Deleted() == false && ( user_id == 0 || alert.UserID == user_id ) { alerts = append( alerts , alert ) }
		return true
	} )
	sort.Slice( alerts , func( i int , j int ) bool {
		a , b := strings.ToLower( alerts[ i ].Name ) , strings.ToLower( alerts[ j ].Name )
		return a < b || ( a == b && alerts[ i ].ID < alerts[ j ].ID )
	} )
	return
}

// roomForPlaneAlertTx is whether a person can have one more.
func roomForPlaneAlertTx( tx *db.Tx , user_id uint64 ) ( err error ) {
	count := 0
	err = tx.ForEach( db.BucketPlaneAlerts , func() any { return &PlaneAlert{} } , func( _ []byte , item any ) bool {
		if alert := item.( *PlaneAlert ); alert.UserID == user_id && alert.Deleted() == false { count++ }
		return true
	} )
	if err == nil && count >= MaxPlaneAlertsPerUser { err = ErrPlaneAlertLimit }
	return
}

// ownPlaneAlertTx is one of the person's own. Anyone else's is db.ErrNotFound.
func ownPlaneAlertTx( tx *db.Tx , user_id uint64 , id string ) ( alert *PlaneAlert , err error ) {
	alert = &PlaneAlert{}
	err = tx.Get( db.BucketPlaneAlerts , []byte( id ) , alert )
	if err == nil && alert.UserID != user_id { err = db.ErrNotFound }
	return
}

// CreatePlaneAlert stores settings that passed Check.
func CreatePlaneAlert( store *db.Store , user_id uint64 , settings PlaneAlertSettings ) ( alert *PlaneAlert , err error ) {
	now := time.Now().UTC()
	created := &PlaneAlert{ ID: encryption.GenerateURLToken( 12 ) , UserID: user_id , PlaneAlertSettings: settings , CreatedAt: now , ChangedAt: now }
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		if tx_err = roomForPlaneAlertTx( tx , user_id ); tx_err != nil { return }
		tx_err = tx.Put( db.BucketPlaneAlerts , []byte( created.ID ) , created )
		return
	} )
	if err == nil { alert = created }
	return
}

// UpdatePlaneAlert replaces the settings of one of the person's own.
func UpdatePlaneAlert( store *db.Store , user_id uint64 , id string , settings PlaneAlertSettings ) ( alert *PlaneAlert , err error ) {
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		found , tx_err := ownPlaneAlertTx( tx , user_id , id )
		if tx_err != nil { return }
		if found.Deleted() {
			tx_err = db.ErrNotFound
			return
		}
		if found.sameTarget( &settings ) == false { found.ChangedAt = time.Now().UTC() }
		found.PlaneAlertSettings = settings
		alert = found
		tx_err = tx.Put( db.BucketPlaneAlerts , []byte( id ) , found )
		return
	} )
	if err != nil { alert = nil }
	return
}

// DeletePlaneAlert marks one deleted. It can be put back for RestoreWindow.
func DeletePlaneAlert( store *db.Store , user_id uint64 , id string ) ( err error ) {
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		found , tx_err := ownPlaneAlertTx( tx , user_id , id )
		if tx_err != nil { return }
		if found.markDeleted( user_id ) == false {
			tx_err = db.ErrNotFound
			return
		}
		tx_err = tx.Put( db.BucketPlaneAlerts , []byte( id ) , found )
		return
	} )
	return
}

// RestorePlaneAlert puts a deleted one back.
func RestorePlaneAlert( store *db.Store , user_id uint64 , id string ) ( err error ) {
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		found , tx_err := ownPlaneAlertTx( tx , user_id , id )
		if tx_err != nil { return }
		if tx_err = roomForPlaneAlertTx( tx , user_id ); tx_err != nil { return }
		if tx_err = found.unmarkDeleted( user_id , false , 0 ); tx_err != nil { return }
		found.ChangedAt = time.Now().UTC()
		tx_err = tx.Put( db.BucketPlaneAlerts , []byte( id ) , found )
		return
	} )
	return
}
