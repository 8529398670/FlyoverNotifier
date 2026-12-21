package flights

import (
	context "context"
	json "encoding/json"
	io "io"
	http "net/http"
	strings "strings"
	time "time"

	adsb "flyovernotifier/server/adsb"
	config "flyovernotifier/server/config"
	geo "flyovernotifier/server/geo"
)

// originTimeout is the longest an alert waits to say where its aircraft took
// off.
const originTimeout = 8 * time.Second

const (
	// An aircraft that rises climbLeastFt within climbWithin of being first
	// heard, without first sinking climbDipFt, was taking off.
	climbWithin  = 5 * time.Minute
	climbLeastFt = 700
	climbDipFt   = 200
)

// Origins finds where one aircraft took off. It is asked only about aircraft
// someone is being alerted to.
type Origins struct {
	feed     *adsb.Feed
	routes   *Routes
	airports *Airports
	settings *config.Holder
	client   *http.Client
}

func NewOrigins( feed *adsb.Feed , routes *Routes , airports *Airports , settings *config.Holder ) ( origins *Origins ) {
	origins = &Origins{ feed: feed , routes: routes , airports: airports , settings: settings , client: &http.Client{ Timeout: lookTimeout } }
	return
}

// Warm reads the list of airports, so the first alert does not wait for it.
func ( origins *Origins ) Warm() {
	flyover := origins.settings.Get().Flyover
	if flyover.Enabled { origins.airports.Load( flyover.AirportsURL ) }
}

// Takeoff is where and when an aircraft took off. Airport is nil and At zero
// when not known, each on its own.
type Takeoff struct {
	Airport *Airport
	At      time.Time
	// Estimated is an At worked back from the distance flown, not seen.
	Estimated bool
}

// Find is where and when the aircraft took off, as far as anything says so in
// time.
func ( origins *Origins ) Find( hex string , choice adsb.Choice , helicopter bool ) ( takeoff Takeoff ) {
	answer := make( chan Takeoff , 1 )
	go func() { answer <- origins.find( hex , choice , helicopter ) }()
	select {
	case takeoff = <-answer:
	case <-time.After( originTimeout ):
	}
	return
}

// find asks the surest first: where the flight was first seen, by OpenSky and
// then by any other source, and then the published routes.
func ( origins *Origins ) find( hex string , choice adsb.Choice , helicopter bool ) ( takeoff Takeoff ) {
	var aircraft *adsb.Aircraft
	for _ , each := range origins.feed.Aircraft( choice ) {
		if each.Hex == hex { aircraft = &each }
	}
	if aircraft == nil { return }
	settings := origins.settings.Get().Flyover
	first , seen , _ := origins.feed.Flown( aircraft , choice )
	if seen {
		if airport := origins.airports.Nearest( settings.AirportsURL , first.Point , first.AltitudeFt , helicopter ); airport != nil {
			takeoff = Takeoff{ Airport: airport , At: first.At }
			return
		}
	}
	// Where this server first heard it says nothing when OpenSky saw it before.
	if heard := origins.feed.Heard( hex , choice , time.Time{} ); seen == false && climbedAway( heard ) {
		if airport := origins.airports.Nearest( settings.AirportsURL , heard[ 0 ].Point , heard[ 0 ].AltitudeFt , helicopter ); airport != nil {
			takeoff = Takeoff{ Airport: airport , At: heard[ 0 ].At }
			return
		}
	}
	flight := Work( aircraft , origins.routes.Find( settings.RoutesURL , aircraft.Flight ) , first , seen , time.Now() )
	if flight.Origin == nil { flight = Work( aircraft , origins.second( settings.RoutesBackupURL , aircraft.Flight ) , first , seen , time.Now() ) }
	takeoff = Takeoff{ flight.Origin , flight.DepartedAt , flight.DepartedEstimated }
	return
}

// climbedAway is whether the first reports are of a takeoff: an aircraft first
// heard low beside an airport may as well be landing there or passing by.
func climbedAway( heard []adsb.Heard ) ( result bool ) {
	if len( heard ) == 0 || heard[ 0 ].HasAltitude == false { return }
	for _ , each := range heard[ 1: ] {
		if each.At.Sub( heard[ 0 ].At ) > climbWithin { break }
		if each.HasAltitude == false { continue }
		if each.AltitudeFt < heard[ 0 ].AltitudeFt - climbDipFt { return }
		if each.AltitudeFt >= heard[ 0 ].AltitudeFt + climbLeastFt {
			result = true
			return
		}
	}
	return
}

type backupAirport struct {
	ICAO      string  `json:"icao_code"`
	IATA      string  `json:"iata_code"`
	Name      string  `json:"name"`
	City      string  `json:"municipality"`
	Elevation float64 `json:"elevation"`
	Lat       float64 `json:"latitude"`
	Lon       float64 `json:"longitude"`
}

func ( from *backupAirport ) airport() ( airport Airport ) {
	airport = Airport{ Point: geo.Point{ Lat: from.Lat , Lon: from.Lon } , Code: from.ICAO , IATA: from.IATA , Name: from.Name , City: from.City , ElevationFt: from.Elevation }
	return
}

// second asks adsbdb for the route of a callsign. Only the callsign is sent.
func ( origins *Origins ) second( base string , callsign string ) ( airports []Airport ) {
	if base == "" || airlineFlight.MatchString( callsign ) == false { return }
	ctx , cancel := context.WithTimeout( context.Background() , lookTimeout )
	defer cancel()
	request , err := http.NewRequestWithContext( ctx , http.MethodGet , strings.TrimRight( base , "/" ) + "/callsign/" + callsign , nil )
	if err != nil { return }
	request.Header.Set( "User-Agent" , "flyover-notifier" )
	response , err := origins.client.Do( request )
	if err != nil { return }
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK { return }
	answer := struct {
		Response struct {
			Route struct {
				Origin      backupAirport `json:"origin"`
				Destination backupAirport `json:"destination"`
			} `json:"flightroute"`
		} `json:"response"`
	}{}
	if json.NewDecoder( io.LimitReader( response.Body , maxFileBytes ) ).Decode( &answer ) != nil { return }
	from , to := answer.Response.Route.Origin.airport() , answer.Response.Route.Destination.airport()
	if from.Code == "" || to.Code == "" || from.Point.Valid() == false || to.Point.Valid() == false { return }
	airports = []Airport{ from , to }
	return
}
