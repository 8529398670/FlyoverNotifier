package flights

import (
	http "net/http"
	httptest "net/http/httptest"
	testing "testing"
	time "time"

	adsb "flyovernotifier/server/adsb"
	geo "flyovernotifier/server/geo"
)

func TestOnlyAClimbIsATakeoff( t *testing.T ) {
	for name , each := range map[ string ]struct {
		feet []float64
		want bool
	}{
		"nothing heard":     { nil , false },
		"heard once":        { []float64{ 1100 } , false },
		"climbing":          { []float64{ 1100 , 1500 , 2300 } , true },
		"passing by":        { []float64{ 1100 , 1200 , 1100 , 1000 } , false },
		"landing":           { []float64{ 2200 , 1700 , 1100 } , false },
		"landed, then left": { []float64{ 1800 , 1100 , 2900 } , false },
		"climbing later":    { []float64{ 1100 , 1100 , 1100 , 1100 , 1100 , 1100 , 3000 } , false },
	} {
		heard := []adsb.Heard{}
		for index , feet := range each.feet {
			one := adsb.Heard{ AltitudeFt: feet , HasAltitude: true }
			one.At = now.Add( time.Duration( index ) * time.Minute )
			heard = append( heard , one )
		}
		if got := climbedAway( heard ); got != each.want { t.Errorf( "%s: %v" , name , got ) }
	}
}

func TestWhatWasSeenFillsInTheFlight( t *testing.T ) {
	places := daytonPlaces( t )
	day , mgy := &places[ 0 ].Airport , &places[ 2 ].Airport
	seen := adsb.Departure{ Point: mgy.Point , At: now.Add( -20 * time.Minute ) , AltitudeFt: 1300 }
	cruising := placed( day.Point , 180 , 12 , 3500 , 90 , 0 )
	landing := placed( day.Point , 90 , 6 , 2900 , 270 , -750 )

	flight := observed( Flight{} , places , cruising , seen , true , false , now )
	if flight.Origin == nil || flight.Origin.Ident != "KMGY" || flight.Destination != nil || flight.DepartedAt.Equal( seen.At ) == false { t.Fatalf( "only the takeoff: %+v" , flight ) }

	flight = observed( Flight{} , places , landing , adsb.Departure{} , false , false , now )
	if flight.Origin != nil || flight.Destination == nil || flight.Destination.Ident != "KDAY" { t.Fatalf( "only the landing: %+v" , flight ) }
	if left := flight.LandsAt.Sub( now ); left < 2 * time.Minute || left > 3 * time.Minute { t.Fatalf( "lands in %s" , left ) }

	// A published route stays when nothing seen speaks against it.
	published := Flight{ Origin: &ohare , Destination: &boston , DepartedAt: now.Add( -time.Hour ) , DepartedEstimated: true }
	if flight = observed( published , places , landing , adsb.Departure{} , false , false , now ); flight != published { t.Fatalf( "published: %+v" , flight ) }
	// It took off somewhere else, so neither end of the route is right.
	if flight = observed( published , places , cruising , seen , true , false , now ); flight.Origin.Ident != "KMGY" || flight.Destination != nil || flight.DepartedEstimated { t.Fatalf( "wrong route: %+v" , flight ) }
}

func TestTheSecondSourceIsAskedOnce( t *testing.T ) {
	asked := 0
	server := httptest.NewServer( http.HandlerFunc( func( reply http.ResponseWriter , request *http.Request ) {
		asked++
		if request.URL.Path != "/callsign/ENY3747" {
			reply.WriteHeader( http.StatusNotFound )
			return
		}
		reply.Write( []byte( `{"response":{"flightroute":{"origin":{"icao_code":"KORD","latitude":41.9786,"longitude":-87.9048},"destination":{"icao_code":"KDEN","latitude":39.8617,"longitude":-104.673}}}}` ) )
	} ) )
	defer server.Close()
	origins := NewOrigins( nil , nil , nil , nil )
	for range 2 {
		if found := origins.second( server.URL , "ENY3747" ); len( found ) != 2 || found[ 1 ].Code != "KDEN" { t.Fatalf( "%+v" , found ) }
		if found := origins.second( server.URL , "ENY9" ); found != nil { t.Fatalf( "%+v" , found ) }
	}
	if asked != 2 { t.Fatalf( "asked %d times" , asked ) }
}

func TestAnAirlinerDoesNotLandAtAPrivateStrip( t *testing.T ) {
	strip := place{ Airport: Airport{ Point: geo.Point{ Lat: 40 , Lon: -83 } , Code: "7B4" , Ident: "7B4" , ElevationFt: 900 } , closer: -privateM }
	coming := placed( strip.Point , 90 , 6 , 2900 , 270 , -750 )
	for callsign , lands := range map[ string ]bool{ "SWA295": false , "N901WS": true } {
		coming.Flight = callsign
		flight := observed( Flight{} , []place{ strip } , coming , adsb.Departure{} , false , false , now )
		if ( flight.Destination != nil ) != lands { t.Errorf( "%s: %+v" , callsign , flight ) }
	}
}
