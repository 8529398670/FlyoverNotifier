package routes

import (
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	apidoc "flyovernotifier/server/apidoc"
	encryption "flyovernotifier/server/encryption"
	logs "flyovernotifier/server/logs"
	models "flyovernotifier/server/models"
	push "flyovernotifier/server/push"
	security "flyovernotifier/server/security"
)

// How alerts reach a person: their own devices (Web Push), their iPB key, and
// the units the text is in.

// testFor is how long a test message is worth delivering.
const testFor = 12 * time.Second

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
}

// @route("GET /api/notifications", summary="How alerts reach you",
//     tag="Notifications",
//     description="Your devices, your units, and whether iPB is set up.",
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

type testReply struct {
	Outcomes []push.Outcome `json:"outcomes" jsonschema_description:"One for each device and iPB. Empty when there is nothing to send to."`
}

// testNotifications waits for the answers, which is what makes a refusal
// something a person can see.
//
// @route("POST /api/notifications/test", summary="Send yourself a test",
//     tag="Notifications",
//     description="Sends to every device you added and to iPB, and says how each one went.",
//     mcp="notifications_test",
// )
func ( handlers *Handlers ) testNotifications( c fiber.Ctx , in *apidoc.None ) ( reply *testReply , err error ) {
	outcomes , err := handlers.Notifier.Deliver( handlers.store( c ) , security.UserFrom( c ).ID , push.Message{
		Title: handlers.Language.Get( "alerts.test_title" ),
		Body:  handlers.Language.Get( "alerts.test_body" ),
		Path:  "/notifications",
		Tag:   "test",
		Until: time.Now().Add( testFor ),
	} , true , true )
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
