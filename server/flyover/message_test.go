package flyover

import (
	os "os"
	strings "strings"
	testing "testing"
	time "time"

	yaml "gopkg.in/yaml.v3"

	flights "flyovernotifier/server/flights"
	models "flyovernotifier/server/models"
)

// realWords are those of config/language.yaml.
func realWords( t *testing.T ) ( words Words ) {
	raw , err := os.ReadFile( "../../config/language.yaml" )
	if err != nil { t.Fatal( err ) }
	sections := map[ string ]map[ string ]any{}
	if err = yaml.Unmarshal( raw , &sections ); err != nil { t.Fatal( err ) }
	words = func( key string ) ( text string ) {
		section , name , _ := strings.Cut( key , "." )
		text , ok := sections[ section ][ name ].( string )
		if ok == false { t.Fatalf( "language.yaml has no %s" , key ) }
		return
	}
	return
}

func TestTheTextOfAnAlert( t *testing.T ) {
	words , now := realWords( t ) , time.Now()
	fulton := &flights.Airport{ Code: "KFTY" , IATA: "FTY" , Name: "Fulton County Airport Brown Field" , City: "Atlanta" }
	dayton := &flights.Airport{ Code: "I73" , Name: "Dayton Moraine Air Park" , City: "Dayton" }
	for name , each := range map[ string ]struct {
		alert  models.FlyoverAlert
		takeoff flights.Takeoff
		want   string
	}{
		"no type name": {
			models.FlyoverAlert{ Name: "EJA292" , Registration: "N292QS" , Type: "E545" , DistanceM: 1343 , AltitudeFt: 3612 , FromDeg: 221 } , flights.Takeoff{ Airport: fulton , At: now.Add( -65 * time.Minute ) },
			"Business Jet E545 :: N292QS\nIn about 40 seconds, 0.8 mi from Home\nFrom the southwest at 3,600 ft\nTook off 1 hour, 5 minutes ago from Atlanta, Fulton County Airport Brown Field (FTY)\nFlight EJA292",
		},
		"military": {
			models.FlyoverAlert{ Name: "RCH123" , Registration: "05-5139" , Type: "C17" , Description: "BOEING C-17A Globemaster III" , Military: true , Overhead: true , AltitudeFt: 4500 , FromDeg: 270 } , flights.Takeoff{},
			"Military :: Boeing C-17A Globemaster III :: 05-5139\nIn about 40 seconds, passing over Home\nFrom the west at 4,500 ft\nTakeoff not known\nFlight RCH123",
		},
		"military without a type name": {
			models.FlyoverAlert{ Name: "055139" , Registration: "05-5139" , Type: "C17" , Military: true , Overhead: true } , flights.Takeoff{},
			"Military :: Transport Jet C17 :: 05-5139\nIn about 40 seconds, passing over Home\nFrom the north at 0 ft\nTakeoff not known",
		},
		"chosen": {
			models.FlyoverAlert{ Name: "N51580" , Registration: "N51580" , Type: "C172" , Description: "CESSNA 172 Skyhawk" , DistanceM: 6759 , AltitudeFt: 3728 , FromDeg: 270 , PlaneAlertID: "p" , PlaneAlertName: "Big {zone}" } , flights.Takeoff{ Airport: dayton , At: now.Add( -9 * time.Minute ) , Estimated: true },
			"Cessna 172 Skyhawk :: N51580\n4.2 mi from Home\nTo the west at 3,700 ft\nTook off about 9 minutes ago from Dayton Moraine Air Park (I73)\nFrom your alert \"Big {zone}\"",
		},
		"nothing known": {
			models.FlyoverAlert{ Hex: "~28c8c6" , Name: "~28C8C6" , Overhead: true } , flights.Takeoff{},
			"Unknown Aircraft :: ~28C8C6\nIn about 40 seconds, passing over Home\nFrom the north at 0 ft\nTakeoff not known",
		},
	} {
		each.alert.ZoneName , each.alert.PassAt = "Home" , now.Add( 40 * time.Second )
		title , body := Text( words , &each.alert , each.takeoff , models.UnitsUS , now )
		if got := title + "\n" + body; got != each.want { t.Errorf( "%s:\n%s\n\nnot\n\n%s" , name , got , each.want ) }
	}
}

func TestATakeoffThatIsHalfKnown( t *testing.T ) {
	words , now := realWords( t ) , time.Now()
	if line := takeoffText( words , flights.Takeoff{ At: now.Add( -12 * time.Hour ) } , now ); line != "Took off 12 hours ago, airport not known" { t.Fatal( line ) }
	if line := takeoffText( words , flights.Takeoff{ Airport: &flights.Airport{ Code: "I69" , Name: "Clermont" } } , now ); line != "Took off from Clermont (I69)" { t.Fatal( line ) }
}

func TestALengthOfTime( t *testing.T ) {
	words := realWords( t )
	for length , want := range map[ time.Duration ]string{
		-time.Minute: "1 minute" , 10 * time.Second: "1 minute" , 28 * time.Minute: "28 minutes" , time.Hour: "1 hour",
		61 * time.Minute: "1 hour, 1 minute" , 109 * time.Minute: "1 hour, 49 minutes" , 271 * time.Minute: "4 hours, 31 minutes",
	} {
		if got := lengthText( words , length ); got != want { t.Errorf( "%s: %s, not %s" , length , got , want ) }
	}
}

func TestTheCityIsNotSaidTwice( t *testing.T ) {
	lambert := &flights.Airport{ Code: "KSTL" , IATA: "STL" , Name: "St. Louis Lambert International Airport" , City: "St Louis" }
	if line := takeoffText( realWords( t ) , flights.Takeoff{ Airport: lambert } , time.Now() ); line != "Took off from St. Louis Lambert International Airport (STL)" { t.Fatal( line ) }
}

func TestTitleCase( t *testing.T ) {
	for text , want := range map[ string ]string{
		"BOMBARDIER Regional Jet CRJ-900":  "Bombardier Regional Jet CRJ-900",
		"EMBRAER ERJ-170-200 (long wing)":  "Embraer ERJ-170-200 (Long Wing)",
		"MCDONNELL-DOUGLAS MD-88":          "McDonnell-Douglas MD-88",
		"AIRBUS HELICOPTERS EC-130":        "Airbus Helicopters EC-130",
		"PIPER PA-28-140/150/160/180":      "Piper PA-28-140/150/160/180",
		"ATR 72":                           "ATR 72",
		"Fighter or jet trainer":           "Fighter or Jet Trainer",
		"Four-engine propeller plane":      "Four-Engine Propeller Plane",
	} {
		if got := titleCase( text ); got != want { t.Errorf( "%s, not %s" , got , want ) }
	}
}

func TestTheTextOfAnAirportAlert( t *testing.T ) {
	words , now := realWords( t ) , time.Now()
	from := flights.Takeoff{ Airport: &flights.Airport{ Code: "KDEN" , IATA: "DEN" , Name: "Denver International" } }
	const first , last = "Boeing 737 :: N1\n" , "\nFlight SWA1\nFrom your alert \"DAY\""
	for _ , each := range []struct { event string; lands_in time.Duration; overhead bool; want string }{
		{ "landing" , 4 * time.Minute , false , "Landing at Dayton (DAY)\n4.2 mi to the west at 3,700 ft\nTook off from Denver International (DEN)" },
		{ "landing" , time.Minute , true , "Landing at Dayton (DAY)\nOver the airport at 3,700 ft\nTook off from Denver International (DEN)" },
		{ "takeoff" , 0 , false , "Just took off from Dayton (DAY)\n4.2 mi to the west at 3,700 ft" },
		{ "near" , 0 , false , "4.2 mi from Dayton (DAY)\nTo the west at 3,700 ft\nTook off from Denver International (DEN)" },
		{ "inbound" , 80 * time.Minute , false , "On its way to Dayton (DAY), landing in about 1 hour, 20 minutes\n4.2 mi to the west at 3,700 ft\nTook off from Denver International (DEN)" },
		{ "inbound" , 0 , false , "On its way to Dayton (DAY)\n4.2 mi to the west at 3,700 ft\nTook off from Denver International (DEN)" },
	} {
		alert := &models.FlyoverAlert{ Name: "SWA1" , Registration: "N1" , Description: "BOEING 737" , ZoneName: "Dayton (DAY)" , DistanceM: 6759 , AltitudeFt: 3728 , FromDeg: 270 , Overhead: each.overhead , PlaneAlertID: "p" , PlaneAlertName: "DAY" , Event: each.event , PassAt: now }
		if each.lands_in > 0 { alert.LandsAt = now.Add( each.lands_in ) }
		title , body := Text( words , alert , from , models.UnitsUS , now )
		if got := title + "\n" + body; got != first + each.want + last { t.Errorf( "%s:\n%s" , each.event , got ) }
	}
}
