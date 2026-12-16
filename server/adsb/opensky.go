package adsb

import (
	context "context"
	json "encoding/json"
	errors "errors"
	fmt "fmt"
	io "io"
	math "math"
	http "net/http"
	url "net/url"
	strings "strings"
	time "time"

	geo "flyovernotifier/server/geo"
)

// OpenSky answers in a shape of its own, for a box rather than a circle, and
// its key is a client id and secret exchanged for a token every half hour:
// https://openskynetwork.github.io/opensky-api/rest.html

const (
	feetPerMeter = 3.28084
	// tokenSpare is how long before its end a token is replaced.
	tokenSpare = 2 * time.Minute
	// maxTokenBytes bounds the answer that holds a token.
	maxTokenBytes = 64 * 1024
)

// errKeyRefused is the token service turning the key itself down, which
// asking again soon will not change.
var errKeyRefused = errors.New( "the key was refused" )

// box is the smallest one around a circle, in degrees. One that would reach
// past a pole or the 180th meridian takes every longitude.
func box( area Area ) ( south float64 , north float64 , west float64 , east float64 ) {
	reach := float64( area.RadiusNm ) * geo.MetersPerNm / 111000
	south , north = math.Max( area.Lat - reach , -90 ) , math.Min( area.Lat + reach , 90 )
	west , east = -180 , 180
	if south <= -90 || north >= 90 { return }
	widest := math.Max( math.Abs( south ) , math.Abs( north ) )
	wide := reach / math.Cos( widest * math.Pi / 180 )
	if area.Lon - wide >= -180 && area.Lon + wide <= 180 { west , east = area.Lon - wide , area.Lon + wide }
	return
}

func openSkyPath( area Area ) ( path string ) {
	south , north , west , east := box( area )
	path = fmt.Sprintf( "/states/all?extended=1&lamin=%.4f&lamax=%.4f&lomin=%.4f&lomax=%.4f" , south , north , west , east )
	return
}

// openSkyCost is a request's price in credits, by its box in square degrees.
func openSkyCost( area Area ) ( credits int ) {
	south , north , west , east := box( area )
	size := ( north - south ) * ( east - west )
	switch {
	case size <= 25:
		credits = 1
	case size <= 100:
		credits = 2
	case size <= 400:
		credits = 3
	default:
		credits = 4
	}
	return
}

// openSkyCategories is the emitter category for each number it sends.
var openSkyCategories = map[ int ]string{ 2: "A1" , 3: "A2" , 4: "A3" , 5: "A4" , 6: "A5" , 7: "A6" , 8: "A7" , 9: "B1" , 10: "B2" , 11: "B3" , 12: "B4" , 14: "B6" , 15: "B7" }

// The places in a state vector, which is a plain list.
const (
	stateHex          = 0
	stateCallsign     = 1
	statePositionTime = 3
	stateLon          = 5
	stateLat          = 6
	stateBaroAltitude = 7
	stateOnGround     = 8
	stateVelocity     = 9
	stateTrack        = 10
	stateVerticalRate = 11
	stateGeoAltitude  = 13
	stateCategory     = 17
)

// parseOpenSky is Parse for OpenSky, whose units are meters and seconds.
func parseOpenSky( body io.Reader , source string , received time.Time ) ( list []*Aircraft , err error ) {
	answer := struct {
		Time   *float64 `json:"time"`
		States [][]any  `json:"states"`
	}{}
	if json.NewDecoder( io.LimitReader( body , maxAnswerBytes ) ).Decode( &answer ) != nil || answer.Time == nil {
		err = ErrBadAnswer
		return
	}
	// An empty sky is null, not an empty list.
	list = []*Aircraft{}
	for _ , state := range answer.States {
		number := func( place int ) ( value *float64 ) {
			if place >= len( state ) { return }
			if found , ok := state[ place ].( float64 ); ok { value = &found }
			return
		}
		scaled := func( place int , by float64 ) ( value *float64 ) {
			if value = number( place ); value != nil { *value *= by }
			return
		}
		if len( state ) <= stateVerticalRate { continue }
		row := reported{ Lat: number( stateLat ) , Lon: number( stateLon ) , Track: number( stateTrack ) }
		row.Hex , _ = state[ stateHex ].( string )
		row.Flight , _ = state[ stateCallsign ].( string )
		row.Speed = scaled( stateVelocity , 3600 / geo.MetersPerNm )
		row.BaroRate = scaled( stateVerticalRate , 60 * feetPerMeter )
		if height := scaled( stateBaroAltitude , feetPerMeter ); height != nil { row.BaroAltitude = altitude{ feet: *height , known: true } }
		if height := scaled( stateGeoAltitude , feetPerMeter ); height != nil { row.GeomAltitude = altitude{ feet: *height , known: true } }
		row.BaroAltitude.ground , _ = state[ stateOnGround ].( bool )
		if category := number( stateCategory ); category != nil { row.Category = openSkyCategories[ int( *category ) ] }
		// Its own clock against its own clock, so ours need not agree.
		if when := number( statePositionTime ); when != nil {
			age := *answer.Time - *when
			row.SeenPosition = &age
		}
		if aircraft := row.aircraft( source , received ); aircraft != nil { list = append( list , aircraft ) }
	}
	return
}

// fetchToken exchanges a client id and secret for a token and how long to use
// it.
func fetchToken( ctx context.Context , client *http.Client , address string , key string ) ( token string , lasts time.Duration , err error ) {
	id , secret , _ := strings.Cut( key , ":" )
	form := url.Values{ "grant_type": { "client_credentials" } , "client_id": { id } , "client_secret": { secret } }
	request , err := http.NewRequestWithContext( ctx , http.MethodPost , address , strings.NewReader( form.Encode() ) )
	if err != nil { return }
	request.Header.Set( "Content-Type" , "application/x-www-form-urlencoded" )
	request.Header.Set( "User-Agent" , "flyover-notifier" )
	response , err := client.Do( request )
	if err != nil { return }
	defer response.Body.Close()
	switch response.StatusCode {
	case http.StatusOK:
	case http.StatusBadRequest , http.StatusUnauthorized , http.StatusForbidden:
		err = errKeyRefused
		return
	default:
		err = fmt.Errorf( "its sign-in answered %d" , response.StatusCode )
		return
	}
	answer := struct {
		Token     string  `json:"access_token"`
		ExpiresIn float64 `json:"expires_in"`
	}{}
	if json.NewDecoder( io.LimitReader( response.Body , maxTokenBytes ) ).Decode( &answer ) != nil || answer.Token == "" {
		err = errors.New( "its sign-in gave no token" )
		return
	}
	token , lasts = answer.Token , time.Duration( answer.ExpiresIn * float64( time.Second ) ) - tokenSpare
	return
}
