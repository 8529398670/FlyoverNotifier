// Package places finds a place by its name, so the map can go there.
package places

import (
	json "encoding/json"
	errors "errors"
	io "io"
	math "math"
	http "net/http"
	url "net/url"
	strconv "strconv"
	strings "strings"
	sync "sync"
	time "time"

	geo "flyovernotifier/server/geo"
)

const (
	// lookTimeout is short because someone is waiting for the answer.
	lookTimeout = 8 * time.Second
	// askEvery is the most often OpenStreetMap's service may be asked, by
	// everyone here together: https://operations.osmfoundation.org/policies/nominatim/
	askEvery = time.Second
	// waitMost is how long a search may wait for its turn.
	waitMost = 5 * time.Second
	// answerKept is how long an answer is used again, and answersMost bounds
	// how many are held.
	answerKept     = 24 * time.Hour
	answersMost    = 500
	maxAnswerBytes = 1024 * 1024
	// placesMost is how many matches a search gives.
	placesMost = 5
)

const (
	// A box this wide, in degrees, and this many times longer on one side of
	// the place's middle than on the other, takes in land far from the rest
	// of it, such as France's islands in the Pacific.
	farSpan  = 20
	farRatio = 4
	// nearLeast keeps a box cut down for that from being too small.
	nearLeast = 1.5
	// wideSpan is a box that goes most of the way around the world because
	// the place crosses the 180th meridian. It gets one of this size instead.
	wideSpan    = 180
	wideHalfLat = 15
	wideHalfLon = 30
)

var (
	ErrBusy     = errors.New( "too many searches at once" )
	ErrNoAnswer = errors.New( "the place search did not answer" )
)

// Box is the part of the world to show for a place. East can be past 180, or
// west below -180, for one that crosses the 180th meridian.
type Box struct {
	South float64 `json:"south"`
	North float64 `json:"north"`
	West  float64 `json:"west"`
	East  float64 `json:"east"`
}

type Place struct {
	// Name is the place's own, Label the whole of it: "Amman, Jordan".
	Name   string
	Label  string
	Center geo.Point
	View   Box
}

type answer struct {
	places []Place
	until  time.Time
}

// Finder asks a Nominatim service. Answers are held in memory.
type Finder struct {
	client  *http.Client
	every   time.Duration
	lock    sync.Mutex
	answers map[ string ]answer
	// next is when the service may be asked again.
	next time.Time
}

func NewFinder() ( finder *Finder ) {
	finder = &Finder{ client: &http.Client{ Timeout: lookTimeout } , every: askEvery , answers: map[ string ]answer{} }
	return
}

// Find is the places a search matches, best first, none when there are none.
// language is an Accept-Language header, for the names.
func ( finder *Finder ) Find( base string , query string , language string ) ( places []Place , err error ) {
	query = strings.Join( strings.Fields( query ) , " " )
	if language == "" { language = "en" }
	key := strings.Join( []string{ base , language , strings.ToLower( query ) } , "\n" )
	finder.lock.Lock()
	held , known := finder.answers[ key ]
	finder.lock.Unlock()
	if known && time.Now().Before( held.until ) {
		places = held.places
		return
	}
	if err = finder.takeTurn(); err != nil { return }
	places , err = finder.ask( base , query , language )
	if err != nil { return }
	finder.lock.Lock()
	defer finder.lock.Unlock()
	if len( finder.answers ) >= answersMost { finder.dropOldest() }
	finder.answers[ key ] = answer{ places , time.Now().Add( answerKept ) }
	return
}

// takeTurn waits until the service may be asked, or is ErrBusy when too many
// are waiting already.
func ( finder *Finder ) takeTurn() ( err error ) {
	finder.lock.Lock()
	now := time.Now()
	turn := finder.next
	if turn.Before( now ) { turn = now }
	wait := turn.Sub( now )
	if wait > waitMost {
		err = ErrBusy
	} else {
		finder.next = turn.Add( finder.every )
	}
	finder.lock.Unlock()
	if err == nil { time.Sleep( wait ) }
	return
}

func ( finder *Finder ) dropOldest() {
	oldest := ""
	for key , each := range finder.answers {
		if oldest == "" || each.until.Before( finder.answers[ oldest ].until ) { oldest = key }
	}
	delete( finder.answers , oldest )
}

// match is one result as Nominatim's jsonv2 gives it, with its numbers as
// text. Box is south, north, west, east.
type match struct {
	Name  string   `json:"name"`
	Label string   `json:"display_name"`
	Lat   string   `json:"lat"`
	Lon   string   `json:"lon"`
	Box   []string `json:"boundingbox"`
}

func ( finder *Finder ) ask( base string , query string , language string ) ( places []Place , err error ) {
	wanted := url.Values{ "q": { query } , "format": { "jsonv2" } , "limit": { strconv.Itoa( placesMost ) } }
	request , request_err := http.NewRequest( http.MethodGet , strings.TrimRight( base , "/" ) + "/search?" + wanted.Encode() , nil )
	if request_err != nil {
		err = ErrNoAnswer
		return
	}
	request.Header.Set( "User-Agent" , "flyover-notifier" )
	request.Header.Set( "Accept-Language" , language )
	// The error is not passed on: it has the address in it, and so the search.
	response , do_err := finder.client.Do( request )
	if do_err != nil {
		err = ErrNoAnswer
		return
	}
	defer response.Body.Close()
	matches := []match{}
	if response.StatusCode != http.StatusOK || json.NewDecoder( io.LimitReader( response.Body , maxAnswerBytes ) ).Decode( &matches ) != nil {
		err = ErrNoAnswer
		return
	}
	places = []Place{}
	for _ , each := range matches {
		if place , ok := each.place(); ok { places = append( places , place ) }
	}
	return
}

func ( found match ) place() ( place Place , ok bool ) {
	if len( found.Box ) != 4 { return }
	numbers := [ 6 ]float64{}
	for index , text := range append( []string{ found.Lat , found.Lon } , found.Box... ) {
		number , err := strconv.ParseFloat( text , 64 )
		if err != nil || math.IsNaN( number ) || math.IsInf( number , 0 ) { return }
		numbers[ index ] = number
	}
	place = Place{ Name: found.Name , Label: found.Label , Center: geo.Point{ Lat: numbers[ 0 ] , Lon: numbers[ 1 ] } }
	// A street address has no name of its own.
	if place.Name == "" { place.Name , _ , _ = strings.Cut( found.Label , "," ) }
	place.View = viewOf( place.Center , Box{ South: numbers[ 2 ] , North: numbers[ 3 ] , West: numbers[ 4 ] , East: numbers[ 5 ] } )
	ok = place.Center.Valid() && place.Name != ""
	return
}

// viewOf is a place's box without what would zoom the map out to the whole
// world.
func viewOf( center geo.Point , box Box ) ( view Box ) {
	view = box
	view.South , view.North = trim( center.Lat , box.South , box.North )
	view.West , view.East = trim( center.Lon , box.West , box.East )
	if view.East - view.West > wideSpan {
		half_lat , half_lon := float64( wideHalfLat ) , float64( wideHalfLon )
		if view.South != box.South {
			// The faraway land goes both ways around, as France's does. What
			// is left north to south says how large the place is.
			half_lat = center.Lat - view.South
			half_lon = math.Min( half_lat / math.Cos( center.Lat * math.Pi / 180 ) , wideHalfLon )
		}
		view = Box{ South: center.Lat - half_lat , North: center.Lat + half_lat , West: center.Lon - half_lon , East: center.Lon + half_lon }
	}
	view.South , view.North = math.Max( view.South , -90 ) , math.Min( view.North , 90 )
	return
}

// trim cuts one axis of a lopsided box to the same length on both sides of
// the middle.
func trim( middle float64 , low float64 , high float64 ) ( from float64 , to float64 ) {
	from , to = low , high
	near , far := math.Min( middle - low , high - middle ) , math.Max( middle - low , high - middle )
	if high - low <= farSpan || far <= near * farRatio { return }
	near = math.Max( near , nearLeast )
	from , to = middle - near , middle + near
	return
}
