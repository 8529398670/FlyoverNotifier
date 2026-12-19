package adsb

import (
	http "net/http"
	httptest "net/http/httptest"
	strings "strings"
	testing "testing"
	time "time"

	models "flyovernotifier/server/models"
)

func TestAircraftAreFoundByAddress( t *testing.T ) {
	feed , control , _ := testFeed( t )
	asked , status := []string{} , http.StatusOK
	server := httptest.NewServer( http.HandlerFunc( func( reply http.ResponseWriter , request *http.Request ) {
		asked = append( asked , strings.TrimPrefix( request.URL.Path , "/hex/" ) )
		reply.WriteHeader( status )
		reply.Write( []byte( `{"ac":[{"hex":"abc123","flight":"ONE","lat":40,"lon":-80,"seen_pos":1},{"hex":"def456","lat":40,"lon":-80,"seen_pos":400}]}` ) )
	} ) )
	defer server.Close()
	feed.settings.Get().Flyover.ADSBFiAircraftURL = server.URL

	// One request for all of them, and none again for a minute.
	for range 3 {
		found , answered := feed.Locate( []string{ "abc123" , "def456" , "abc123" , "~aaaaaa" , "../x" } )
		if len( found ) != 1 || found[ "abc123" ].Flight != "ONE" { t.Fatalf( "%+v" , found ) }
		if len( answered ) != 2 || answered[ "def456" ] == false { t.Fatalf( "%v" , answered ) }
	}
	if len( asked ) != 1 || asked[ 0 ] != "abc123,def456" { t.Fatalf( "%v" , asked ) }

	// It shares the pace of the questions about people's places.
	state := feed.lanes[ laneID{ SourceADSBFi , ServerHolder } ]
	if wait := time.Until( state.nextAt ); wait <= 0 || wait > FindSource( SourceADSBFi ).Gap { t.Fatalf( "%v" , wait ) }
	state.nextAt = time.Now().Add( 300 * time.Millisecond )
	began := time.Now()
	feed.Locate( []string{ "aaa111" } )
	if len( asked ) != 2 || time.Since( began ) < 250 * time.Millisecond { t.Fatalf( "%v after %v" , asked , time.Since( began ) ) }

	models.SetSourceEnabled( control , SourceADSBFi , false )
	if _ , answered := feed.Locate( []string{ "aaa222" } ); len( answered ) != 0 || len( asked ) != 2 { t.Fatalf( "it is switched off: %v" , asked ) }
	models.SetSourceEnabled( control , SourceADSBFi , true )

	// A refusal of these questions leaves the others alone.
	status , state.nextAt = http.StatusNotFound , time.Time{}
	if _ , answered := feed.Locate( []string{ "aaa333" } ); len( answered ) != 0 || state.RetryAt.IsZero() == false { t.Fatalf( "%v %v" , answered , state.RetryAt ) }
	feed.Locate( []string{ "aaa444" } )
	if len( asked ) != 3 { t.Fatalf( "asked again after a refusal: %v" , asked ) }
	// Too many requests is about all of them.
	feed.located.nextAt , status , state.nextAt = time.Time{} , http.StatusTooManyRequests , time.Time{}
	feed.Locate( []string{ "aaa555" } )
	if time.Until( state.RetryAt ) < 50 * time.Second { t.Fatalf( "%v" , state.RetryAt ) }
}
