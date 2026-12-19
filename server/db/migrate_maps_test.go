package db

import (
	filepath "path/filepath"
	testing "testing"

	bolt "go.etcd.io/bbolt"

	encryption "flyovernotifier/server/encryption"
)

func TestAZoneKeepsWhatItsMapGaveIt( t *testing.T ) {
	path , key := filepath.Join( t.TempDir() , "app.db" ) , encryption.GenerateKeyHex()
	store , err := openWith( path , key , true , nil )
	if err != nil { t.Fatal( err ) }
	err = store.Update( func( tx *bolt.Tx ) ( tx_err error ) {
		for _ , name := range []string{ "maps" , "map_shares" } {
			if _ , tx_err = tx.CreateBucketIfNotExists( []byte( name ) ); tx_err != nil { return }
		}
		return
	} )
	if err != nil { t.Fatal( err ) }
	type record = map[ string ]any
	windows := []any{ record{ "days": []any{ 1 } , "from": "07:00" , "to": "09:00" } }
	until , later := "2026-12-19T12:00:00Z" , "2026-12-19T13:00:00.5Z"
	for id , saved := range map[ string ]record{
		"always": { "user_id": 7 , "alerts": true , "push": false , "ipb": true , "urgency": "emergency" , "sound": "siren" , "quiet_from": "22:00" , "quiet_to": "07:00" , "time_zone": "Europe/Paris" },
		"times":  { "user_id": 7 , "alerts": true , "windows": windows , "time_zone": "America/New_York" , "push": true },
		"off":    { "user_id": 7 , "alerts": false , "watch_until": later },
		"gone":   { "user_id": 7 , "alerts": false , "deleted_at": until },
	} {
		if err = store.Put( "maps" , []byte( id ) , saved ); err != nil { t.Fatal( err ) }
	}
	if err = store.Put( "map_shares" , []byte( "always" ) , record{ "map_id": "always" } ); err != nil { t.Fatal( err ) }
	for id , zone := range map[ string ]record{
		"using":     { "user_id": 7 , "map_id": "always" , "use_map_alerts": true , "push": true , "pushover": true },
		"own":       { "user_id": 7 , "map_id": "always" , "push": true },
		"commute":   { "user_id": 7 , "map_id": "times" },
		"anyway":    { "user_id": 7 , "map_id": "times" , "alert_when": "any" },
		"drive":     { "user_id": 7 , "map_id": "off" , "watch_until": until },
		"loose":     { "user_id": 7 },
		"left":      { "user_id": 7 , "map_id": "gone" },
		"with it":   { "user_id": 7 , "map_id": "gone" , "deleted_at": until },
		"stranger":  { "user_id": 8 , "map_id": "off" },
	} {
		if err = store.Put( BucketZones , []byte( id ) , zone ); err != nil { t.Fatal( err ) }
	}
	store.Close()

	store , err = OpenPath( path , key , true )
	if err != nil { t.Fatal( err ) }
	defer store.Close()
	zone := func( id string ) ( found record ) {
		t.Helper()
		found = record{}
		if get_err := store.Get( BucketZones , []byte( id ) , &found ); get_err != nil { t.Fatal( get_err ) }
		if found[ "map_id" ] != nil || found[ "use_map_alerts" ] != nil { t.Errorf( "%s is still in a map: %v" , id , found ) }
		return
	}
	for id , want := range map[ string ]string{ "using": "any" , "own": "any" , "commute": "times" , "anyway": "any" , "drive": "started" , "loose": "any" , "left": "any" , "with it": "started" , "stranger": "any" } {
		if found := zone( id ); found[ "alert_when" ] != want { t.Errorf( "%s: %v, not %s" , id , found[ "alert_when" ] , want ) }
	}
	using := zone( "using" )
	if using[ "push" ] != false || using[ "pushover" ] != nil || using[ "ipb" ] != true || using[ "urgency" ] != "emergency" || using[ "sound" ] != "siren" || using[ "quiet_from" ] != "22:00" || using[ "time_zone" ] != "Europe/Paris" { t.Errorf( "%v" , using ) }
	if own := zone( "own" ); own[ "push" ] != true || own[ "ipb" ] != nil || own[ "quiet_from" ] != nil { t.Errorf( "%v" , own ) }
	if commute := zone( "commute" ); len( commute[ "windows" ].( []any ) ) != 1 || commute[ "time_zone" ] != "America/New_York" { t.Errorf( "%v" , commute ) }
	if drive := zone( "drive" ); drive[ "watch_until" ] != later { t.Errorf( "%v" , drive ) }
	err = store.Update( func( tx *bolt.Tx ) ( tx_err error ) {
		if tx.Bucket( []byte( "maps" ) ) != nil || tx.Bucket( []byte( "map_shares" ) ) != nil { t.Error( "the maps are still there" ) }
		return
	} )
	if err != nil { t.Fatal( err ) }
}
