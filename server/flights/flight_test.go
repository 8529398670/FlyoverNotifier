package flights

import (
	http "net/http"
	httptest "net/http/httptest"
	testing "testing"
	time "time"

	adsb "flyovernotifier/server/adsb"
	geo "flyovernotifier/server/geo"
)

var (
	ohare  = Airport{ Point: geo.Point{ Lat: 41.9786 , Lon: -87.9048 } , Code: "KORD" , ElevationFt: 672 }
	denver = Airport{ Point: geo.Point{ Lat: 39.8617 , Lon: -104.673 } , Code: "KDEN" , ElevationFt: 5431 }
	boston = Airport{ Point: geo.Point{ Lat: 42.3643 , Lon: -71.0052 } , Code: "KBOS" , ElevationFt: 20 }
	now    = time.Date( 2026 , 12 , 16 , 12 , 0 , 0 , 0 , time.UTC )
)

// overIowa is an airliner between O'Hare and Denver.
func overIowa( track float64 ) ( aircraft *adsb.Aircraft ) {
	aircraft = &adsb.Aircraft{ Hex: "abc123" , Flight: "ENY3747" , Lat: 41 , Lon: -96 , TrackDeg: track , SpeedKt: 430 , HasVector: true , AltitudeFt: 35000 , HasAltitude: true }
	return
}

func TestTheLegBeingFlownIsPicked( t *testing.T ) {
	there_and_back := []Airport{ ohare , denver , ohare }
	west := Work( overIowa( 265 ) , there_and_back , adsb.Departure{} , false , now )
	if west.Origin == nil || west.Origin.Code != "KORD" || west.Destination.Code != "KDEN" { t.Fatalf( "%+v" , west ) }
	if west.DepartedEstimated == false || west.DepartedAt.Before( now ) == false { t.Fatalf( "%+v" , west ) }
	if left := west.LandsAt.Sub( now ); left < 50 * time.Minute || left > 80 * time.Minute { t.Fatalf( "lands in %s" , left ) }
	east := Work( overIowa( 85 ) , there_and_back , adsb.Departure{} , false , now )
	if east.Origin == nil || east.Origin.Code != "KDEN" || east.Destination.Code != "KORD" { t.Fatalf( "%+v" , east ) }
}

func TestARouteItIsNotFlyingIsLeftOut( t *testing.T ) {
	if flight := Work( overIowa( 265 ) , []Airport{ boston , ohare } , adsb.Departure{} , false , now ); flight.Origin != nil || flight.LandsAt.IsZero() == false { t.Fatalf( "%+v" , flight ) }
	// Seen taking off somewhere else: the route is wrong, the time is not.
	first := adsb.Departure{ Point: geo.Point{ Lat: 42.95 , Lon: -87.9 } , At: now.Add( -time.Hour ) , AltitudeFt: 1000 , Climbed: true }
	flight := Work( overIowa( 265 ) , []Airport{ ohare , denver } , first , true , now )
	if flight.Origin != nil || flight.DepartedAt.Equal( first.At ) == false || flight.DepartedEstimated { t.Fatalf( "%+v" , flight ) }
}

func TestAFirstReportInMidFlightIsNotATakeoff( t *testing.T ) {
	route := []Airport{ denver , ohare }
	high := adsb.Departure{ Point: geo.Point{ Lat: 40 , Lon: -102 } , At: now.Add( -time.Minute ) , AltitudeFt: 35000 }
	if flight := Work( overIowa( 85 ) , route , high , true , now ); flight.DepartedEstimated == false { t.Fatalf( "%+v" , flight ) }
	// High above the sea, but low over Denver.
	takeoff := adsb.Departure{ Point: denver.Point , At: now.Add( -time.Hour ) , AltitudeFt: 5000 }
	if flight := Work( overIowa( 85 ) , route , takeoff , true , now ); flight.DepartedEstimated || flight.DepartedAt.Equal( takeoff.At ) == false { t.Fatalf( "%+v" , flight ) }
}

func TestOnTheGroundThereAreNoTimes( t *testing.T ) {
	parked := overIowa( 0 )
	parked.Lat , parked.Lon , parked.OnGround = ohare.Lat , ohare.Lon , true
	if flight := Work( parked , []Airport{ ohare , denver } , adsb.Departure{} , false , now ); flight.Origin == nil || flight.DepartedAt.IsZero() == false || flight.LandsAt.IsZero() == false { t.Fatalf( "%+v" , flight ) }
}

func TestRoutesAreReadOnceAndUnknownOnesAreNone( t *testing.T ) {
	asked := map[ string ]int{}
	server := httptest.NewServer( http.HandlerFunc( func( reply http.ResponseWriter , request *http.Request ) {
		asked[ request.URL.Path ]++
		switch request.URL.Path {
		case "/routes/schema-01/E/ENY-all.csv":
			reply.Write( []byte( "Callsign,Code,Number,AirlineCode,AirportCodes\nENY3747,ENY,3747,ENY,KORD-KDEN\nENY1,ENY,1,ENY,KORD-../x\n" ) )
		case "/airports/schema-01/K/KO.csv":
			reply.Write( []byte( "KORD,\"O'Hare, Chicago\",KORD,ORD,Chicago,US,41.9786,-87.9048,672\n" ) )
		case "/airports/schema-01/K/KD.csv":
			reply.Write( []byte( "KDEN,Denver International,KDEN,DEN,Denver,US,39.8617,-104.673,5431\n" ) )
		default:
			reply.WriteHeader( http.StatusNotFound )
		}
	} ) )
	defer server.Close()
	routes := NewRoutes()
	for range 2 {
		if found := routes.Find( server.URL + "/" , "ENY3747" ); len( found ) != 2 || found[ 0 ].City != "Chicago" || found[ 1 ].IATA != "DEN" { t.Fatalf( "%+v" , found ) }
	}
	for _ , callsign := range []string{ "ENY9" , "ENY1" , "ZZZ1" , "ZZZ2" , "N123AB" , "../X1" , "" } {
		if found := routes.Find( server.URL , callsign ); found != nil { t.Fatalf( "%s: %+v" , callsign , found ) }
	}
	if routes.Find( "" , "ENY3747" ) != nil { t.Fatal( "it is switched off" ) }
	for path , times := range asked {
		if times != 1 { t.Fatalf( "%s was read %d times" , path , times ) }
	}
}
