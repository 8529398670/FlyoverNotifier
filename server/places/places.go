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

	config "flyovernotifier/server/config"
	geo "flyovernotifier/server/geo"
)

const (
	// lookTimeout is short because someone is waiting for the answer.
	lookTimeout = 8 * time.Second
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
	ErrKeyRefused = errors.New( "the address search refused the key" )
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
	// ID is set on a suggestion that has nothing else but its names yet.
	ID string
	// Name is the place's own, Label the whole of it: "Amman, Jordan".
	Name   string
	Label  string
	Center geo.Point
	View   Box
}

// Question is one thing to ask a provider.
type Question struct {
	// Query is what was typed, ID a suggestion's id to look up instead.
	Query string
	ID    string
	// Language is an Accept-Language header, for the names.
	Language string
	Key      string
	// Near is where the map is, so that places around it come first. nil for
	// nowhere in particular.
	Near *geo.Point
}

// RoundNear is a point as it may be told to a provider: to about 10 km, so
// that it says which town and not which house.
func RoundNear( point geo.Point ) ( rounded geo.Point ) {
	rounded = geo.Point{ Lat: math.Round( point.Lat * 10 ) / 10 , Lon: math.Round( point.Lon * 10 ) / 10 }
	return
}

// Around names where a question was asked from, "" when the provider does not
// use that: the same words can find other places elsewhere.
func ( question Question ) Around( provider *Provider ) ( name string ) {
	switch {
	case provider.Near == false:
	case question.Near == nil:
		name = "anywhere"
	default:
		name = degrees( question.Near.Lat ) + "," + degrees( question.Near.Lon )
	}
	return
}

func degrees( value float64 ) ( text string ) {
	text = strconv.FormatFloat( value , 'f' , -1 , 64 )
	return
}

type answer struct {
	places []Place
	until  time.Time
}

// Finder asks the providers. Answers that may be shared between people are
// held in memory.
type Finder struct {
	client  *http.Client
	lock    sync.Mutex
	answers map[ string ]answer
	// every is the least time between two requests to a provider, next when
	// it may be asked again.
	every map[ string ]time.Duration
	next  map[ string ]time.Time
}

func NewFinder() ( finder *Finder ) {
	finder = &Finder{ client: &http.Client{ Timeout: lookTimeout } , answers: map[ string ]answer{} , every: map[ string ]time.Duration{} , next: map[ string ]time.Time{} }
	for _ , provider := range Providers { finder.every[ provider.Name ] = provider.every }
	return
}

// Search is the places a query matches, best first, none when there are none.
func ( finder *Finder ) Search( settings config.FlyoverSection , provider *Provider , question Question ) ( places []Place , err error ) {
	if provider.Name == Photon {
		places , err = finder.searchPhoton( settings , provider , question )
		return
	}
	places , err = finder.find( "search" , settings , provider , question , provider.search )
	return
}

// Suggest is Search for what someone is still typing. The places may have
// only an ID, to look up with Resolve.
func ( finder *Finder ) Suggest( settings config.FlyoverSection , provider *Provider , question Question ) ( places []Place , err error ) {
	if provider.suggest == nil {
		places = []Place{}
		return
	}
	places , err = finder.find( "suggest" , settings , provider , question , provider.suggest )
	return
}

// Resolve is the place a suggestion's ID stands for.
func ( finder *Finder ) Resolve( settings config.FlyoverSection , provider *Provider , question Question ) ( place Place , err error ) {
	if provider.resolve == nil || question.ID == "" {
		err = ErrNoAnswer
		return
	}
	places , err := provider.resolve( finder , provider.base( settings ) , question )
	if err != nil { return }
	if len( places ) == 0 {
		err = ErrNoAnswer
		return
	}
	place = places[ 0 ]
	return
}

func ( finder *Finder ) find( what string , settings config.FlyoverSection , provider *Provider , question Question , ask asker ) ( places []Place , err error ) {
	question.Query = strings.Join( strings.Fields( question.Query ) , " " )
	if question.Language == "" { question.Language = "en" }
	base := provider.base( settings )
	if what == "suggest" && provider.suggestBase != nil { base = provider.suggestBase( settings ) }
	key := strings.Join( []string{ what , provider.Name , base , question.Language , question.Around( provider ) , strings.ToLower( question.Query ) } , "\n" )
	if provider.Private == false {
		finder.lock.Lock()
		held , known := finder.answers[ key ]
		finder.lock.Unlock()
		if known && time.Now().Before( held.until ) {
			places = held.places
			return
		}
	}
	if err = finder.takeTurn( provider.Name ); err != nil { return }
	places , err = ask( finder , base , question )
	if err != nil || provider.Private { return }
	finder.lock.Lock()
	defer finder.lock.Unlock()
	if len( finder.answers ) >= answersMost { finder.dropOldest() }
	finder.answers[ key ] = answer{ places , time.Now().Add( answerKept ) }
	return
}

// Held is whether the answer is in memory, so that asking costs nothing.
func ( finder *Finder ) Held( settings config.FlyoverSection , provider *Provider , suggest bool , question Question ) ( held bool ) {
	if provider.Private { return }
	what , language := "search" , question.Language
	if suggest { what = "suggest" }
	if language == "" { language = "en" }
	key := strings.Join( []string{ what , provider.Name , provider.base( settings ) , language , question.Around( provider ) , strings.ToLower( strings.Join( strings.Fields( question.Query ) , " " ) ) } , "\n" )
	finder.lock.Lock()
	defer finder.lock.Unlock()
	found , known := finder.answers[ key ]
	held = known && time.Now().Before( found.until )
	return
}

// takeTurn waits until the provider may be asked, or is ErrBusy when too many
// are waiting already.
func ( finder *Finder ) takeTurn( name string ) ( err error ) {
	finder.lock.Lock()
	now := time.Now()
	turn := finder.next[ name ]
	if turn.Before( now ) { turn = now }
	wait := turn.Sub( now )
	if wait > waitMost {
		err = ErrBusy
	} else {
		finder.next[ name ] = turn.Add( finder.every[ name ] )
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

// fetch sends a request and reads its JSON. An error never says more than
// what went wrong: the address has the search in it, and maybe a key.
func ( finder *Finder ) fetch( request *http.Request , language string , into any ) ( err error ) {
	request.Header.Set( "User-Agent" , "flyover-notifier" )
	request.Header.Set( "Accept-Language" , language )
	response , do_err := finder.client.Do( request )
	if do_err != nil {
		err = ErrNoAnswer
		return
	}
	defer response.Body.Close()
	switch {
	case response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden:
		err = ErrKeyRefused
	case response.StatusCode == http.StatusTooManyRequests:
		err = ErrBusy
	case response.StatusCode != http.StatusOK:
		err = ErrNoAnswer
	case json.NewDecoder( io.LimitReader( response.Body , maxAnswerBytes ) ).Decode( into ) != nil:
		err = ErrNoAnswer
	}
	return
}

func ( finder *Finder ) get( address string , wanted url.Values , language string , into any ) ( err error ) {
	request , request_err := http.NewRequest( http.MethodGet , address + "?" + wanted.Encode() , nil )
	if request_err != nil {
		err = ErrNoAnswer
		return
	}
	err = finder.fetch( request , language , into )
	return
}

// firstLanguage is the first one an Accept-Language header names, as "pt-BR".
func firstLanguage( header string ) ( tag string ) {
	tag , _ , _ = strings.Cut( header , "," )
	tag , _ , _ = strings.Cut( tag , ";" )
	tag = strings.TrimSpace( tag )
	if tag == "" || tag == "*" || len( tag ) > 35 { tag = "en" }
	return
}

// sizes is half the width in degrees of the view for a kind of place, for an
// answer that does not say how large the place is.
var sizes = map[ string ]float64{
	"country": 5 , "state": 2 , "county": 0.4 , "city": 0.1 , "postcode": 0.05 , "district": 0.04 , "suburb": 0.04 , "locality": 0.03 , "street": 0.005,
}

func around( center geo.Point , kind string ) ( view Box ) {
	half , known := sizes[ kind ]
	if known == false { half = 0.003 }
	wide := math.Min( half / math.Max( math.Cos( center.Lat * math.Pi / 180 ) , 0.1 ) , wideHalfLon )
	view = Box{ South: math.Max( center.Lat - half , -90 ) , North: math.Min( center.Lat + half , 90 ) , West: center.Lon - wide , East: center.Lon + wide }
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
