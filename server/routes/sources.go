package routes

import (
	errors "errors"
	url "net/url"
	strings "strings"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	adsb "flyovernotifier/server/adsb"
	apidoc "flyovernotifier/server/apidoc"
	logs "flyovernotifier/server/logs"
	models "flyovernotifier/server/models"
)

// The owner's Sources screen: the ADS-B services, the iPB connection and
// the Pushover app token. All belong to the whole server, so they are read from control.db whichever
// database the request is bound to.

type sourceRow struct {
	Name      string    `json:"name"`
	Label     string    `json:"label"`
	Website   string    `json:"website"`
	License   string    `json:"license"`
	Reserve   bool      `json:"reserve" jsonschema_description:"Asked only when no other source has answered about a place for 30 seconds."`
	NeedsKey  bool      `json:"needs_key"`
	TakesKey  bool      `json:"takes_key" jsonschema_description:"A key can be set. Without needs_key it is optional, and allows more."`
	KeyPair   bool      `json:"key_pair" jsonschema_description:"The key is a client id and secret, written id:secret."`
	KeySet    bool      `json:"key_set"`
	Enabled   bool      `json:"enabled"`
	Daily     int       `json:"daily" jsonschema_description:"The most requests in one UTC day, or credits for a source that charges by size. 0 for no limit of ours."`
	UsedToday int       `json:"used_today" jsonschema_description:"Counted for sources with a daily limit."`
	LastOK    time.Time `json:"last_ok,omitzero"`
	LastCount int       `json:"last_count" jsonschema_description:"Aircraft in the last answer."`
	LastError string    `json:"last_error,omitempty"`
	RetryAt   time.Time `json:"retry_at,omitzero"`
}

func ( sourceRow ) APIName() ( name string ) { name = "AircraftSource"; return }

type sourcesReply struct {
	Sources     []sourceRow `json:"sources"`
	IPBURL      string      `json:"ipb_url"`
	IPBTokenSet bool        `json:"ipb_token_set"`
	PushoverOn       bool   `json:"pushover_on" jsonschema_description:"False when flyover.pushover_url is empty, which switches Pushover off."`
	PushoverTokenSet bool   `json:"pushover_token_set"`
}

// @route("GET /api/owner/sources", summary="Where aircraft come from", tag="Owner", role=OWNER)
func ( handlers *Handlers ) listSources( c fiber.Ctx , in *apidoc.None ) ( reply *sourcesReply , err error ) {
	control := handlers.Instances.Control()
	reply = &sourcesReply{ Sources: []sourceRow{} }
	for _ , source := range adsb.Sources {
		record , get_err := models.GetSource( control , 0 , source.Name )
		if get_err != nil {
			err = get_err
			return
		}
		status := handlers.Feed.StatusOf( adsb.ServerHolder , source.Name )
		reply.Sources = append( reply.Sources , sourceRow{
			Name: source.Name , Label: source.Label , Website: source.Website , License: source.License,
			Reserve: source.Reserve , NeedsKey: source.NeedsKey , TakesKey: source.TakesKey() , KeyPair: source.KeyPair , KeySet: record.Key != "" , Enabled: record.Off == false,
			Daily: source.DailyLimit( record.Key != "" ) , UsedToday: record.UsedToday( time.Now() ),
			LastOK: status.LastOK , LastCount: status.LastCount , LastError: status.LastError , RetryAt: status.RetryAt,
		} )
	}
	address , token , err := models.GetIPB( control )
	if err != nil { return }
	reply.IPBURL , reply.IPBTokenSet = address , token != ""
	pushover , err := models.GetPushoverToken( control )
	if err != nil { return }
	reply.PushoverOn , reply.PushoverTokenSet = handlers.cfg().Flyover.PushoverURL != "" , pushover != ""
	return
}

type sourceNamePath struct {
	Name string `json:"name" path:"name" jsonschema_description:"The source's name, as the list of sources gives it."`
}

type sourceKeyRequest struct {
	sourceNamePath
	Key string `json:"key" jsonschema:"maxLength=512" jsonschema_description:"Stored encrypted and never shown again. Empty removes it." error:"a key is at most 512 characters, with no spaces or line breaks"`
}

// @route("POST /api/owner/sources/{name}/key", summary="Set a source's key",
//     tag="Owner", role=OWNER, errors=(404,),
// )
func ( handlers *Handlers ) setSourceKey( c fiber.Ctx , in *sourceKeyRequest ) ( reply *okReply , err error ) {
	source := adsb.FindSource( in.Name )
	if source == nil || source.TakesKey() == false {
		err = refuse( fiber.StatusNotFound , "no such source" )
		return
	}
	if err = checkKeyPair( source , in.Key ); err != nil { return }
	set_err := models.SetSourceKey( handlers.Instances.Control() , 0 , source.Name , in.Key )
	if errors.Is( set_err , models.ErrSourceKey ) {
		err = refuse( fiber.StatusBadRequest , set_err.Error() )
		return
	}
	if set_err != nil {
		err = set_err
		return
	}
	handlers.Feed.Retry( source.Name )
	handlers.audit( c , logs.KindAdmin , "source key set" , fiber.Map{ "source": source.Name , "removed": in.Key == "" } )
	reply = &okReply{ Ok: true }
	return
}

// checkKeyPair refuses half of a two-part key, the likely mistake.
func checkKeyPair( source *adsb.Source , key string ) ( err error ) {
	key = strings.TrimSpace( key )
	if source.KeyPair == false || key == "" { return }
	if id , secret , _ := strings.Cut( key , ":" ); id == "" || secret == "" {
		err = refuse( fiber.StatusBadRequest , "this key is a client id and secret, written id:secret" )
	}
	return
}

type sourceEnabledRequest struct {
	sourceNamePath
	Enabled bool `json:"enabled"`
}

// @route("POST /api/owner/sources/{name}/enabled", summary="Switch a source on or off",
//     tag="Owner", role=OWNER, errors=(404,),
// )
func ( handlers *Handlers ) setSourceEnabled( c fiber.Ctx , in *sourceEnabledRequest ) ( reply *okReply , err error ) {
	source := adsb.FindSource( in.Name )
	if source == nil {
		err = refuse( fiber.StatusNotFound , "no such source" )
		return
	}
	if err = models.SetSourceEnabled( handlers.Instances.Control() , source.Name , in.Enabled ); err != nil { return }
	handlers.Feed.Retry( source.Name )
	handlers.audit( c , logs.KindAdmin , "source switched" , fiber.Map{ "source": source.Name , "enabled": in.Enabled } )
	reply = &okReply{ Ok: true }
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
