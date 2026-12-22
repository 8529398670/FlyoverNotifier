package flyover

import (
	strings "strings"

	adsb "flyovernotifier/server/adsb"
	models "flyovernotifier/server/models"
)

// Icons, by what an aircraft looks like. Each is drawn in
// static/js/aircraft_icons.js and named under aircraft_icons in language.yaml.
// Kinds (hearing.go) are about sound and group aircraft differently.
const (
	IconAirliner           = "airliner"
	IconHeavy              = "heavy"
	IconFourJet            = "four_jet"
	IconAirForceOne        = "air_force_one"
	IconRegionalJet        = "regional_jet"
	IconBusinessJet        = "business_jet"
	IconTurboprop          = "turboprop"
	IconFourProp           = "four_prop"
	IconTwinProp           = "twin_prop"
	IconSingleProp         = "single_prop"
	IconBiplane            = "biplane"
	IconUltralight         = "ultralight"
	IconGlider             = "glider"
	IconBalloon            = "balloon"
	IconAirship            = "airship"
	IconHelicopter         = "helicopter"
	IconMilitaryHelicopter = "military_helicopter"
	IconTandemHelicopter   = "tandem_helicopter"
	IconTiltrotor          = "tiltrotor"
	IconFighter            = "fighter"
	IconBomber             = "bomber"
	IconStealthBomber      = "stealth_bomber"
	IconMilitaryTransport  = "military_transport"
	IconTanker             = "tanker"
	IconRadarPlane         = "radar_plane"
	IconSpyPlane           = "spy_plane"
	IconDrone              = "drone"
	IconRocket             = "rocket"
	IconVehicle            = "vehicle"
	IconUnknown            = "unknown"
)

// Icons is every icon there is.
var Icons = []string{
	IconAirliner, IconHeavy, IconFourJet, IconAirForceOne, IconRegionalJet, IconBusinessJet,
	IconTurboprop, IconFourProp, IconTwinProp, IconSingleProp, IconBiplane, IconUltralight,
	IconGlider, IconBalloon, IconAirship, IconHelicopter, IconMilitaryHelicopter,
	IconTandemHelicopter, IconTiltrotor, IconFighter, IconBomber, IconStealthBomber,
	IconMilitaryTransport, IconTanker, IconRadarPlane, IconSpyPlane, IconDrone, IconRocket,
	IconVehicle, IconUnknown,
}

// ClassGroup is some of the classes under one heading, named under
// aircraft_groups in language.yaml.
type ClassGroup struct {
	Name    string   `json:"name"`
	Classes []string `json:"classes"`
}

// ClassGroups has every one of Classes once, in the order they are offered.
var ClassGroups = []ClassGroup{
	{ "jets" , []string{ IconAirliner , IconHeavy , IconFourJet , IconRegionalJet , IconBusinessJet } },
	{ "propeller" , []string{ IconTurboprop , IconFourProp , IconTwinProp , IconSingleProp , IconBiplane } },
	{ "helicopters" , []string{ IconHelicopter , IconMilitaryHelicopter , IconTandemHelicopter , IconTiltrotor } },
	{ "military" , []string{ IconFighter , IconBomber , IconStealthBomber , IconMilitaryTransport , IconTanker , IconRadarPlane , IconSpyPlane , IconDrone } },
	{ "unusual" , []string{ IconAirForceOne , IconUltralight , IconGlider , IconBalloon , IconAirship , IconRocket } },
}

// The two VC-25As report the type of any other 747-200, so they are told by
// their addresses and registrations. The callsign is for whichever aircraft
// has the president aboard.
const (
	presidentialHexes         = "adfdf8 adfdf9"
	presidentialRegistrations = "82-8000 92-9000"
	presidentialCallsigns     = "AF1"
	presidentialTypes         = "VC25"
)

// iconTypes is like typeKinds, for the types whose looks their kind does not
// say. The first match wins.
var iconTypes = []struct {
	icon  string
	types string
}{
	{ IconStealthBomber , "B2 B21" },
	{ IconBomber , "B1 B52 T95 TU95 T22M T160" },
	{ IconTanker , "K35* KC10 KC46 KC2" },
	{ IconRadarPlane , "E3 E3CF E3TF E2 E737 A50" },
	{ IconSpyPlane , "U2 WB57" },
	{ IconDrone , "Q1 Q4 Q9 Q25 MQ* RQ* DRON" },
	{ IconMilitaryTransport , "C17 C5 C5M C141 A124 A225 IL76 E390 C2" },
	{ IconFourProp , "C130 C30J A400 P3 AN12 AN22 L188 DH7 DC4 DC6 DC7 CONI B17 B24 B29 IL18" },
	{ IconTiltrotor , "V22 B609 A609" },
	{ IconTandemHelicopter , "H47* CH47 H46" },
	{ IconMilitaryHelicopter , "H64 TIGR MI24 MI28 KA50 KA52 A129" },
	// KindOf has no pattern for these.
	{ IconHelicopter , "AS32 AS3B PUMA GYRO UHEL" },
	{ IconFourJet , "B74* A34* A38* E4 E6 E8 C135 R135 B70* DC8*" },
	{ IconRegionalJet , "CRJ* E135 E145 E45X F70 F100 B71* B72* MD8* MD9* DC9*" },
	{ IconAirliner , "E170 E75* E190 E195 E290 E295 RJ* B46* BCS*" },
	{ IconBiplane , "AN2 ST75 PTS* DH82 WACF WACO BU31" },
	{ IconBusinessJet , "PC24 EA50" },
	{ IconTwinProp , "PA23 PA27 PA30 PA31 PA34 PA44 BE18 BE50 BE55 BE56 BE58 BE60 BE65 BE76 BE80 BE95 C303 C310 C320 C335 C336 C337 C340 C402 C404 C414 C421 BN2* DA42 DA62 P68 P06T AEST GA7 DC3" },
	{ IconSingleProp , "C208 PC12 PC6* PC7 PC9 PC21 TBM* P46T M600 KODI TEX2 BE35T DR40" },
	{ IconTurboprop , "BE10 U21 C408 C27J C295 CN35 C160 AN24 AN26 AN32" },
	{ IconGlider , "GLID DG* LS* DISC VENT DUOD NIMB ARCS" },
	{ IconBalloon , "BALL" },
	{ IconAirship , "SHIP" },
	{ IconUltralight , "ULAC" },
}

var categoryIcons = map[ string ]string{
	"B1": IconGlider,
	"B2": IconBalloon,
	"B4": IconUltralight,
	"B6": IconDrone,
	"B7": IconRocket,
	"C1": IconVehicle,
	"C2": IconVehicle,
}

var kindIcons = map[ string ]string{
	KindFighter:    IconFighter,
	KindMilHeavy:   IconMilitaryTransport,
	KindHeavy:      IconHeavy,
	KindAirliner:   IconAirliner,
	KindRegional:   IconRegionalJet,
	KindBusiness:   IconBusinessJet,
	KindTurboprop:  IconTurboprop,
	KindHelicopter: IconHelicopter,
	KindPiston:     IconSingleProp,
}

// IconOf is the icon to draw an aircraft with.
func IconOf( aircraft *adsb.Aircraft ) ( icon string ) {
	icon = IconUnknown
	switch {
	case matchesType( aircraft.Hex , presidentialHexes ),
		matchesType( aircraft.Registration , presidentialRegistrations ),
		matchesType( aircraft.Flight , presidentialCallsigns ),
		matchesType( aircraft.Type , presidentialTypes ),
		strings.Contains( aircraft.Description , "VC-25" ):
		icon = IconAirForceOne
		return
	}
	for _ , group := range iconTypes {
		if matchesType( aircraft.Type , group.types ) {
			icon = group.icon
			return
		}
	}
	if said := categoryIcons[ aircraft.Category ]; said != "" {
		icon = said
		return
	}
	// With neither a type nor a category that says anything, KindOf guesses.
	// A guess is enough for how loud it is, and not for what to show.
	kind := KindOf( aircraft )
	if kindKnown( aircraft ) == false || kindIcons[ kind ] == "" { return }
	icon = kindIcons[ kind ]
	if icon == IconHelicopter && aircraft.Military { icon = IconMilitaryHelicopter }
	return
}

// kindKnown is whether KindOf has something to go by.
func kindKnown( aircraft *adsb.Aircraft ) ( result bool ) {
	switch aircraft.Category {
	case "A1" , "A2" , "A3" , "A4" , "A5" , "A6" , "A7":
		result = true
		return
	}
	for _ , group := range typeKinds {
		if matchesType( aircraft.Type , group.types ) {
			result = true
			return
		}
	}
	return
}

// AlertIcon is the icon of the aircraft an alert was about.
func AlertIcon( alert *models.FlyoverAlert ) ( icon string ) {
	icon = IconOf( alertAircraft( alert ) )
	return
}

// AlertIsHelicopter is whether an alert was about something that can use a
// helipad.
func AlertIsHelicopter( alert *models.FlyoverAlert ) ( result bool ) {
	result = helicopterIcon( AlertIcon( alert ) )
	return
}

// IsHelicopter is the same for an aircraft in sight.
func IsHelicopter( aircraft *adsb.Aircraft ) ( result bool ) {
	result = helicopterIcon( IconOf( aircraft ) )
	return
}

func helicopterIcon( icon string ) ( result bool ) {
	switch icon {
	case IconHelicopter , IconMilitaryHelicopter , IconTandemHelicopter , IconTiltrotor:
		result = true
	}
	return
}

// alertAircraft is what an alert says about its aircraft.
func alertAircraft( alert *models.FlyoverAlert ) ( aircraft *adsb.Aircraft ) {
	aircraft = &adsb.Aircraft{
		Hex: alert.Hex , Flight: alert.Name , Registration: alert.Registration , Type: alert.Type,
		Description: alert.Description , Category: alert.Category , Military: alert.Military,
	}
	return
}
