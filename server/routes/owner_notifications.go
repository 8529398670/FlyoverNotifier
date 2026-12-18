package routes

import (
	url "net/url"
	strings "strings"

	fiber "github.com/gofiber/fiber/v3"

	apidoc "flyovernotifier/server/apidoc"
	logs "flyovernotifier/server/logs"
	models "flyovernotifier/server/models"
)

// The owner's part of the Notifications screen: the Pushover app token and
// the iPB connection that every instance sends alerts with. They are kept in
// control.db, so the owner can set them from inside an instance too.

type ownerNotificationsReply struct {
	PushoverOn       bool   `json:"pushover_on" jsonschema_description:"False when flyover.pushover_url is empty, which switches Pushover off."`
	PushoverTokenSet bool   `json:"pushover_token_set"`
	IPBURL           string `json:"ipb_url" jsonschema_description:"Empty when no iPB server is connected."`
	IPBTokenSet      bool   `json:"ipb_token_set"`
}

// @route("GET /api/owner/notifications", summary="What every instance sends alerts with", tag="Owner", role=OWNER)
func ( handlers *Handlers ) getOwnerNotifications( c fiber.Ctx , in *apidoc.None ) ( reply *ownerNotificationsReply , err error ) {
	control := handlers.Instances.Control()
	address , ipb_token , err := models.GetIPB( control )
	if err != nil { return }
	pushover_token , err := models.GetPushoverToken( control )
	if err != nil { return }
	reply = &ownerNotificationsReply{
		PushoverOn: handlers.cfg().Flyover.PushoverURL != "" , PushoverTokenSet: pushover_token != "",
		IPBURL: address , IPBTokenSet: ipb_token != "",
	}
	return
}

type ipbRequest struct {
	URL   string `json:"url" jsonschema:"maxLength=500" jsonschema_description:"The iPB server's address. Empty disconnects it." error:"the iPB address must be an http or https address"`
	Token string `json:"token,omitempty" jsonschema:"maxLength=512" jsonschema_description:"An app token made in iPB. Left out, the saved one is kept, unless the address changes." error:"the iPB app token is not valid"`
}

// setIPB keeps the saved token only for the address it was saved with, so a
// token is never sent to a server it was not given for.
//
// @route("POST /api/owner/ipb", summary="Connect iPB", tag="Owner", role=OWNER)
func ( handlers *Handlers ) setIPB( c fiber.Ctx , in *ipbRequest ) ( reply *okReply , err error ) {
	control := handlers.Instances.Control()
	address , token := strings.TrimRight( strings.TrimSpace( in.URL ) , "/" ) , strings.TrimSpace( in.Token )
	if address != "" {
		parsed , parse_err := url.Parse( address )
		if parse_err != nil || ( parsed.Scheme != "http" && parsed.Scheme != "https" ) || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
			err = refuse( fiber.StatusBadRequest , "the iPB address must be an http or https address" )
			return
		}
		if token == "" {
			saved_address , saved_token , get_err := models.GetIPB( control )
			if get_err != nil {
				err = get_err
				return
			}
			if saved_address == address { token = saved_token }
		}
		if token == "" {
			err = refuse( fiber.StatusBadRequest , "a new iPB address needs its app token" )
			return
		}
	}
	if err = models.SetIPB( control , address , token ); err != nil { return }
	handlers.audit( c , logs.KindAdmin , "ipb connection set" , fiber.Map{ "removed": address == "" } )
	reply = &okReply{ Ok: true }
	return
}

type ownerPushoverRequest struct {
	Token string `json:"token" jsonschema:"maxLength=200" jsonschema_description:"An app token from pushover.net/apps/build. Stored encrypted and never shown again. Empty removes it." error:"the Pushover app token is not valid"`
}

// @route("POST /api/owner/pushover", summary="Set the Pushover app token", tag="Owner", role=OWNER)
func ( handlers *Handlers ) setOwnerPushover( c fiber.Ctx , in *ownerPushoverRequest ) ( reply *okReply , err error ) {
	token := strings.TrimSpace( in.Token )
	if pushoverCode( token ) == false {
		err = refuse( fiber.StatusBadRequest , "the Pushover app token is not valid" )
		return
	}
	if err = models.SetPushoverToken( handlers.Instances.Control() , token ); err != nil { return }
	handlers.audit( c , logs.KindAdmin , "pushover app token set" , fiber.Map{ "removed": token == "" } )
	reply = &okReply{ Ok: true }
	return
}
