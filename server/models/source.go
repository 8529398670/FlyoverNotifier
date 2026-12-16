package models

import (
	errors "errors"
	strings "strings"
	time "time"

	db "flyovernotifier/server/db"
	encryption "flyovernotifier/server/encryption"
)

// What the owner set for each ADS-B service, and the connection to iPB. They
// belong to the whole server, so they live in control.db only: every function
// here takes that store.

// SourceKeyMax is the longest key accepted.
const SourceKeyMax = 512

var ErrSourceKey = errors.New( "a key is at most 512 characters, with no spaces or line breaks" )

// SourceRecord is one service's settings and today's use of its quota. The
// key is sealed on its own, like a webhook's secret.
type SourceRecord struct {
	Name string `json:"name"`
	Key  string `json:"key,omitempty"`
	// Off is the owner switching it off; a row that does not exist is on.
	Off bool `json:"off,omitempty"`
	// Day is the UTC day Used counts, as 2006-01-02.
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

// GetSource is a service's record, a blank one when nothing was ever set.
func GetSource( control *db.Store , name string ) ( record *SourceRecord , err error ) {
	record = &SourceRecord{ Name: name }
	err = control.Get( db.BucketSources , []byte( name ) , record )
	if errors.Is( err , db.ErrNotFound ) { err = nil }
	return
}

// OpenKey is the record's key, or "" when it has none.
func ( record *SourceRecord ) OpenKey( control *db.Store ) ( key string , err error ) {
	key , err = openFlyover( control , record.Key )
	return
}

func changeSource( control *db.Store , name string , mutate func( record *SourceRecord ) ) ( err error ) {
	err = control.Write( func( tx *db.Tx ) ( tx_err error ) {
		record := &SourceRecord{ Name: name }
		tx_err = tx.Get( db.BucketSources , []byte( name ) , record )
		if tx_err != nil && errors.Is( tx_err , db.ErrNotFound ) == false { return }
		mutate( record )
		tx_err = tx.Put( db.BucketSources , []byte( name ) , record )
		return
	} )
	return
}

// SetSourceKey stores a service's key; "" removes it.
func SetSourceKey( control *db.Store , name string , key string ) ( err error ) {
	key = strings.TrimSpace( key )
	if len( key ) > SourceKeyMax || strings.ContainsAny( key , " \t\r\n" ) {
		err = ErrSourceKey
		return
	}
	sealed , err := sealFlyover( control , key )
	if err != nil { return }
	err = changeSource( control , name , func( record *SourceRecord ) { record.Key = sealed } )
	return
}

// SetSourceEnabled switches a service on or off.
func SetSourceEnabled( control *db.Store , name string , enabled bool ) ( err error ) {
	err = changeSource( control , name , func( record *SourceRecord ) { record.Off = enabled == false } )
	return
}

// UsedToday is how many requests have gone to the service this UTC day.
func ( record *SourceRecord ) UsedToday( now time.Time ) ( used int ) {
	if record.Day == now.UTC().Format( time.DateOnly ) { used = record.Used }
	return
}

// SpendSource counts one request against today's limit before it is sent, so
// a restart never forgets one. ok is false when the day's are used up.
func SpendSource( control *db.Store , name string , daily int , now time.Time ) ( ok bool , err error ) {
	err = changeSource( control , name , func( record *SourceRecord ) {
		used := record.UsedToday( now )
		if used >= daily { return }
		record.Day , record.Used = now.UTC().Format( time.DateOnly ) , used + 1
		ok = true
	} )
	if err != nil { ok = false }
	return
}

// ipbRow is the one row in BucketSources that is not an ADS-B service.
const ipbRow = "ipb"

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
