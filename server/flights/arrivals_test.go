package flights

import (
	http "net/http"
	httptest "net/http/httptest"
	strings "strings"
	testing "testing"
	time "time"

	adsb "flyovernotifier/server/adsb"
	config "flyovernotifier/server/config"
	geo "flyovernotifier/server/geo"
)

// Dayton, with the air base, a small field and a hospital near it.
const daytonAirports = `"id","ident","type","name","latitude_deg","longitude_deg","elevation_ft","municipality","icao_code","iata_code","gps_code","local_code"
1,"KDAY","large_airport","James M Cox Dayton International Airport",39.902401,-84.219398,1009,"Dayton","KDAY","DAY","KDAY","DAY"
2,"KFFO","large_airport","Wright-Patterson Air Force Base",39.826099,-84.048302,823,"Dayton","KFFO","FFO","KFFO","FFO"
3,"KMGY","small_airport","Dayton-Wright Brothers Airport",39.589001,-84.224899,957,"Dayton","KMGY","MGY","KMGY","MGY"
4,"OH-1","heliport","Dayton Hospital",39.90,-84.21,1000,"Dayton","","","","1OH1"
5,"KDAN","medium_airport","Danville Regional Airport",36.572899,-79.336098,571,"Danville","KDAN","DAN","KDAN","DAN"
6,"KDAB","large_airport","Daytona Beach International Airport",29.18255,-81.059464,34,"Daytona Beach","KDAB","DAB","KDAB","DAB"
`

func daytonPlaces( t *testing.T ) ( places []place ) {
	t.Helper()
	places , err := parsePlaces( strings.NewReader( daytonAirports ) )
	if err != nil { t.Fatal( err ) }
	return
}

// placed is an aircraft that many miles from a place in that direction.
func placed( from geo.Point , toward float64 , miles float64 , feet float64 , track float64 , fpm float64 ) ( aircraft *adsb.Aircraft ) {
	point := geo.Move( from , toward , miles * geo.MetersPerNm )
	aircraft = &adsb.Aircraft{ Hex: "a1" , Lat: point.Lat , Lon: point.Lon , AltitudeFt: feet , HasAltitude: true , HasVector: true , SpeedKt: 150 , TrackDeg: track , RateFpm: fpm , SeenAt: time.Now() }
	return
}

func TestWhereAnAircraftIsLanding( t *testing.T ) {
	places := daytonPlaces( t )
	day , ffo := places[ 0 ].Point , places[ 1 ].Point
	for name , each := range map[ string ]struct { aircraft *adsb.Aircraft; want string }{
		"6 miles out from the east":       { placed( day , 90 , 6 , 2900 , 270 , -750 ) , "KDAY" },
		"2 miles out from the west":       { placed( day , 270 , 2 , 1650 , 90 , -700 ) , "KDAY" },
		"over the threshold":              { placed( day , 90 , 0.8 , 1150 , 270 , -600 ) , "KDAY" },
		"to the air base":                 { placed( ffo , 50 , 5 , 2400 , 230 , -750 ) , "KFFO" },
		// Its line goes on to the other airport.
		"to the air base, in line with both": { placed( ffo , 119 , 5 , 2450 , 299 , -750 ) , "KFFO" },
		"level overhead":                  { placed( day , 90 , 3 , 3000 , 270 , 0 ) , "" },
		"high and coming down":            { placed( day , 90 , 5 , 9000 , 270 , -1500 ) , "" },
		"climbing out":                    { placed( day , 270 , 2 , 2500 , 270 , 1800 ) , "" },
		"going away and down":             { placed( day , 270 , 5 , 2500 , 270 , -700 ) , "" },
		"passing beside it":               { placed( day , 0 , 5 , 2900 , 90 , -700 ) , "" },
	} {
		got := ""
		if found := landingAt( places , each.aircraft ); found != nil { got = found.Ident }
		if got != each.want { t.Errorf( "%s: %q, not %q" , name , got , each.want ) }
	}
	parked := placed( day , 0 , 0 , 1000 , 0 , -300 )
	parked.OnGround = true
	if landingAt( places , parked ) != nil { t.Error( "one on the ground is landing" ) }
}

func arrivalsOf( t *testing.T ) ( arrivals *Arrivals , holder *config.Holder ) {
	t.Helper()
	server := httptest.NewServer( http.HandlerFunc( func( reply http.ResponseWriter , request *http.Request ) {
		switch request.URL.Path {
		case "/list":
			reply.Write( []byte( daytonAirports ) )
		case "/routes/schema-01/J/JIA-all.csv":
			reply.Write( []byte( "Callsign,Code,Number,AirlineCode,AirportCodes\nJIA1,JIA,1,JIA,KDAY-KDEN-KDAY\n" ) )
		case "/airports/schema-01/K/KD.csv":
			reply.Write( []byte( "Code,Name,ICAO,IATA,Location,CountryISO2,Latitude,Longitude,AltitudeFeet\nKDAY,Dayton,KDAY,DAY,Dayton,US,39.9024,-84.2194,1009\nKDEN,Denver,KDEN,DEN,Denver,US,39.8617,-104.673,5431\n" ) )
		default:
			reply.WriteHeader( http.StatusNotFound )
		}
	} ) )
	t.Cleanup( server.Close )
	holder = config.NewStaticHolder( &config.Config{ Flyover: config.FlyoverSection{ Enabled: true , AirportsURL: server.URL + "/list" , RoutesURL: server.URL } } )
	airports := NewAirports()
	arrivals = NewArrivals( NewRoutes() , airports , holder )
	if airports.Held( "" ) != nil { t.Fatal( "it is switched off" ) }
	airports.Load( server.URL + "/list" )
	return
}

func TestWhereAnAircraftTookOff( t *testing.T ) {
	arrivals , _ := arrivalsOf( t )
	now := time.Now()
	day := geo.Point{ Lat: 39.902401 , Lon: -84.219398 }
	heard := func( ago time.Duration , feet float64 ) ( result adsb.Heard ) {
		result = adsb.Heard{ Fix: adsb.Fix{ Point: day , At: now.Add( -ago ) } , AltitudeFt: feet , HasAltitude: true }
		return
	}
	climbing := placed( day , 270 , 3 , 3200 , 270 , 2000 )
	climbing.SeenAt = now
	if from := arrivals.TookOffFrom( climbing , []adsb.Heard{ heard( time.Minute , 1300 ) } , false , now ); from == nil || from.Ident != "KDAY" { t.Fatalf( "%v" , from ) }
	for name , path := range map[ string ][]adsb.Heard{ "long ago": { heard( 20 * time.Minute , 1300 ) } , "first heard high": { heard( time.Minute , 4500 ) } , "never heard": nil } {
		if from := arrivals.TookOffFrom( climbing , path , false , now ); from != nil { t.Errorf( "%s: %v" , name , from ) }
	}
	coming := placed( day , 270 , 1 , 1100 , 90 , -700 )
	if from := arrivals.TookOffFrom( coming , []adsb.Heard{ heard( time.Minute , 1300 ) } , false , now ); from != nil { t.Errorf( "one that lands took off: %v" , from ) }
}

func TestWhereAnAircraftIsBoundFor( t *testing.T ) {
	arrivals , _ := arrivalsOf( t )
	now := time.Now()
	day := geo.Point{ Lat: 39.902401 , Lon: -84.219398 }
	ask := func( aircraft *adsb.Aircraft , flight string ) ( code string ) {
		t.Helper()
		aircraft.Flight = flight
		for try := 0; try < 200; try++ {
			bound , known := arrivals.BoundFor( aircraft , now )
			if known {
				if bound.Destination != nil { code = bound.Destination.Code }
				return
			}
			time.Sleep( 10 * time.Millisecond )
		}
		t.Fatal( "never looked up" )
		return
	}
	// placed says 150 knots, which is enough for a direction.
	if code := ask( placed( day , 270 , 200 , 30000 , 90 , 0 ) , "JIA1" ); code != "KDAY" { t.Errorf( "coming back: %q" , code ) }
	if code := ask( placed( day , 270 , 200 , 30000 , 270 , 0 ) , "JIA1" ); code != "KDEN" { t.Errorf( "going out: %q" , code ) }
	if code := ask( placed( day , 270 , 200 , 30000 , 90 , 0 ) , "JIA2" ); code != "" { t.Errorf( "no route: %q" , code ) }
	if code := ask( placed( day , 270 , 200 , 30000 , 90 , 0 ) , "N123AB" ); code != "" { t.Errorf( "not an airline: %q" , code ) }
}

func TestFindingAnAirport( t *testing.T ) {
	arrivals , holder := arrivalsOf( t )
	address := holder.Get().Flyover.AirportsURL
	for query , want := range map[ string ]string{
		 "kday": "KDAY" , "KFFO": "KFFO" , "ffo": "KFFO" , "wright patt": "KFFO" , "wright brothers": "KMGY" , "dayton": "KDAY KFFO KMGY KDAB" , "hospital": "" , "zzz": "" , " ": "",
	} {
		got := []string{}
		for _ , each := range arrivals.airports.Search( address , query , 8 ) { got = append( got , each.Ident ) }
		sorted := strings.Join( got , " " )
		// The two large ones are as good as each other here.
		if strings.HasPrefix( sorted , "KFFO KDAY" ) { sorted = "KDAY KFFO" + sorted[ 9: ] }
		if sorted != want { t.Errorf( "%s: %q, not %q" , query , sorted , want ) }
	}
	if len( arrivals.airports.Search( address , "dayton" , 2 ) ) != 2 { t.Error( "more than asked for" ) }
	if arrivals.airports.Named( address , "KDAY" ) == nil || arrivals.airports.Named( address , "OH-1" ) != nil || arrivals.airports.Named( address , "" ) != nil { t.Error( "by its ident" ) }
}
