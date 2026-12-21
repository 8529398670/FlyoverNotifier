package flyover

import (
	os "os"
	regexp "regexp"
	testing "testing"

	adsb "flyovernotifier/server/adsb"
)

func TestIconOf( t *testing.T ) {
	for _ , each := range []struct {
		aircraft adsb.Aircraft
		icon     string
	}{
		{ adsb.Aircraft{ Type: "B738" , Category: "A3" } , IconAirliner },
		{ adsb.Aircraft{ Type: "B77W" , Category: "A5" } , IconHeavy },
		{ adsb.Aircraft{ Type: "B748" , Category: "A5" } , IconFourJet },
		{ adsb.Aircraft{ Type: "B742" , Registration: "82-8000" , Military: true } , IconAirForceOne },
		{ adsb.Aircraft{ Type: "B742" , Hex: "adfdf9" , Military: true } , IconAirForceOne },
		{ adsb.Aircraft{ Type: "B752" , Flight: "AF1" , Military: true } , IconAirForceOne },
		{ adsb.Aircraft{ Type: "CRJ9" } , IconRegionalJet },
		{ adsb.Aircraft{ Type: "E75L" } , IconAirliner },
		{ adsb.Aircraft{ Type: "GLF5" } , IconBusinessJet },
		{ adsb.Aircraft{ Type: "E35L" } , IconBusinessJet },
		{ adsb.Aircraft{ Type: "E45X" , Category: "A3" } , IconRegionalJet },
		{ adsb.Aircraft{ Type: "BE10" } , IconTurboprop },
		{ adsb.Aircraft{ Type: "AT76" } , IconTurboprop },
		{ adsb.Aircraft{ Type: "C172" , Category: "A1" } , IconSingleProp },
		{ adsb.Aircraft{ Type: "C208" , Category: "A1" } , IconSingleProp },
		{ adsb.Aircraft{ Type: "BE58" } , IconTwinProp },
		{ adsb.Aircraft{ Type: "R44" , Category: "A7" } , IconHelicopter },
		{ adsb.Aircraft{ Type: "AS32" } , IconHelicopter },
		{ adsb.Aircraft{ Type: "H60" , Category: "A7" } , IconHelicopter },
		{ adsb.Aircraft{ Type: "H60" , Category: "A7" , Military: true } , IconMilitaryHelicopter },
		{ adsb.Aircraft{ Type: "H47" , Category: "A7" , Military: true } , IconTandemHelicopter },
		{ adsb.Aircraft{ Type: "V22" , Category: "A7" , Military: true } , IconTiltrotor },
		{ adsb.Aircraft{ Type: "F16" , Military: true } , IconFighter },
		{ adsb.Aircraft{ Type: "B52" , Military: true } , IconBomber },
		{ adsb.Aircraft{ Type: "B2" , Military: true } , IconStealthBomber },
		{ adsb.Aircraft{ Type: "C17" , Military: true } , IconMilitaryTransport },
		{ adsb.Aircraft{ Type: "C30J" , Military: true } , IconFourProp },
		{ adsb.Aircraft{ Type: "K35R" , Military: true } , IconTanker },
		{ adsb.Aircraft{ Type: "E3TF" , Military: true } , IconRadarPlane },
		{ adsb.Aircraft{ Category: "B1" } , IconGlider },
		{ adsb.Aircraft{ Category: "B2" } , IconBalloon },
		{ adsb.Aircraft{ Category: "B6" } , IconDrone },
		{ adsb.Aircraft{ Category: "A5" } , IconHeavy },
		{ adsb.Aircraft{ Category: "C2" } , IconVehicle },
		// Nothing to go by is not drawn as an airliner.
		{ adsb.Aircraft{} , IconUnknown },
		{ adsb.Aircraft{ Type: "ZZZZ" , Category: "A0" , Military: true } , IconUnknown },
	} {
		if icon := IconOf( &each.aircraft ); icon != each.icon { t.Errorf( "%+v: %s, not %s" , each.aircraft , icon , each.icon ) }
	}
}

// Every icon has a drawing and a name.
func TestEveryIconIsDrawnAndNamed( t *testing.T ) {
	drawings , err := os.ReadFile( "../../static/js/aircraft_icons.js" )
	if err != nil { t.Fatal( err ) }
	words , err := os.ReadFile( "../../config/language.yaml" )
	if err != nil { t.Fatal( err ) }
	named := regexp.MustCompile( `(?ms)^aircraft_icons:\n(.*?)^\S` ).FindSubmatch( words )
	if named == nil { t.Fatal( "no aircraft_icons in language.yaml" ) }
	for _ , icon := range Icons {
		if regexp.MustCompile( `(?m)^      ` + icon + `: \{` ).Match( drawings ) == false { t.Errorf( "%s is not drawn" , icon ) }
		if regexp.MustCompile( `(?m)^  ` + icon + `: "` ).Match( named[ 1 ] ) == false { t.Errorf( "%s has no name" , icon ) }
	}
}

// A Legacy 600 is not an E-3, for all that its type starts the same.
func TestALegacyIsABusinessJet( t *testing.T ) {
	if kind := KindOf( &adsb.Aircraft{ Type: "E35L" } ); kind != KindBusiness { t.Fatal( kind ) }
	if kind := KindOf( &adsb.Aircraft{ Type: "E3TF" , Military: true } ); kind != KindMilHeavy { t.Fatal( kind ) }
}

func TestEveryClassIsInOneGroup( t *testing.T ) {
	count := map[ string ]int{}
	for _ , group := range ClassGroups {
		for _ , class := range group.Classes { count[ class ]++ }
	}
	for _ , class := range Classes() {
		if count[ class ] != 1 { t.Errorf( "%s is in %d groups" , class , count[ class ] ) }
		delete( count , class )
	}
	if len( count ) != 0 { t.Errorf( "not classes: %v" , count ) }
}
