package routes

import (
	strings "strings"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	apidoc "flyovernotifier/server/apidoc"
	encryption "flyovernotifier/server/encryption"
	logs "flyovernotifier/server/logs"
	models "flyovernotifier/server/models"
	push "flyovernotifier/server/push"
	security "flyovernotifier/server/security"
)

// How alerts reach a person: their own devices (Web Push), Pushover, iPB,
// and the units the text is in.

// testFor is how long a test message is worth delivering.
const testFor = 12 * time.Second

// pushoverCode is whether text could be a Pushover key or token, or is empty.
func pushoverCode( text string ) ( ok bool ) {
	ok = strings.IndexFunc( text , func( each rune ) bool { return ( each < '0' || each > '9' ) && ( each < 'a' || each > 'z' ) && ( each < 'A' || each > 'Z' ) } ) == -1
	return
}

// deviceRow leaves out the endpoint: it is a credential for reaching that
// device, so it never goes back to a page.
type deviceRow struct {
	ID        string    `json:"id"`
	UserAgent string    `json:"user_agent"`
	CreatedAt time.Time `json:"created_at"`
}

func ( deviceRow ) APIName() ( name string ) { name = "PushDevice"; return }

type notificationsReply struct {
	Devices []deviceRow `json:"devices"`
	Units   string      `json:"units" jsonschema:"enum=us,enum=metric"`
	// IPBReady is the owner having connected an iPB server.
	IPBReady  bool `json:"ipb_ready" jsonschema_description:"The owner has connected an iPB server."`
	IPBKeySet bool `json:"ipb_key_set" jsonschema_description:"You have saved your iPB user key. It is never shown again."`
	PushoverOn          bool `json:"pushover_on" jsonschema_description:"False when Pushover is switched off on this server."`
	PushoverServerToken bool `json:"pushover_server_token" jsonschema_description:"The owner has set an app token, so your user key is all you need."`
	PushoverKeySet      bool `json:"pushover_key_set" jsonschema_description:"You have saved your Pushover user key. It is never shown again."`
	PushoverTokenSet    bool `json:"pushover_token_set" jsonschema_description:"You have saved an app token of your own, which is used in place of the server's."`
	PushoverReady       bool `json:"pushover_ready" jsonschema_description:"Alerts can be sent to you through Pushover."`
}

// @route("GET /api/notifications", summary="How alerts reach you",
//     tag="Notifications",
//     description="Your devices, your units, and whether Pushover and iPB are set up.",
//     mcp="notifications_get", read_only=True,
// )
func ( handlers *Handlers ) getNotifications( c fiber.Ctx , in *apidoc.None ) ( reply *notificationsReply , err error ) {
	store , user_id := handlers.store( c ) , security.UserFrom( c ).ID
	prefs , err := models.GetFlyoverPrefs( store , user_id )
	if err != nil { return }
	subscriptions , err := models.PushSubscriptionsFor( store , user_id )
	if err != nil { return }
	address , _ , err := models.GetIPB( handlers.Instances.Control() )
	if err != nil { return }
	reply = &notificationsReply{ Devices: []deviceRow{} , Units: prefs.Units , IPBReady: address != "" , IPBKeySet: prefs.IPBKey != "" }
	server_token , err := models.GetPushoverToken( handlers.Instances.Control() )
	if err != nil { return }
	reply.PushoverOn , reply.PushoverServerToken = handlers.cfg().Flyover.PushoverURL != "" , server_token != ""
	reply.PushoverKeySet , reply.PushoverTokenSet = prefs.PushoverKey != "" , prefs.PushoverToken != ""
	reply.PushoverReady = reply.PushoverOn && reply.PushoverKeySet && ( reply.PushoverServerToken || reply.PushoverTokenSet )
	for _ , subscription := range subscriptions {
		reply.Devices = append( reply.Devices , deviceRow{ ID: subscription.ID , UserAgent: subscription.UserAgent , CreatedAt: subscription.CreatedAt } )
	}
	return
}

type unitsRequest struct {
	Units string `json:"units" jsonschema:"enum=us,enum=metric" jsonschema_description:"us is miles and feet, metric is kilometers and meters."`
}

// @route("POST /api/notifications/units", summary="Choose miles or kilometers",
//     tag="Notifications",
//     description="The units your alerts and the web page are written in.",
//     mcp="notifications_set_units",
// )
func ( handlers *Handlers ) setUnits( c fiber.Ctx , in *unitsRequest ) ( reply *okReply , err error ) {
	if err = models.SetUnits( handlers.store( c ) , security.UserFrom( c ).ID , in.Units ); err != nil { return }
	reply = &okReply{ Ok: true }
	return
}

type ipbKeyRequest struct {
	Key string `json:"key" jsonschema:"maxLength=200" jsonschema_description:"Your user key or a group key, from iPB. Empty removes it." error:"an iPB key is at most 200 characters, with no spaces"`
}

// @route("POST /api/notifications/ipb-key", summary="Set your iPB key",
//     tag="Notifications",
//     description="Where iPB sends your alerts. It is stored encrypted and never shown again.",
//     mcp="notifications_set_ipb_key",
// )
func ( handlers *Handlers ) setIPBKey( c fiber.Ctx , in *ipbKeyRequest ) ( reply *okReply , err error ) {
	if models.SetIPBKey( handlers.store( c ) , security.UserFrom( c ).ID , in.Key ) != nil {
		err = refuse( fiber.StatusBadRequest , models.ErrIPBKey.Error() )
		return
	}
	handlers.audit( c , logs.KindAdmin , "ipb key set" , fiber.Map{ "removed": in.Key == "" } )
	reply = &okReply{ Ok: true }
	return
}

type pushoverRequest struct {
	Key   *string `json:"key,omitempty" jsonschema:"maxLength=200" jsonschema_description:"Your user key or a group key, from pushover.net. Empty removes it; left out, the saved one stays." error:"that is not a Pushover user key"`
	Token *string `json:"token,omitempty" jsonschema:"maxLength=200" jsonschema_description:"An app token of your own, to use in place of the server's. Empty removes it; left out, the saved one stays." error:"that is not a Pushover app token"`
}

type pushoverReply struct {
	Ok      bool `json:"ok"`
	Checked bool `json:"checked" jsonschema_description:"Pushover confirmed the key and token. False when it could not be asked, or there was nothing to ask about."`
}

// setPushover asks Pushover about the two before saving them, so a mistyped
// key is found now and not when an aircraft is coming.
//
// @route("POST /api/notifications/pushover", summary="Set up Pushover",
//     tag="Notifications",
//     description="Where Pushover sends your alerts. What you send is checked with Pushover first, stored encrypted and never shown again.",
//     mcp="notifications_set_pushover",
// )
func ( handlers *Handlers ) setPushover( c fiber.Ctx , in *pushoverRequest ) ( reply *pushoverReply , err error ) {
	store , user_id := handlers.store( c ) , security.UserFrom( c ).ID
	prefs , err := models.GetFlyoverPrefs( store , user_id )
	if err != nil { return }
	key , token , err := prefs.OpenPushover( store )
	if err != nil { return }
	if in.Key != nil { key = strings.TrimSpace( *in.Key ) }
	if in.Token != nil { token = strings.TrimSpace( *in.Token ) }
	if pushoverCode( key ) == false {
		err = refuse( fiber.StatusBadRequest , "that is not a Pushover user key" )
		return
	}
	if pushoverCode( token ) == false {
		err = refuse( fiber.StatusBadRequest , "that is not a Pushover app token" )
		return
	}
	checked := false
	if setting := ( in.Key != nil && key != "" ) || ( in.Token != nil && token != "" ); setting {
		if handlers.cfg().Flyover.PushoverURL == "" {
			err = refuse( fiber.StatusBadRequest , "Pushover is switched off on this server" )
			return
		}
		with := token
		if with == "" {
			if with , err = models.GetPushoverToken( handlers.Instances.Control() ); err != nil { return }
		}
		if with == "" {
			err = refuse( fiber.StatusBadRequest , "this server has no Pushover app token yet, so add one of your own" )
			return
		}
		if key == "" {
			err = refuse( fiber.StatusBadRequest , "add your Pushover user key too" )
			return
		}
		refusal := ""
		if refusal , checked = handlers.Notifier.CheckPushover( with , key ); refusal != "" {
			err = refuse( fiber.StatusBadRequest , "Pushover said: " + refusal )
			return
		}
	}
	if err = models.SetPushover( store , user_id , key , token ); err != nil { return }
	handlers.audit( c , logs.KindAdmin , "pushover set" , fiber.Map{ "key": key != "" , "own_token": token != "" } )
	reply = &pushoverReply{ Ok: true , Checked: checked }
	return
}

type soundsReply struct {
	Sounds   []push.Sound `json:"sounds"`
	Complete bool         `json:"complete" jsonschema_description:"False when Pushover could not be asked, so any that were uploaded are missing."`
}

// @route("GET /api/notifications/pushover/sounds", summary="List the sounds Pushover can play",
//     tag="Notifications",
//     description="For the sound of a zone or a saved map: the ones uploaded at pushover.net for the app token your alerts are sent with, then Pushover's own.",
//     mcp="notifications_pushover_sounds", read_only=True,
// )
func ( handlers *Handlers ) listPushoverSounds( c fiber.Ctx , in *apidoc.None ) ( reply *soundsReply , err error ) {
	sounds , complete , err := handlers.Notifier.Sounds( handlers.store( c ) , security.UserFrom( c ).ID )
	if err != nil { return }
	reply = &soundsReply{ Sounds: sounds , Complete: complete }
	return
}

type everywhereRequest struct {
	Channel string   `json:"channel" jsonschema:"enum=push,enum=pushover,enum=ipb"`
	On      bool     `json:"on"`
	ZoneIDs []string `json:"zone_ids,omitempty" jsonschema:"maxItems=100" jsonschema_description:"Only these zones. With map_ids left out too, all your zones and maps."`
	MapIDs  []string `json:"map_ids,omitempty" jsonschema:"maxItems=50" jsonschema_description:"Only these maps."`
}

type everywhereReply struct {
	ZoneIDs []string `json:"zone_ids" jsonschema_description:"The zones this changed."`
	MapIDs  []string `json:"map_ids" jsonschema_description:"The maps this changed."`
}

// @route("POST /api/notifications/use-everywhere", summary="Switch a way to send on or off for all your zones",
//     tag="Notifications",
//     description="For every zone and saved map you have, or only those named. Says which ones it changed, so that sending those back with the opposite undoes it.",
//     mcp="notifications_use_everywhere",
// )
func ( handlers *Handlers ) useEverywhere( c fiber.Ctx , in *everywhereRequest ) ( reply *everywhereReply , err error ) {
	zones , maps , err := models.SetWayEverywhere( handlers.store( c ) , security.UserFrom( c ).ID , in.Channel , in.On , in.ZoneIDs , in.MapIDs )
	if err != nil { return }
	handlers.zonesChanged( c )
	reply = &everywhereReply{ ZoneIDs: zones , MapIDs: maps }
	return
}

type testRequest struct {
	Channel string `json:"channel,omitempty" jsonschema:"enum=push,enum=pushover,enum=ipb" jsonschema_description:"Try only this one. Left out, all of them."`
	Sound   string `json:"sound,omitempty" jsonschema:"maxLength=64" jsonschema_description:"What Pushover plays for it, as in a zone's sound."`
}

type testReply struct {
	Outcomes []push.Outcome `json:"outcomes" jsonschema_description:"One for each device, Pushover and iPB. Empty when there is nothing to send to."`
}

// testNotifications waits for the answers, which is what makes a refusal
// something a person can see.
//
// @route("POST /api/notifications/test", summary="Send yourself a test",
//     tag="Notifications",
//     description="Sends to every device you added, to Pushover and to iPB, or only the one named, and says how each one went.",
//     mcp="notifications_test",
// )
func ( handlers *Handlers ) testNotifications( c fiber.Ctx , in *testRequest ) ( reply *testReply , err error ) {
	if sound_err := models.CheckSound( in.Sound ); sound_err != nil {
		err = refuse( fiber.StatusBadRequest , sound_err.Error() )
		return
	}
	wants := func( channel string ) ( result bool ) {
		result = in.Channel == "" || in.Channel == channel
		return
	}
	outcomes , err := handlers.Notifier.Deliver( handlers.store( c ) , security.UserFrom( c ).ID , push.Message{
		Title: handlers.Language.Get( "alerts.test_title" ),
		Body:  handlers.Language.Get( "alerts.test_body" ),
		Path:  "/notifications",
		Tag:   "test",
		Until: time.Now().Add( testFor ),
		Sound: in.Sound,
	} , push.Ways{ Push: wants( push.ChannelPush ) , Pushover: wants( push.ChannelPushover ) , IPB: wants( push.ChannelIPB ) } )
	if err != nil { return }
	reply = &testReply{ Outcomes: outcomes }
	return
}

type pushKeyReply struct {
	PublicKey string `json:"public_key"`
}

// @route("GET /api/push/key", summary="The key a browser subscribes with",
//     tag="Notifications", access=SESSION_ONLY,
// )
func ( handlers *Handlers ) getPushKey( c fiber.Ctx , in *apidoc.None ) ( reply *pushKeyReply , err error ) {
	public_key , _ , err := models.LoadVAPIDKeys( handlers.store( c ) )
	if err != nil { return }
	reply = &pushKeyReply{ PublicKey: public_key }
	return
}

type subscribeRequest struct {
	Endpoint string `json:"endpoint" jsonschema:"minLength=1,maxLength=2000" error:"that is not a known push service"`
	P256dh   string `json:"p256dh" jsonschema:"minLength=1,maxLength=200" error:"those subscription keys are not valid"`
	Auth     string `json:"auth" jsonschema:"minLength=1,maxLength=200" error:"those subscription keys are not valid"`
}

// subscribePush stores what a browser got from pushManager.subscribe.
//
// @route("POST /api/push/subscribe", summary="Add this browser",
//     tag="Notifications", access=SESSION_ONLY,
// )
func ( handlers *Handlers ) subscribePush( c fiber.Ctx , in *subscribeRequest ) ( reply *okReply , err error ) {
	if push.AllowedEndpoint( in.Endpoint ) == false {
		err = refuse( fiber.StatusBadRequest , "that is not a known push service" )
		return
	}
	// Sealing a test message is the real check of the keys.
	if _ , seal_err := encryption.WebPushEncrypt( []byte( "check" ) , in.P256dh , in.Auth ); seal_err != nil {
		err = refuse( fiber.StatusBadRequest , "those subscription keys are not valid" )
		return
	}
	agent := []rune( c.Get( fiber.HeaderUserAgent ) )
	if len( agent ) > models.SubscriptionUserAgentMax { agent = agent[ :models.SubscriptionUserAgentMax ] }
	err = models.SavePushSubscription( handlers.store( c ) , &models.PushSubscription{
		UserID: security.UserFrom( c ).ID , Endpoint: in.Endpoint , P256dh: in.P256dh , Auth: in.Auth , UserAgent: string( agent ),
	} )
	if err != nil { return }
	handlers.audit( c , logs.KindAdmin , "push device added" , nil )
	reply = &okReply{ Ok: true }
	return
}

type unsubscribeRequest struct {
	Endpoint string `json:"endpoint" jsonschema:"minLength=1,maxLength=2000" error:"no such device"`
}

// @route("POST /api/push/unsubscribe", summary="Remove this browser",
//     tag="Notifications", access=SESSION_ONLY, errors=(404,),
// )
func ( handlers *Handlers ) unsubscribePush( c fiber.Ctx , in *unsubscribeRequest ) ( reply *okReply , err error ) {
	reply , err = handlers.removeDevice( c , models.SubscriptionID( in.Endpoint ) )
	return
}

type deviceIDRequest struct {
	DeviceID string `json:"device_id" path:"device_id" jsonschema_description:"The device's id, from GET /api/notifications (notifications_get over MCP)."`
}

// @route("POST /api/notifications/devices/{device_id}/delete", summary="Stop alerts to a device",
//     tag="Notifications", errors=(404,),
//     description="Forgets one of your devices. Alerts can be switched on again from that device.",
//     mcp="notifications_remove_device", destructive=True,
// )
func ( handlers *Handlers ) deleteDevice( c fiber.Ctx , in *deviceIDRequest ) ( reply *okReply , err error ) {
	reply , err = handlers.removeDevice( c , in.DeviceID )
	return
}

func ( handlers *Handlers ) removeDevice( c fiber.Ctx , device_id string ) ( reply *okReply , err error ) {
	store := handlers.store( c )
	found , get_err := models.GetPushSubscription( store , device_id )
	if get_err != nil || found.UserID != security.UserFrom( c ).ID {
		err = refuse( fiber.StatusNotFound , "no such device" )
		return
	}
	if err = models.DeletePushSubscription( store , device_id ); err != nil { return }
	handlers.audit( c , logs.KindAdmin , "push device removed" , nil )
	reply = &okReply{ Ok: true }
	return
}
