package push

import (
	http "net/http"
	httptest "net/http/httptest"
	testing "testing"

	models "flyovernotifier/server/models"
)

func TestUploadedSoundsComeFirstAndPushoversAreAlwaysThere( t *testing.T ) {
	_ , notifier , store , user_id := newPushoverTest( t )
	status , asked := http.StatusOK , ""
	server := httptest.NewServer( http.HandlerFunc( func( writer http.ResponseWriter , request *http.Request ) {
		asked = request.URL.Path + " " + request.URL.Query().Get( "token" )
		writer.WriteHeader( status )
		writer.Write( []byte( `{"status":1,"sounds":{"siren":"Siren","jet2":"zoom","jet1":"Afterburner","bad name":"x"}}` ) )
	} ) )
	defer server.Close()
	notifier.settings.Get().Flyover.PushoverURL = server.URL

	sounds , complete , err := notifier.Sounds( store , user_id )
	if err != nil || complete == false || len( sounds ) != len( builtIn ) + 2 { t.Fatalf( "%v %v %v" , sounds , complete , err ) }
	if sounds[ 0 ] != ( Sound{ ID: "jet1" , Name: "Afterburner" , Custom: true } ) || sounds[ 1 ].ID != "jet2" || sounds[ 2 ].ID != "pushover" { t.Fatalf( "%v" , sounds ) }
	if asked != "/1/sounds.json servertoken" { t.Fatal( asked ) }

	// The uploaded ones are those of the token the alerts are sent with.
	if err = models.SetPushover( store , user_id , "alicekey" , "alicetoken" ); err != nil { t.Fatal( err ) }
	notifier.Sounds( store , user_id )
	if asked != "/1/sounds.json alicetoken" { t.Fatal( asked ) }

	status = http.StatusBadGateway
	sounds , complete , err = notifier.Sounds( store , user_id )
	if err != nil || complete || len( sounds ) != len( builtIn ) { t.Fatalf( "%v %v %v" , sounds , complete , err ) }
}
