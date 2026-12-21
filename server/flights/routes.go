// Package flights works out the flight an aircraft is making: the airports it
// goes between, when it left and when it should land.
//
//   - routes.go looks up the airports by callsign;
//   - flight.go picks the leg being flown, and estimates the times.
package flights

import (
	csv "encoding/csv"
	errors "errors"
	fmt "fmt"
	io "io"
	http "net/http"
	regexp "regexp"
	strconv "strconv"
	strings "strings"
	sync "sync"
	time "time"

	geo "flyovernotifier/server/geo"
)

const (
	// lookTimeout is short because someone is waiting for the answer.
	lookTimeout = 6 * time.Second
	// fileKept is how long a file is used before it is read again, and
	// fileMissed how long until one that could not be read is tried again.
	fileKept   = 24 * time.Hour
	fileMissed = 10 * time.Minute
	// filesMost bounds how many are held: an airline's is about 100 KB.
	filesMost = 300
	// maxFileBytes bounds one file.
	maxFileBytes = 8 * 1024 * 1024
)

// airlineFlight is a callsign made of an airline's three letters and a flight
// number. Anything else, such as a registration, has no published route.
var airlineFlight = regexp.MustCompile( `^[A-Z]{3}[0-9][0-9A-Z]{0,4}$` )

var airportCode = regexp.MustCompile( `^[A-Z0-9]{3,4}$` )

var errNoFile = errors.New( "the file could not be read" )

// Airport is one end of a flight.
type Airport struct {
	geo.Point
	// Code is the ICAO code, IATA the three letters on a ticket, if any.
	Code        string
	IATA        string
	// Ident is what the list of airports knows it by, the only one of these
	// every airport has to itself. Empty on one that came with a route.
	Ident       string
	Name        string
	City        string
	ElevationFt float64
}

// file is one CSV file by its first column.
type file struct {
	rows  map[ string ][]string
	until time.Time
}

// Routes looks flights up in a copy of the Virtual Radar Server standing data:
// one file of routes an airline, and one of airports for each two letters.
// Only the airline and those letters are in what it asks for. Files are held
// in memory.
type Routes struct {
	client *http.Client
	lock   sync.Mutex
	files  map[ string ]file
}

func NewRoutes() ( routes *Routes ) {
	routes = &Routes{ client: &http.Client{ Timeout: lookTimeout } , files: map[ string ]file{} }
	return
}

// Find is the airports a callsign is published as calling at, in order, at
// least two of them, or none when it is not known.
func ( routes *Routes ) Find( base string , callsign string ) ( airports []Airport ) {
	if base == "" || airlineFlight.MatchString( callsign ) == false { return }
	base = strings.TrimRight( base , "/" )
	row := routes.row( fmt.Sprintf( "%s/routes/schema-01/%s/%s-all.csv" , base , callsign[ :1 ] , callsign[ :3 ] ) , callsign )
	// Callsign, Code, Number, AirlineCode, AirportCodes.
	if len( row ) < 5 { return }
	codes := strings.Split( row[ 4 ] , "-" )
	if len( codes ) < 2 { return }
	found := []Airport{}
	for _ , code := range codes {
		if airportCode.MatchString( code ) == false { return }
		airport , ok := airportFrom( routes.row( fmt.Sprintf( "%s/airports/schema-01/%s/%s.csv" , base , code[ :1 ] , code[ :2 ] ) , code ) )
		if ok == false { return }
		found = append( found , airport )
	}
	airports = found
	return
}

// airportFrom reads Code, Name, ICAO, IATA, Location, CountryISO2, Latitude,
// Longitude, AltitudeFeet.
func airportFrom( row []string ) ( airport Airport , ok bool ) {
	if len( row ) < 9 { return }
	lat , lat_err := strconv.ParseFloat( row[ 6 ] , 64 )
	lon , lon_err := strconv.ParseFloat( row[ 7 ] , 64 )
	airport = Airport{ Point: geo.Point{ Lat: lat , Lon: lon } , Code: row[ 0 ] , IATA: row[ 3 ] , Name: row[ 1 ] , City: row[ 4 ] }
	airport.ElevationFt , _ = strconv.ParseFloat( row[ 8 ] , 64 )
	ok = lat_err == nil && lon_err == nil && airport.Point.Valid()
	return
}

// row is the line of a file that begins with name, nil for none.
func ( routes *Routes ) row( address string , name string ) ( row []string ) {
	routes.lock.Lock()
	held , known := routes.files[ address ]
	routes.lock.Unlock()
	if known == false || time.Now().After( held.until ) {
		rows , err := routes.read( address )
		switch {
		case err == nil:
			held = file{ rows , time.Now().Add( fileKept ) }
		default:
			// What was read before is still better than nothing.
			held.until = time.Now().Add( fileMissed )
		}
		routes.lock.Lock()
		if len( routes.files ) >= filesMost { routes.dropOldest() }
		routes.files[ address ] = held
		routes.lock.Unlock()
	}
	row = held.rows[ name ]
	return
}

func ( routes *Routes ) dropOldest() {
	oldest := ""
	for address , each := range routes.files {
		if oldest == "" || each.until.Before( routes.files[ oldest ].until ) { oldest = address }
	}
	delete( routes.files , oldest )
}

// read fetches a file. One that does not exist is an empty one.
func ( routes *Routes ) read( address string ) ( rows map[ string ][]string , err error ) {
	request , err := http.NewRequest( http.MethodGet , address , nil )
	if err != nil { return }
	request.Header.Set( "User-Agent" , "flyover-notifier" )
	response , err := routes.client.Do( request )
	if err != nil { return }
	defer response.Body.Close()
	rows = map[ string ][]string{}
	if response.StatusCode == http.StatusNotFound { return }
	if response.StatusCode != http.StatusOK {
		err = errNoFile
		return
	}
	reader := csv.NewReader( io.LimitReader( response.Body , maxFileBytes ) )
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true
	for {
		row , read_err := reader.Read()
		if errors.Is( read_err , io.EOF ) { return }
		if read_err != nil {
			err = read_err
			return
		}
		if len( row ) > 0 { rows[ row[ 0 ] ] = row }
	}
}
