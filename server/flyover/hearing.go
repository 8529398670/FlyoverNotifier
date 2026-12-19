package flyover

import (
	math "math"
	strings "strings"

	adsb "flyovernotifier/server/adsb"
	geo "flyovernotifier/server/geo"
)

// How loud an aircraft is on the ground is guessed from what kind it is: a
// level at 1,000 feet, falling by 6 dB for every doubling of the distance and
// by what the air takes out. Wind, terrain, buildings and how hard the engines
// are working all matter and are not known here, so this is an estimate. The
// levels are round figures to be tuned by ear: change them here.
const (
	referenceM = 304.8
	// airDbPerM is what the air absorbs of the low rumble that carries.
	airDbPerM = 0.003
	// nearestM stops a pass at no height from being infinitely loud.
	nearestM = 30
)

// Kinds of aircraft, by how they sound.
const (
	KindFighter    = "fighter"
	KindMilHeavy   = "military_heavy"
	KindHeavy      = "heavy"
	KindAirliner   = "airliner"
	KindRegional   = "regional"
	KindBusiness   = "business_jet"
	KindTurboprop  = "turboprop"
	KindHelicopter = "helicopter"
	KindPiston     = "piston"
	KindQuiet      = "quiet"
)

var levels = map[ string ]float64{
	KindFighter:    108,
	KindMilHeavy:   96,
	KindHeavy:      90,
	KindAirliner:   85,
	KindRegional:   82,
	KindBusiness:   80,
	KindTurboprop:  78,
	KindHelicopter: 84,
	KindPiston:     72,
	KindQuiet:      50,
}

// typeKinds sorts ICAO type designators that the emitter category gets wrong
// or leaves out. A trailing * matches any ending; the first match wins.
var typeKinds = []struct {
	kind  string
	types string
}{
	{ KindFighter , "F14 F15 F16 F18* F22 F35* F5 F4 A10 T38 HAWK EUFI TOR RFAL GR* MG29 SU27 SU30 SU35 B1 B52 B2 A4 AJET L39 T45 F117 HRZ* MIR*" },
	{ KindMilHeavy , "C17 C5 C5M K35* KC10 KC46 E3 E3CF E3TF E6 E8 A400 C130 C30J C135 R135 P3 P8 AN12 AN22 A124 IL76 C141 VC25 E4 V22" },
	// Before the patterns further down that would take them in.
	{ KindBusiness , "H25* HA4T HDJT" },
	{ KindPiston , "C72R C77R C82R GLAS" },
	{ KindHelicopter , "H* EC* R22 R44 R66 B06* B407 B412 B429 B430 B505 B212 B222 AS50 AS55 AS65 A109 A119 A139 A169 A189 S61 S64 S76 S92 UH1* CH47 LYNX NH90 TIGR GAZL MI8 MI24 EH10" },
	{ KindHeavy , "A30* A310 A33* A34* A35* A38* B74* B76* B77* B78* DC10 MD11 L101" },
	{ KindRegional , "CRJ* E135 E145 E170 E75* E190 E195 E290 E295 F70 F100 RJ* B46* BCS*" },
	{ KindAirliner , "A19* A20* A21* A318 A319 A320 A321 B73* B37* B38* B39* B3XM B75* B71* B72* MD8* MD9* DC9* C919" },
	{ KindBusiness , "C25* C5* C6* C68* C7* C750 GLF* GL* GA* CL* LJ* FA* F2TH F900 E50P E55P E35L E545 E550 PRM1 BE40 SF50 G280 ASTR" },
	{ KindTurboprop , "AT4* AT7* DH8* SF34 B190 BE20 BE30 BE35T B350 BE9* C208 PC12 PC6* PC24 TBM* SW* JS* D328 D228 E120 F50 PAY* MU2 P180 C441 C425 AC90 P46T M600 KODI AN2*" },
	{ KindPiston , "C1* C2* C3* C4* P28* PA* P32* P46P BE* SR2* DA* DV20 M20* AA* RV* BL8 CH7* C42 TL* T6 T34* G115 LNC* COL* S22T" },
}

// matchesType is whether a type designator is one of a list like those above.
func matchesType( designator string , types string ) ( result bool ) {
	for _ , pattern := range strings.Fields( types ) {
		prefix , open := strings.CutSuffix( pattern , "*" )
		if designator == pattern || ( open && strings.HasPrefix( designator , prefix ) ) {
			result = true
			return
		}
	}
	return
}

// KindOf is the kind an aircraft most likely is.
func KindOf( aircraft *adsb.Aircraft ) ( kind string ) {
	// Uncrewed, gliders and balloons are said by the category alone.
	switch aircraft.Category {
	case "B1" , "B2" , "B3" , "B4" , "B6":
		kind = KindQuiet
		return
	case "A7":
		kind = KindHelicopter
		// A V-22 says rotorcraft and is far louder.
		if aircraft.Type == "V22" { kind = KindMilHeavy }
		return
	}
	if aircraft.Type != "" {
		for _ , group := range typeKinds {
			if matchesType( aircraft.Type , group.types ) {
				kind = group.kind
				return
			}
		}
	}
	switch aircraft.Category {
	case "A1":
		kind = KindPiston
	case "A2":
		kind = KindBusiness
	case "A4":
		kind = KindAirliner
	case "A5":
		kind = KindHeavy
	case "A6":
		kind = KindFighter
	default:
		kind = KindAirliner
		if aircraft.Military { kind = KindMilHeavy }
	}
	return
}

// Loudness is the estimated level, in dB, of a kind at a distance in meters
// through the air.
func Loudness( kind string , meters float64 ) ( db float64 ) {
	meters = math.Max( meters , nearestM )
	db = levels[ kind ] - 20 * math.Log10( meters / referenceM ) - airDbPerM * math.Max( 0 , meters - referenceM )
	return
}

// audibleFor is how far through the air a kind is as loud as db, or louder.
func audibleFor( kind string , db float64 ) ( meters float64 ) {
	// Loudness only falls with the distance.
	near , far := float64( nearestM ) , float64( 2 * audibleMostM )
	if Loudness( kind , near ) < db { return }
	for far - near > 1 {
		middle := ( near + far ) / 2
		if Loudness( kind , middle ) >= db { near = middle } else { far = middle }
	}
	meters = near
	return
}

// Reach is how far to the side a kind is heard, at db or more, when it flies
// that many meters above the ground. ok is false when it is too high, or too
// quiet, to be heard from anywhere below.
func Reach( kind string , above_m float64 , db float64 ) ( meters float64 , ok bool ) {
	through , above := audibleFor( kind , db ) , math.Max( 0 , above_m )
	if through == 0 || through < above { return }
	meters , ok = math.Sqrt( through * through - above * above ) , true
	return
}

// Kinds is every kind there is.
var Kinds = []string{ KindFighter , KindMilHeavy , KindHeavy , KindAirliner , KindRegional , KindBusiness , KindTurboprop , KindHelicopter , KindPiston , KindQuiet }

// Hearable is how far outside the place a kind counts as heard at a height
// above the sea. ok is false when it does not from anywhere, or when being
// heard is not what the place asks for.
func ( wanted *Wanted ) Hearable( kind string , altitude_ft float64 ) ( reach_m float64 , ok bool ) {
	if wanted.Overhead || ( wanted.MaxAltitudeFt > 0 && altitude_ft > wanted.MaxAltitudeFt ) { return }
	reach_m , ok = Reach( kind , ( altitude_ft - wanted.ElevationFt ) * geo.MetersPerFt , wanted.HeardAboveDb )
	return
}

// Sensitivities run from 1, only what is loud, to 5, anything that might be
// made out somewhere quiet.
const (
	SensitivityMin     = 1
	SensitivityDefault = 3
	SensitivityMax     = 5
)

// HeardAbove is the level that counts as heard at a sensitivity.
func HeardAbove( sensitivity int ) ( db float64 ) {
	db = 48 + 6 * float64( SensitivityDefault - min( max( sensitivity , SensitivityMin ) , SensitivityMax ) )
	return
}
