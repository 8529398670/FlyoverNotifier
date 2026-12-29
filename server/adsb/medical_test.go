package adsb

import (
	strings "strings"
	testing "testing"
	time "time"
)

// The owners are as adsb.fi gave them in December 2026.
func TestMedicalAircraftAreKnownByOwnerOrCallsign( t *testing.T ) {
	for owner , want := range map[ string ]bool{
		"AIR METHODS LLC": true , "AIR EVAC EMS INC": true , "MED-TRANS CORP": true , "PHI HEALTH LLC": true,
		"REACH AIR MEDICAL SERVICES LLC": true , "GEISINGER MEDICAL CENTER": true , "TRANSMEDICS INC": true,
		"CAROLINAS HEALTHCARE SYSTEM DBA, MEDCENTER AIR": true , "CENTER FOR EMERGENCY MEDICINE OF WESTERN PA": true,
		"TRUSTEES OF THE UNIVERSITY OF PENNSYLVANIA": true , "OSF AVIATION LLC": true , "Boston MedFlight": true,
		"": false , "CORPORATE HOSPITALITY AVIATION LLC": false , "MEDICAL SUPPLY X LLC": false,
		"ENVIRONMENTAL SAFETY & HEALTH CONSULTING SVCS INC": false , "CHARLESTON COUNTY SHERIFFS OFFICE": false,
		"FLEXJET LLC, ODYSSEY HEALTHCARE INC, DJS KITCHEN GROUP LLC, 1937": false , "LAKE LIFE AVIATION LLC": false,
		"PILOTS TO THE RESCUE INC": false , "TOP FLIGHT AVIATION INC": false , "AIR-MODS FLIGHT ACADEMY INC": false,
	} {
		if got := ( &Aircraft{ Owner: owner } ).medical(); got != want { t.Errorf( "owner %q: %v" , owner , got ) }
	}
	for flight , want := range map[ string ]bool{ "MEDEVAC1": true , "LN407SM": true , "HLE27": true , "CHX16": true , "N407SM": false , "LNABC": false , "LIFT12": false , "DAL123": false , "": false } {
		if got := ( &Aircraft{ Flight: flight } ).medical(); got != want { t.Errorf( "callsign %q: %v" , flight , got ) }
	}
	if ( &Aircraft{ Flight: "MEDEVAC1" , Military: true } ).medical() { t.Error( "a military one" ) }
}

// Another source, which does not name the owner, sees it again later.
func TestAMedicalAircraftIsRemembered( t *testing.T ) {
	feed , _ , _ := testFeed( t )
	now := time.Now()
	area := Area{ Lat: 42 , Lon: -71 , RadiusNm: 25 }
	heard := func( name string , answer string ) {
		list , err := Parse( strings.NewReader( answer ) , name , now )
		if err != nil { t.Fatal( err ) }
		feed.take( FindSource( name ) , &lane{} , area , list , now , 0 )
	}
	heard( SourceADSBFi , `{"ac":[{"hex":"a4c83e","lat":42,"lon":-71,"ownOp":"MED-TRANS CORP"},{"hex":"a1b2c3","lat":42,"lon":-71,"ownOp":"CITY OF BOSTON"}]}` )
	delete( feed.aircraft , "a4c83e" )
	delete( feed.aircraft , "a1b2c3" )
	heard( SourceADSBLol , `{"ac":[{"hex":"a4c83e","lat":42,"lon":-71},{"hex":"a1b2c3","lat":42,"lon":-71}]}` )
	list := feed.Aircraft( NewChoice( nil , false ) )
	if len( list ) != 2 { t.Fatalf( "%d aircraft" , len( list ) ) }
	for _ , each := range list {
		if each.Medical != ( each.Hex == "a4c83e" ) { t.Errorf( "%s: %v" , each.Hex , each.Medical ) }
	}
}
