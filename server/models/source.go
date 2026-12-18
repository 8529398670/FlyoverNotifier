package models

import (
	errors "errors"
	strconv "strconv"
	strings "strings"
	time "time"

	db "flyovernotifier/server/db"
	encryption "flyovernotifier/server/encryption"
)

// The keys for the ADS-B services, and the connection to iPB. A key is held at
// one of three places, and the nearest one a person has is used:
//
//   - their own, in their instance's database, with their user id
//   - their instance's, set by its admin, in the same database with id 0
//   - the server's, set by the owner, in control.db with id 0
//
// Switching a service off and the iPB connection belong to the whole server,
// so those functions take control.db.

// SourceKeyMax is the longest key accepted.
const SourceKeyMax = 512

var ErrSourceKey = errors.New( "a key is at most 512 characters, with no spaces or line breaks" )

// SourceRecord is one service's settings and today's use of its quota. The
// key is sealed on its own, like a webhook's secret.
type SourceRecord struct {
	Name string `json:"name"`
	// UserID is whose key it is, 0 for the whole database's.
	UserID uint64 `json:"user_id,omitempty"`
	Key    string `json:"key,omitempty"`
	// Off is the owner switching it off; a row that does not exist is on.
	Off bool `json:"off,omitempty"`
	// Day is the UTC day Used counts, as 2006-01-02. Used is requests, or
	// credits for a service that charges by size.
	Day  string `json:"day,omitempty"`
	Used int    `json:"used,omitempty"`
}

// sealFlyover and openFlyover seal one field with the store's own key. Empty
// stays empty.
func sealFlyover( store *db.Store , plain string ) ( sealed string , err error ) {
	if plain == "" { return }
	sealed , err = encryption.ChaChaEncryptString( encryption.SubKey( store.Root() , encryption.PurposeFlyover ) , plain )
	return
}

func openFlyover( store *db.Store , sealed string ) ( plain string , err error ) {
	if sealed == "" { return }
	plain , err = encryption.ChaChaDecryptBase64String( encryption.SubKey( store.Root() , encryption.PurposeFlyover ) , sealed )
	return
}

// sourceID is where a record is kept: the service's name, followed by whose
// it is when it is one person's.
func sourceID( user_id uint64 , name string ) ( id []byte ) {
	id = []byte( name )
	if user_id != 0 { id = []byte( name + "/" + strconv.FormatUint( user_id , 10 ) ) }
	return
}

// GetSource is a service's record for one person, or for the whole database
// with 0: a blank one when nothing was ever set.
func GetSource( store *db.Store , user_id uint64 , name string ) ( record *SourceRecord , err error ) {
	record = &SourceRecord{ Name: name , UserID: user_id }
	err = store.Get( db.BucketSources , sourceID( user_id , name ) , record )
	if errors.Is( err , db.ErrNotFound ) { err = nil }
	return
}

// PlaceRowPrefix begins the name of a row that is about a service that finds
// places (server/places), not one that knows aircraft.
const PlaceRowPrefix = "places-"

// SourcesWithKeys is every ADS-B record in the database that has a key, by whose it
// is and then by service.
func SourcesWithKeys( store *db.Store ) ( records map[ uint64 ]map[ string ]*SourceRecord , err error ) {
	records = map[ uint64 ]map[ string ]*SourceRecord{}
	err = store.ForEach( db.BucketSources , func() any { return &SourceRecord{} } , func( _ []byte , item any ) bool {
		record := item.( *SourceRecord )
		if record.Key == "" || record.Name == ipbRow || record.Name == pushoverRow || strings.HasPrefix( record.Name , PlaceRowPrefix ) { return true }
		if records[ record.UserID ] == nil { records[ record.UserID ] = map[ string ]*SourceRecord{} }
		records[ record.UserID ][ record.Name ] = record
		return true
	} )
	return
}

// OpenKey is the record's key, or "" when it has none.
func ( record *SourceRecord ) OpenKey( store *db.Store ) ( key string , err error ) {
	key , err = openFlyover( store , record.Key )
	return
}

func changeSource( store *db.Store , user_id uint64 , name string , mutate func( record *SourceRecord ) ) ( err error ) {
	id := sourceID( user_id , name )
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		record := &SourceRecord{ Name: name , UserID: user_id }
		tx_err = tx.Get( db.BucketSources , id , record )
		if tx_err != nil && errors.Is( tx_err , db.ErrNotFound ) == false { return }
		mutate( record )
		tx_err = tx.Put( db.BucketSources , id , record )
		return
	} )
	return
}

// SetSourceKey stores a service's key for one person, or for the whole
// database with 0; "" removes it.
func SetSourceKey( store *db.Store , user_id uint64 , name string , key string ) ( err error ) {
	key = strings.TrimSpace( key )
	if len( key ) > SourceKeyMax || strings.ContainsAny( key , " \t\r\n" ) {
		err = ErrSourceKey
		return
	}
	sealed , err := sealFlyover( store , key )
	if err != nil { return }
	err = changeSource( store , user_id , name , func( record *SourceRecord ) { record.Key = sealed } )
	return
}

// SetSourceEnabled switches a service on or off, for everyone on the server.
func SetSourceEnabled( control *db.Store , name string , enabled bool ) ( err error ) {
	err = changeSource( control , 0 , name , func( record *SourceRecord ) { record.Off = enabled == false } )
	return
}

// UsedToday is how many requests have gone to the service this UTC day.
func ( record *SourceRecord ) UsedToday( now time.Time ) ( used int ) {
	if record.Day == now.UTC().Format( time.DateOnly ) { used = record.Used }
	return
}

// SpendSource counts one request of that cost against today's limit of the
// key it uses, before it is sent, so a restart never forgets one. ok is false
// when the day has too little left.
func SpendSource( store *db.Store , user_id uint64 , name string , cost int , daily int , now time.Time ) ( ok bool , err error ) {
	err = changeSource( store , user_id , name , func( record *SourceRecord ) {
		used := record.UsedToday( now )
		if used + cost > daily { return }
		record.Day , record.Used = now.UTC().Format( time.DateOnly ) , used + cost
		ok = true
	} )
	if err != nil { ok = false }
	return
}

// The rows in BucketSources that are about sending alerts, not a service that
// knows aircraft.
const (
	ipbRow      = "ipb"
	pushoverRow = "pushover"
)

// IPBConnection is the owner's iPB server: where it is, and the app token
// that alerts are sent with. Each person adds their own user key.
type IPBConnection struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	Key  string `json:"key,omitempty"`
}

// GetIPB is the connection with its token opened; both are "" when not set.
func GetIPB( control *db.Store ) ( address string , token string , err error ) {
	row := &IPBConnection{}
	err = control.Get( db.BucketSources , []byte( ipbRow ) , row )
	if errors.Is( err , db.ErrNotFound ) {
		err = nil
		return
	}
	if err != nil { return }
	address = row.URL
	token , err = openFlyover( control , row.Key )
	return
}

// SetIPB stores the connection; an empty address removes it.
func SetIPB( control *db.Store , address string , token string ) ( err error ) {
	if address == "" {
		err = control.Delete( db.BucketSources , []byte( ipbRow ) )
		if errors.Is( err , db.ErrNotFound ) { err = nil }
		return
	}
	sealed , err := sealFlyover( control , token )
	if err != nil { return }
	err = control.Put( db.BucketSources , []byte( ipbRow ) , &IPBConnection{ Name: ipbRow , URL: address , Key: sealed } )
	return
}

// GetPushoverToken is the owner's Pushover app token, which alerts are sent
// with for anyone who has not set their own. "" when there is none.
func GetPushoverToken( control *db.Store ) ( token string , err error ) {
	record , err := GetSource( control , 0 , pushoverRow )
	if err != nil { return }
	token , err = record.OpenKey( control )
	return
}

// SetPushoverToken stores it; "" removes it.
func SetPushoverToken( control *db.Store , token string ) ( err error ) {
	err = SetSourceKey( control , 0 , pushoverRow , token )
	return
}
