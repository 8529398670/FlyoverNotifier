package flights

import (
	csv "encoding/csv"
	errors "errors"
	io "io"
	math "math"
	http "net/http"
	regexp "regexp"
	strconv "strconv"
	strings "strings"
	sync "sync"
	atomic "sync/atomic"
	time "time"

	geo "flyovernotifier/server/geo"
)

const (
	// listKept is how long the list of airports is used before it is read
	// again: airports seldom move.
	listKept = 7 * 24 * time.Hour
	// listTimeout is longer than for the routes: the list is about 12 MB.
	listTimeout  = time.Minute
	maxListBytes = 64 * 1024 * 1024
	// A first report this near an airport and this little above it was a
	// takeoff there. It is tighter than takeoffWithinM, which is for an
	// airport already known to be the right one.
	nearestWithinM  = 6000
	nearestWithinFt = 2000
	// The same for a helipad, which only helicopters use.
	padWithinM  = 1500
	padWithinFt = 600
	// The same for one first seen without a height.
	unsureWithinM = 2000
	// aroundM is how far a place may be from the town that says where it is.
	aroundM = 100000
	// largerM is how much nearer a bigger airport counts as, and privateM how
	// much further a private strip does: they are often side by side.
	largerM  = 3000
	mediumM  = 2000
	privateM = 2000
)

// privateCode is the shape of code the FAA gives to private fields: two
// digits and two letters in some order, such as 12OH or OH12.
var privateCode = regexp.MustCompile( `^([0-9]{2}[A-Z]{2}|[A-Z]{2}[0-9]{2}|[0-9][A-Z]{2}[0-9])$` )

// place is an airport of the list, with what choosing between them needs.
type place struct {
	Airport
	pad bool
	// closer is how much nearer than it is it counts as, in meters.
	closer float64
}

// Airports finds the airport nearest to a point, from a copy of the
// OurAirports list. The whole list is read, so where anyone is looking is
// never in what it asks for. It is held in memory.
type Airports struct {
	client *http.Client
	// reading is held for as long as the list is being read, lock only to look
	// at what is held.
	reading sync.Mutex
	renewing atomic.Bool
	lock   sync.Mutex
	places []place
	until  time.Time
}

func NewAirports() ( airports *Airports ) {
	airports = &Airports{ client: &http.Client{ Timeout: listTimeout } }
	return
}

// Load reads the list when it is not held or is old. Callers wait for one
// another, so it is read once.
func ( airports *Airports ) Load( address string ) ( places []place ) {
	if address == "" { return }
	airports.reading.Lock()
	defer airports.reading.Unlock()
	places , current := airports.held()
	if current { return }
	fresh , err := airports.read( address )
	airports.lock.Lock()
	defer airports.lock.Unlock()
	if err == nil {
		airports.places , airports.until = fresh , time.Now().Add( listKept )
	} else {
		// What was read before is still better than nothing.
		airports.until = time.Now().Add( fileMissed )
	}
	places = airports.places
	return
}

func ( airports *Airports ) held() ( places []place , current bool ) {
	airports.lock.Lock()
	defer airports.lock.Unlock()
	places , current = airports.places , time.Now().After( airports.until ) == false
	return
}

// Held is the list as it is now, for whoever cannot wait: none before it was
// first read. An old one is read again meanwhile.
func ( airports *Airports ) Held( address string ) ( places []place ) {
	if address == "" { return }
	places , current := airports.held()
	if current == false && airports.renewing.CompareAndSwap( false , true ) {
		go func() {
			defer airports.renewing.Store( false )
			airports.Load( address )
		}()
	}
	return
}

// Nearest is the airport something at that point and height above the sea had
// just taken off from, or nil when it was not near enough to one.
func ( airports *Airports ) Nearest( address string , point geo.Point , altitude_ft float64 , helicopter bool ) ( nearest *Airport ) {
	nearest = nearestOf( airports.Load( address ) , point , altitude_ft , helicopter )
	return
}

// nearestOf is Nearest among places. At adsb.UnknownHeight only the distance
// says so.
func nearestOf( places []place , point geo.Point , altitude_ft float64 , helicopter bool ) ( nearest *Airport ) {
	best := math.Inf( 1 )
	for index := range places {
		each := &places[ index ]
		// Cheap, and leaves out nearly all of them.
		if math.Abs( each.Lat - point.Lat ) > 0.1 { continue }
		within_m , within_ft := float64( nearestWithinM ) , float64( nearestWithinFt )
		if each.pad {
			if helicopter == false { continue }
			within_m , within_ft = padWithinM , padWithinFt
		}
		if math.IsInf( altitude_ft , 1 ) { within_m , within_ft = min( within_m , unsureWithinM ) , math.Inf( 1 ) }
		away := geo.Distance( each.Point , point )
		if away > within_m || altitude_ft > each.ElevationFt + within_ft || away - each.closer >= best { continue }
		best , nearest = away - each.closer , &each.Airport
	}
	return
}

// around is the nearest airport with a town and a tower's worth of traffic, to
// say roughly where a point is, or nil.
func around( places []place , point geo.Point ) ( nearest *Airport ) {
	best := float64( aroundM )
	for index := range places {
		each := &places[ index ]
		if each.closer < mediumM || each.City == "" || math.Abs( each.Lat - point.Lat ) > 1 { continue }
		if away := geo.Distance( each.Point , point ); away < best { best , nearest = away , &each.Airport }
	}
	return
}

func ( airports *Airports ) read( address string ) ( places []place , err error ) {
	request , err := http.NewRequest( http.MethodGet , address , nil )
	if err != nil { return }
	request.Header.Set( "User-Agent" , "flyover-notifier" )
	response , err := airports.client.Do( request )
	if err != nil { return }
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		err = errNoFile
		return
	}
	places , err = parsePlaces( io.LimitReader( response.Body , maxListBytes ) )
	if err == nil && len( places ) == 0 { err = errNoFile }
	return
}

// parsePlaces reads the columns by their names in the first row.
func parsePlaces( body io.Reader ) ( places []place , err error ) {
	reader := csv.NewReader( body )
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true
	reader.ReuseRecord = true
	first , err := reader.Read()
	if err != nil { return }
	columns := map[ string ]int{}
	for index , name := range first { columns[ strings.TrimPrefix( name , "\ufeff" ) ] = index }
	for {
		row , read_err := reader.Read()
		if errors.Is( read_err , io.EOF ) { return }
		if read_err != nil {
			err = read_err
			return
		}
		// Copied, or every row would keep its whole line in memory.
		cell := func( name string ) ( text string ) {
			if index , ok := columns[ name ]; ok && index < len( row ) { text = strings.Clone( strings.TrimSpace( row[ index ] ) ) }
			return
		}
		each := place{}
		switch cell( "type" ) {
		case "large_airport":
			each.closer = largerM
		case "medium_airport":
			each.closer = mediumM
		case "small_airport" , "seaplane_base":
		case "heliport":
			each.pad = true
		default:
			continue
		}
		lat , lat_err := strconv.ParseFloat( cell( "latitude_deg" ) , 64 )
		lon , lon_err := strconv.ParseFloat( cell( "longitude_deg" ) , 64 )
		elevation , elevation_err := strconv.ParseFloat( cell( "elevation_ft" ) , 64 )
		each.Point = geo.Point{ Lat: lat , Lon: lon }
		if lat_err != nil || lon_err != nil || elevation_err != nil || each.Point.Valid() == false { continue }
		each.ElevationFt = elevation
		each.IATA , each.Name , each.City = cell( "iata_code" ) , cell( "name" ) , cell( "municipality" )
		for _ , name := range []string{ "icao_code" , "local_code" , "gps_code" , "ident" } {
			if each.Code == "" { each.Code = cell( name ) }
		}
		each.Ident = cell( "ident" )
		if privateCode.MatchString( each.Code ) { each.closer -= privateM }
		places = append( places , each )
	}
}
