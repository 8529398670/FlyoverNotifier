package push

import (
	json "encoding/json"
	io "io"
	http "net/http"
	url "net/url"
	sort "sort"
	strings "strings"

	db "flyovernotifier/server/db"
	models "flyovernotifier/server/models"
)

// Sound is one that Pushover can play.
type Sound struct {
	ID     string `json:"id" jsonschema_description:"What a zone's or a map's sound is set to."`
	Name   string `json:"name"`
	Custom bool   `json:"custom" jsonschema_description:"Uploaded at pushover.net, by whoever the app token belongs to."`
}

func ( Sound ) APIName() ( name string ) { name = "PushoverSound"; return }

// builtIn is every sound Pushover comes with, in its own order.
var builtIn = []Sound{
	{ ID: "pushover" , Name: "Pushover" } , { ID: "bike" , Name: "Bike" } , { ID: "bugle" , Name: "Bugle" },
	{ ID: "cashregister" , Name: "Cash Register" } , { ID: "classical" , Name: "Classical" } , { ID: "cosmic" , Name: "Cosmic" },
	{ ID: "falling" , Name: "Falling" } , { ID: "gamelan" , Name: "Gamelan" } , { ID: "incoming" , Name: "Incoming" },
	{ ID: "intermission" , Name: "Intermission" } , { ID: "magic" , Name: "Magic" } , { ID: "mechanical" , Name: "Mechanical" },
	{ ID: "pianobar" , Name: "Piano Bar" } , { ID: "siren" , Name: "Siren" } , { ID: "spacealarm" , Name: "Space Alarm" },
	{ ID: "tugboat" , Name: "Tug Boat" } , { ID: "alien" , Name: "Alien Alarm (long)" } , { ID: "climb" , Name: "Climb (long)" },
	{ ID: "persistent" , Name: "Persistent (long)" } , { ID: "echo" , Name: "Pushover Echo (long)" } , { ID: "updown" , Name: "Up Down (long)" },
	{ ID: "vibrate" , Name: "Vibrate Only" } , { ID: "none" , Name: "None (silent)" },
}

// Sounds is what Pushover can play for one person: the sounds uploaded for the
// app token their alerts are sent with, by name, and then Pushover's own.
// complete is false when Pushover could not be asked, which leaves out the
// uploaded ones.
func ( notifier *Notifier ) Sounds( store *db.Store , user_id uint64 ) ( sounds []Sound , complete bool , err error ) {
	sounds = append( []Sound{} , builtIn... )
	token , _ , err := notifier.pushoverFor( store , user_id )
	address := notifier.pushoverAddress( "/1/sounds.json" )
	if err != nil || token == "" || address == "" { return }
	// The token is in the address, so an error here is not passed on.
	response , ask_err := notifier.client.Get( address + "?token=" + url.QueryEscape( token ) )
	if ask_err != nil { return }
	defer response.Body.Close()
	answer := struct {
		Sounds map[ string ]string `json:"sounds"`
	}{}
	decode_err := json.NewDecoder( io.LimitReader( response.Body , 256 * 1024 ) ).Decode( &answer )
	if response.StatusCode != http.StatusOK || decode_err != nil { return }
	complete = true
	for _ , each := range builtIn { delete( answer.Sounds , each.ID ) }
	custom := []Sound{}
	for id , name := range answer.Sounds {
		if id == "" || models.CheckSound( id ) != nil { continue }
		if name == "" { name = id }
		custom = append( custom , Sound{ ID: id , Name: name , Custom: true } )
	}
	sort.Slice( custom , func( i int , j int ) bool {
		a , b := strings.ToLower( custom[ i ].Name ) , strings.ToLower( custom[ j ].Name )
		return a < b || ( a == b && custom[ i ].ID < custom[ j ].ID )
	} )
	sounds = append( custom , sounds... )
	return
}
