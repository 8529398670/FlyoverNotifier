package models

import (
	json "encoding/json"
	testing "testing"

	db "flyovernotifier/server/db"
	encryption "flyovernotifier/server/encryption"
)

// A new secret key has to reseal what a record seals inside itself, or the
// Pushover key and token are lost with the old one.
func TestRekeyingKeepsThePushoverSecrets( t *testing.T ) {
	old_key , new_key := encryption.GenerateKeyHex() , encryption.GenerateKeyHex()
	seal := func( plain string ) ( sealed string ) {
		sealed , err := encryption.ChaChaEncryptString( encryption.SubKey( old_key , encryption.PurposeFlyover ) , plain )
		if err != nil { t.Fatal( err ) }
		return
	}
	raw , _ := json.Marshal( FlyoverPrefs{ UserID: 1 , Units: UnitsUS , PushoverKey: seal( "key" ) , PushoverToken: seal( "token" ) } )
	moved , err := RekeyRecord( old_key , new_key )( db.BucketFlyoverPrefs , raw )
	if err != nil { t.Fatal( err ) }
	prefs := FlyoverPrefs{}
	if err = json.Unmarshal( moved , &prefs ); err != nil { t.Fatal( err ) }
	for sealed , want := range map[ string ]string{ prefs.PushoverKey: "key" , prefs.PushoverToken: "token" } {
		plain , open_err := encryption.ChaChaDecryptBase64String( encryption.SubKey( new_key , encryption.PurposeFlyover ) , sealed )
		if open_err != nil || plain != want { t.Fatalf( "%q %v" , plain , open_err ) }
	}
}

// Zones from before there was a choice were all sent as high.
func TestAZoneWithNoUrgencyIsHigh( t *testing.T ) {
	zone := Zone{}
	if err := json.Unmarshal( []byte( `{"id":"a","name":"Home","push":true,"ipb":true}` ) , &zone ); err != nil { t.Fatal( err ) }
	if zone.Pushover || UrgencyOr( zone.Urgency ) != UrgencyHigh { t.Fatalf( "%v" , zone ) }
}
