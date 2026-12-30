package flyover

import (
	testing "testing"
	time "time"

	adsb "flyovernotifier/server/adsb"
	models "flyovernotifier/server/models"
)

func TestAZoneFilterTakesAnyMatch( t *testing.T ) {
	tanker := &adsb.Aircraft{ Hex: "ae1234" , Flight: "RCH871" , Registration: "05-5140" , Type: "K35R" , Military: true }
	police := &adsb.Aircraft{ Hex: "a1b2c3" , Flight: "N12PD" , Registration: "N12PD" , Type: "AS50" }
	airliner := &adsb.Aircraft{ Hex: "a00001" , Flight: "JIA5420" , Registration: "N500AA" , Type: "CRJ9" }
	for name , each := range map[ string ]struct { filter models.ZoneFilter; tanker , police , airliner bool }{
		"none":                      { models.ZoneFilter{} , true , true , true },
		"military":                  { models.ZoneFilter{ Military: true } , true , false , false },
		"military and helicopters":  { models.ZoneFilter{ Military: true , Classes: []string{ IconHelicopter } } , true , true , false },
		"helicopters":               { models.ZoneFilter{ Classes: []string{ IconHelicopter } } , false , true , false },
		"a type and a callsign":     { models.ZoneFilter{ Types: []string{ "K35*" } , Callsigns: []string{ "JIA*" } } , true , false , true },
		"a registration":            { models.ZoneFilter{ Registrations: []string{ "N*PD" } } , false , true , false },
		"a registration, undashed":  { models.ZoneFilter{ Registrations: []string{ "055140" } } , true , false , false },
		"an address":                { models.ZoneFilter{ Registrations: []string{ "A00001" } } , false , false , true },
		"something else":            { models.ZoneFilter{ Types: []string{ "B52" } } , false , false , false },
	} {
		for aircraft , want := range map[ *adsb.Aircraft ]bool{ tanker: each.tanker , police: each.police , airliner: each.airliner } {
			if got := Matches( &each.filter , aircraft ); got != want { t.Errorf( "%s, %s: %v" , name , aircraft.Flight , got ) }
		}
	}
	zone := hearingZone()
	zone.Mode , zone.Filter = models.ModeMilitary , models.ZoneFilter{ Classes: []string{ IconHelicopter , IconTanker } }
	if why := Unwanted( zone , police ); why != SkipCivilian { t.Errorf( "a civilian one, for military only: %q" , why ) }
	if why := Unwanted( zone , tanker ); why != "" { t.Errorf( "a military one that matches: %q" , why ) }
	zone.Filter.Classes = []string{ IconFighter }
	if why := Unwanted( zone , tanker ); why != SkipFilter { t.Errorf( "a military one that does not match: %q" , why ) }
}

func TestAZoneCanLeaveOutMedicalAircraft( t *testing.T ) {
	ambulance := &adsb.Aircraft{ Hex: "a4c83e" , Flight: "N407SM" , Registration: "N407SM" , Type: "B407" , Medical: true }
	police := &adsb.Aircraft{ Hex: "a1b2c3" , Flight: "N12PD" , Registration: "N12PD" , Type: "AS50" }
	zone := hearingZone()
	if why := Unwanted( zone , ambulance ); why != "" { t.Errorf( "switched off: %q" , why ) }
	for name , filter := range map[ string ]models.ZoneFilter{ "no entries": {} , "helicopters": { Classes: []string{ IconHelicopter } } } {
		filter.SkipMedical = true
		zone.Filter = filter
		if why := Unwanted( zone , ambulance ); why != SkipMedical { t.Errorf( "%s, an ambulance: %q" , name , why ) }
		if why := Unwanted( zone , police ); why != "" { t.Errorf( "%s, another: %q" , name , why ) }
	}
}

func TestAZoneFilterDecidesWhatCounts( t *testing.T ) {
	now := time.Now()
	aircraft := flying( now , 270 , 5000 , 90 )
	aircraft.Type , aircraft.AltitudeFt = "B763" , 3000
	for name , each := range map[ string ]struct { filter models.ZoneFilter; reason string }{
		"none":    { models.ZoneFilter{} , "" },
		"matches": { models.ZoneFilter{ Types: []string{ "B76*" } } , "" },
		"not":     { models.ZoneFilter{ Military: true , Classes: []string{ IconHelicopter } } , SkipFilter },
	} {
		zone := hearingZone()
		zone.Filter = each.filter
		wanted , _ := WantedFor( zone , Spot{} , false )
		if _ , reason , found := Coming( aircraft , zone , wanted , 4 * time.Minute , now ); found == false || reason != each.reason { t.Errorf( "%s: %q %v" , name , reason , found ) }
		over := *aircraft
		over.Lat , over.Lon = home.Lat , home.Lon
		if near , ok := NearNow( &over , zone , &wanted , now ); ok == false || near.Counts != ( each.reason == "" ) { t.Errorf( "%s: %+v" , name , near ) }
	}
}

func TestAZoneCanAssumeThatAHiddenOwnerIsMedical( t *testing.T ) {
	hidden := adsb.Aircraft{ Hex: "a00002" , Registration: "N1TR" , Type: "A169" , HiddenOwner: true }
	named , jet , military := hidden , hidden , hidden
	named.HiddenOwner , jet.Type , military.Military = false , "GLF5" , true
	zone := hearingZone()
	for name , each := range map[ string ]struct { aircraft adsb.Aircraft; medical , assume bool; want string }{
		"both":            { hidden , true , true , SkipHiddenOwner },
		"not assumed":     { hidden , true , false , "" },
		"medical are on":  { hidden , false , true , "" },
		"a named owner":   { named , true , true , "" },
		"a jet":           { jet , true , true , "" },
		"a military one":  { military , true , true , "" },
	} {
		zone.Filter = models.ZoneFilter{ SkipMedical: each.medical , SkipHiddenOwner: each.assume }
		if why := Unwanted( zone , &each.aircraft ); why != each.want { t.Errorf( "%s: %q" , name , why ) }
	}
}
