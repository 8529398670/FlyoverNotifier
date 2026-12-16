package places

import (
	bytes "bytes"
	json "encoding/json"
	errors "errors"
	fmt "fmt"
	io "io"
	http "net/http"
	url "net/url"
	strconv "strconv"
	strings "strings"
	sync "sync"
	time "time"

	encryption "flyovernotifier/server/encryption"
)

// Google's own base map, for whoever searches with Google: its results may
// not be shown on another map. The pieces pass through this server, so the
// key stays here. None is kept; the browser may keep one for as long as
// Google's answer says.
// https://developers.google.com/maps/documentation/tile/roadmap

const (
	maxTileBytes = 2 * 1024 * 1024
	tileZoomMost = 22
	// sessionSpare is how long before its end a session is replaced.
	sessionSpare = time.Hour
	// sessionRetry is how long a refusal is remembered, so that a screen of
	// pieces does not ask thirty times.
	sessionRetry = 30 * time.Second
)

var ErrNoTile = errors.New( "no such piece of the map" )

type tileSession struct {
	lock  sync.Mutex
	token string
	until time.Time
	// failed is the last refusal, until retry.
	failed error
	retry  time.Time
}

// Tiles asks for Google's map, with one session per key and language.
type Tiles struct {
	client   *http.Client
	lock     sync.Mutex
	sessions map[ string ]*tileSession
}

// Tile is one piece of the map, with what its headers said.
type Tile struct {
	Body         []byte
	ContentType  string
	CacheControl string
}

func NewTiles() ( tiles *Tiles ) {
	tiles = &Tiles{ client: &http.Client{ Timeout: lookTimeout } , sessions: map[ string ]*tileSession{} }
	return
}

func ( tiles *Tiles ) session( base string , key string , language string ) ( token string , err error ) {
	language = firstLanguage( language )
	id := encryption.Sha256Hex( base + "\n" + key + "\n" + language )
	tiles.lock.Lock()
	held := tiles.sessions[ id ]
	if held == nil {
		if len( tiles.sessions ) >= answersMost { tiles.sessions = map[ string ]*tileSession{} }
		held = &tileSession{}
		tiles.sessions[ id ] = held
	}
	tiles.lock.Unlock()

	held.lock.Lock()
	defer held.lock.Unlock()
	now := time.Now()
	if held.token != "" && now.Before( held.until ) {
		token = held.token
		return
	}
	if held.failed != nil && now.Before( held.retry ) {
		err = held.failed
		return
	}
	held.token , held.failed = "" , nil
	region := "US"
	if _ , after , has := strings.Cut( language , "-" ); has && len( after ) == 2 { region = strings.ToUpper( after ) }
	if strings.Contains( language , "-" ) == false { language += "-" + region }
	body , _ := json.Marshal( map[ string ]string{ "mapType": "roadmap" , "language": language , "region": region } )
	answered := struct {
		Session string `json:"session"`
		Expiry  string `json:"expiry"`
	}{}
	raw , _ , err := tiles.ask( http.MethodPost , base + "/v1/createSession?key=" + url.QueryEscape( key ) , body , maxAnswerBytes )
	if err == nil && ( json.Unmarshal( raw , &answered ) != nil || answered.Session == "" ) { err = ErrNoAnswer }
	if err != nil {
		held.failed , held.retry = err , now.Add( sessionRetry )
		return
	}
	seconds , _ := strconv.ParseInt( answered.Expiry , 10 , 64 )
	held.token , held.until = answered.Session , time.Unix( seconds , 0 ).Add( -sessionSpare )
	token = held.token
	return
}

// forget drops the sessions with that token: Google stopped taking it.
func ( tiles *Tiles ) forget( token string ) {
	tiles.lock.Lock()
	all := []*tileSession{}
	for _ , each := range tiles.sessions { all = append( all , each ) }
	tiles.lock.Unlock()
	for _ , each := range all {
		each.lock.Lock()
		if each.token == token { each.token = "" }
		each.lock.Unlock()
	}
}

// ask never passes on a transport's error: it has the address in it, and so
// the key.
func ( tiles *Tiles ) ask( method string , address string , body []byte , most int64 ) ( answered []byte , header http.Header , err error ) {
	request , request_err := http.NewRequest( method , address , bytes.NewReader( body ) )
	if request_err != nil {
		err = ErrNoAnswer
		return
	}
	request.Header.Set( "Content-Type" , "application/json" )
	request.Header.Set( "User-Agent" , "flyover-notifier" )
	response , do_err := tiles.client.Do( request )
	if do_err != nil {
		err = ErrNoAnswer
		return
	}
	defer response.Body.Close()
	switch response.StatusCode {
	case http.StatusOK:
	case http.StatusBadRequest , http.StatusUnauthorized , http.StatusForbidden:
		err = ErrKeyRefused
	case http.StatusNotFound:
		err = ErrNoTile
	case http.StatusTooManyRequests:
		err = ErrBusy
	default:
		err = ErrNoAnswer
	}
	if err != nil { return }
	header = response.Header
	answered , read_err := io.ReadAll( io.LimitReader( response.Body , most + 1 ) )
	if read_err != nil || int64( len( answered ) ) > most { answered , err = nil , ErrNoAnswer }
	return
}

// ValidTile is whether there is such a piece of the map.
func ValidTile( zoom int , x int , y int ) ( ok bool ) {
	ok = zoom >= 0 && zoom <= tileZoomMost && x >= 0 && y >= 0 && x < 1 << zoom && y < 1 << zoom
	return
}

func ( tiles *Tiles ) Get( base string , key string , language string , zoom int , x int , y int ) ( tile *Tile , err error ) {
	if ValidTile( zoom , x , y ) == false {
		err = ErrNoTile
		return
	}
	base = strings.TrimRight( base , "/" )
	token , err := tiles.session( base , key , language )
	if err != nil { return }
	wanted := url.Values{ "session": { token } , "key": { key } }
	body , header , err := tiles.ask( http.MethodGet , fmt.Sprintf( "%s/v1/2dtiles/%d/%d/%d?%s" , base , zoom , x , y , wanted.Encode() ) , nil , maxTileBytes )
	if errors.Is( err , ErrKeyRefused ) { tiles.forget( token ) }
	if err != nil { return }
	kind := header.Get( "Content-Type" )
	// Served from this site, so only ever as a picture.
	if kind != "image/png" && kind != "image/jpeg" && kind != "image/webp" {
		err = ErrNoAnswer
		return
	}
	tile = &Tile{ Body: body , ContentType: kind , CacheControl: header.Get( "Cache-Control" ) }
	return
}

// Copyright is the text Google wants shown for the part of the map in view.
func ( tiles *Tiles ) Copyright( base string , key string , language string , zoom int , view Box ) ( text string , err error ) {
	base = strings.TrimRight( base , "/" )
	token , err := tiles.session( base , key , language )
	if err != nil { return }
	number := func( value float64 ) ( result string ) {
		result = strconv.FormatFloat( value , 'f' , 4 , 64 )
		return
	}
	wanted := url.Values{
		"session": { token } , "key": { key } , "zoom": { strconv.Itoa( zoom ) },
		"north": { number( view.North ) } , "south": { number( view.South ) } , "east": { number( view.East ) } , "west": { number( view.West ) },
	}
	raw , _ , err := tiles.ask( http.MethodGet , base + "/tile/v1/viewport?" + wanted.Encode() , nil , maxAnswerBytes )
	if err != nil { return }
	answered := struct{ Copyright string `json:"copyright"` }{}
	if json.Unmarshal( raw , &answered ) != nil {
		err = ErrNoAnswer
		return
	}
	text = answered.Copyright
	return
}
