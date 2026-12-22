package flights

import (
	http "net/http"
	httptest "net/http/httptest"
	testing "testing"

	adsb "flyovernotifier/server/adsb"
	geo "flyovernotifier/server/geo"
)

const someAirports = `"id","ident","type","name","latitude_deg","longitude_deg","elevation_ft","municipality","icao_code","iata_code","gps_code","local_code"
1,"KFTY","medium_airport","Fulton County Airport",33.7791,-84.5214,841,"Atlanta","KFTY","FTY","KFTY","FTY"
2,"GA99","small_airport","Someone's Strip",33.7800,-84.5000,900,"Atlanta","","","GA99","GA99"
3,"US-1","heliport","A Hospital",33.9000,-84.5000,1000,"Atlanta","","","","1GA1"
4,"I69","small_airport","Clermont County Airport",39.0784,-84.2102,843,"Batavia","","","I69","I69"
5,"KOLD","closed","Gone",40.0,-84.0,843,"Nowhere","","","",""
6,"KHIGH","large_airport","Denver",39.8617,-104.673,5431,"Denver","KDEN","DEN","KDEN","DEN"
`

func TestTheNearestAirport( t *testing.T ) {
	asked := 0
	server := httptest.NewServer( http.HandlerFunc( func( reply http.ResponseWriter , _ *http.Request ) {
		asked++
		reply.Write( []byte( someAirports ) )
	} ) )
	defer server.Close()
	airports := NewAirports()
	for name , each := range map[ string ]struct {
		lat , lon , feet float64
		helicopter       bool
		want             string
	}{
		"beside a private strip":     { 33.7795 , -84.508 , 1500 , false , "KFTY" },
		"too high":                   { 33.7791 , -84.5214 , 5000 , false , "" },
		"too far":                    { 33.70 , -84.40 , 1000 , false , "" },
		"a small field":              { 39.08 , -84.21 , 997 , false , "I69" },
		"high above the sea":         { 39.86 , -104.67 , 6500 , false , "KDEN" },
		"a helicopter from a pad":    { 33.9001 , -84.5 , 1100 , true , "1GA1" },
		"a plane over a pad":         { 33.9001 , -84.5 , 1100 , false , "" },
		"no height, right there":  { 39.08 , -84.21 , adsb.UnknownHeight , false , "I69" },
		"no height, further off": { 39.11 , -84.21 , adsb.UnknownHeight , false , "" },
		"a closed field":             { 40 , -84 , 900 , false , "" },
	} {
		got := ""
		if found := airports.Nearest( server.URL , geo.Point{ Lat: each.lat , Lon: each.lon } , each.feet , each.helicopter ); found != nil { got = found.Code }
		if got != each.want { t.Errorf( "%s: %q, not %q" , name , got , each.want ) }
	}
	places := airports.Held( server.URL )
	if near := around( places , geo.Point{ Lat: 34 , Lon: -84.3 } ); near == nil || near.City != "Atlanta" { t.Errorf( "%+v" , near ) }
	if near := around( places , geo.Point{ Lat: 39.08 , Lon: -84.21 } ); near != nil { t.Errorf( "a small field says little: %+v" , near ) }
	if asked != 1 { t.Fatalf( "read %d times" , asked ) }
	if airports.Nearest( "" , geo.Point{ Lat: 39.08 , Lon: -84.21 } , 997 , false ) != nil { t.Fatal( "it is switched off" ) }
}
