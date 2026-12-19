package models

import (
	json "encoding/json"
	testing "testing"
	time "time"
)

// A zone from before a level could be chosen hears exactly what it did.
func TestAnOlderZoneKeepsItsLevel( t *testing.T ) {
	for stored , want := range map[ string ]float64{ "1": 60 , "2": 54 , "3": 48 , "4": 42 , "5": 36 } {
		zone := &Zone{}
		if err := json.Unmarshal( []byte( `{"sensitivity":` + stored + `,"lead_minutes":3}` ) , zone ); err != nil { t.Fatal( err ) }
		if zone.HeardAbove() != want || zone.Lead() != 3 * time.Minute { t.Fatalf( "%s: %v dB, %v" , stored , zone.HeardAbove() , zone.Lead() ) }
		if zone.SensitivityOr() != zone.Sensitivity { t.Fatalf( "%s became %d" , stored , zone.SensitivityOr() ) }
	}
}

func TestALevelAndPartsOfAMinute( t *testing.T ) {
	settings := ZoneSettings{ Sensitivity: 1 , HeardAboveDb: 50.5 , LeadMinutes: 0.5 }
	if settings.HeardAbove() != 50.5 || settings.SensitivityOr() != 3 || settings.Lead() != 30 * time.Second { t.Fatalf( "%v %v %v" , settings.HeardAbove() , settings.SensitivityOr() , settings.Lead() ) }
	settings.HeardAboveDb = HeardAboveMinDb
	if settings.SensitivityOr() != SensitivityMax { t.Fatalf( "%d" , settings.SensitivityOr() ) }
	settings.HeardAboveDb = HeardAboveMaxDb
	if settings.SensitivityOr() != SensitivityMin { t.Fatalf( "%d" , settings.SensitivityOr() ) }
}
