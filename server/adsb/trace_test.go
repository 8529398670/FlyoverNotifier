package adsb

import (
	strings "strings"
	testing "testing"
	time "time"

	models "flyovernotifier/server/models"
)

func TestATraceBeginsWithTheLastFlight( t *testing.T ) {
	for name , each := range map[ string ]struct {
		places string
		at     int64
		feet   float64
		points int
	}{
		"left the ground":    { `[0,41,-87,"ground",5,90,0],[60,41,-87.1,"ground",9,90,0],[90,41,-87.2,900,90,90,0],[95,41,-87.21,1000,90,90,0]` , 1060 , 0 , 3 },
		"a leg guessed at":   { `[0,41,-87,1700,90,90,0],[14,41,-87.1,1700,90,90,6]` , 1000 , 1700 , 2 },
		"a leg before":       { `[0,41,-87,9000,300,90,0],[60,41,-86,9000,300,90,0],[9000,41,-87,1400,90,90,3],[9010,41,-87.1,1500,90,120,0]` , 10000 , 1400 , 2 },
		"down for a while":   { `[0,41,-87,1400,60,90,0],[3000,41,-87.05,1500,60,90,1],[3010,41,-87.06,1600,60,90,0]` , 4000 , 1500 , 2 },
		"no height":          { `[0,41,-87,null,60,90,5],[10,41,-87.1,1500,60,90,0]` , 1000 , UnknownHeight , 2 },
		"a gap in one leg":   { `[0,41,-87,1400,60,90,0],[3000,41,-88,1500,60,90,1]` , 1000 , 1400 , 2 },
		"landed":             { `[0,41,-87,1400,60,90,0],[60,41,-87.1,"ground",60,90,0]` , 0 , 0 , 0 },
		"malformed":          { `[0],["x",1,2,3,4,5,6],[1,999,0,1,2,3,0]` , 0 , 0 , 0 },
	} {
		body := `{"timestamp":1000,"trace":[` + each.places + `]}`
		departure , path , found := parseTrace( strings.NewReader( body ) , time.Unix( 1000 , 0 ) )
		if found != ( each.points > 0 ) || len( path ) != each.points { t.Fatalf( "%s: %v %+v" , name , found , path ) }
		if found && ( departure.At.Unix() != each.at || departure.AltitudeFt != each.feet || path[ 0 ].At != departure.At ) { t.Fatalf( "%s: %+v" , name , departure ) }
	}
	for places , want := range map[ string ]bool{
		`[0,41,-87,"ground",5,90,0],[9,41,-87.1,900,90,90,0,0]`: true,
		`[0,41,-87,1400,60,90,2,960],[9,41,-87.1,1500,60,90,0,0]`: true,
		`[0,41,-87,1400,60,90,2,0],[60,41,-87.1,2200,60,90,0,0]`: true,
		`[0,41,-87,1400,60,90,2,0],[60,41,-87.1,1500,60,90,0,900]`: false,
		`[0,41,-87,1400,60,90,2,0],[900,41,-87.1,9000,60,90,0,0]`: false,
	} {
		if departure , _ , _ := parseTrace( strings.NewReader( `{"timestamp":1000,"trace":[` + places + `]}` ) , time.Unix( 1000 , 0 ) ); departure.Climbed != want { t.Fatalf( "%s: %+v" , places , departure ) }
	}
	old := `{"timestamp":1000,"trace":[[0,41,-87,1400,60,90,0]]}`
	if _ , _ , found := parseTrace( strings.NewReader( old ) , time.Unix( 1000 , 0 ).Add( traceGap + time.Second ) ); found { t.Fatal( "a trace that ended long ago is of another flight" ) }
}

func TestATraceIsAskedForOnceAndOnlyWhenNeeded( t *testing.T ) {
	feed , control , fake := testFeed( t )
	plane := &Aircraft{ Hex: "abc123" , Flight: "N1" , SeenAt: time.Now() }
	for range 3 { feed.Flown( plane , Choice{} , never ) }
	if fake.count( "trace:" ) != 1 { t.Fatalf( "%v" , fake.asked ) }

	feed.tracks.known[ departureID{ "def456" , "N2" } ] = departureAnswer{ found: true , asked: time.Now() , until: time.Now().Add( time.Hour ) }
	feed.Flown( &Aircraft{ Hex: "def456" , Flight: "N2" , SeenAt: time.Now() } , Choice{} , func( Departure ) bool { return true } )
	feed.Traced( &Aircraft{ Hex: "~abc123" } , time.Now() )
	models.SetSourceEnabled( control , SourceADSBLol , false )
	feed.Traced( &Aircraft{ Hex: "fff456" } , time.Now() )
	if fake.count( "trace:" ) != 1 { t.Fatalf( "asked when it need not or may not: %v" , fake.asked ) }
	models.SetSourceEnabled( control , SourceADSBLol , true )

	daily := FindSource( SourceADSBLol ).DailyLimit( false )
	if ok , err := models.SpendSource( control , 0 , SourceADSBLol , daily / trackShare - 1 , daily , time.Now() ); ok == false || err != nil { t.Fatal( ok , err ) }
	feed.Traced( &Aircraft{ Hex: "aaa456" } , time.Now() )
	if fake.count( "trace:" ) != 1 { t.Fatalf( "the half kept for positions was spent: %v" , fake.asked ) }
}
