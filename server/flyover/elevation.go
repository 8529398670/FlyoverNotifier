package flyover

import (
	json "encoding/json"
	errors "errors"
	fmt "fmt"
	io "io"
	math "math"
	http "net/http"
	time "time"

	geo "flyovernotifier/server/geo"
)

var elevationClient = &http.Client{ Timeout: 8 * time.Second }

var ErrElevation = errors.New( "no ground height in the answer" )

// Elevation asks an Open-Meteo style service for the ground's height in feet,
// for a point rounded to two decimals: near enough for how loud something is,
// and not an address.
func Elevation( address string , point geo.Point ) ( feet float64 , err error ) {
	request , err := http.NewRequest( http.MethodGet , fmt.Sprintf( "%s?latitude=%.2f&longitude=%.2f" , address , point.Lat , point.Lon ) , nil )
	if err != nil { return }
	request.Header.Set( "User-Agent" , "flyover-notifier" )
	response , err := elevationClient.Do( request )
	if err != nil { return }
	defer response.Body.Close()
	answer := struct {
		Elevation []float64 `json:"elevation"`
	}{}
	if json.NewDecoder( io.LimitReader( response.Body , 64 * 1024 ) ).Decode( &answer ) != nil || len( answer.Elevation ) == 0 || response.StatusCode != http.StatusOK {
		err = ErrElevation
		return
	}
	feet = math.Round( answer.Elevation[ 0 ] / geo.MetersPerFt )
	return
}
