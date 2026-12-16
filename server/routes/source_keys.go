package routes

import (
	errors "errors"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	adsb "flyovernotifier/server/adsb"
	apidoc "flyovernotifier/server/apidoc"
	logs "flyovernotifier/server/logs"
	models "flyovernotifier/server/models"
	security "flyovernotifier/server/security"
)

// The keys for aircraft sources that are not the owner's: each person's own,
// and the one an instance's admin sets for everyone in it. The nearest one is
// used: yours, then the instance's, then the server's (sources.go). Nobody is
// shown a key, only that there is one.

// Whose key a source is asked with.
const (
	keyFromYou      = "you"
	keyFromInstance = "instance"
	keyFromServer   = "server"
	keyFromNobody   = "none"
)

type sourceKeyRow struct {
	Name    string `json:"name"`
	Label   string `json:"label"`
	Website string `json:"website"`
	Reserve bool   `json:"reserve" jsonschema_description:"Asked only when no other source has answered about a place for 30 seconds."`
	Enabled bool   `json:"enabled" jsonschema_description:"False when the server's owner switched the source off for everyone. No key is used then."`
	NeedsKey bool  `json:"needs_key" jsonschema_description:"False when the source is asked without a key too, and a key only allows more."`
	KeyPair bool   `json:"key_pair" jsonschema_description:"The key is a client id and secret, written id:secret."`
	KeySet  bool   `json:"key_set" jsonschema_description:"The key this list is about is saved: yours, or your instance's in the admin list."`
	KeyFrom string `json:"key_from" jsonschema:"enum=you,enum=instance,enum=server,enum=none" jsonschema_description:"Whose key is used: yours, else your instance's, else the server's."`
	Daily   int    `json:"daily" jsonschema_description:"The most requests in one UTC day with one key, or credits for a source that charges by size. 0 for no limit of ours."`
	// The rest is about the key this list is about, and is empty without one.
	UsedToday int       `json:"used_today" jsonschema_description:"Counted for sources with a daily limit."`
	LastOK    time.Time `json:"last_ok,omitzero"`
	LastCount int       `json:"last_count" jsonschema_description:"Aircraft in the last answer."`
	LastError string    `json:"last_error,omitempty"`
	RetryAt   time.Time `json:"retry_at,omitzero"`
}

func ( sourceKeyRow ) APIName() ( name string ) { name = "SourceKey"; return }

type sourceKeysReply struct {
	Sources []sourceKeyRow `json:"sources"`
}

// sourceHolder is who a key in this request's database belongs to: one
// person, or the instance with 0.
func sourceHolder( c fiber.Ctx , user_id uint64 ) ( holder string ) {
	holder = adsb.InstanceHolder( security.ScopeFrom( c ) )
	if user_id != 0 { holder = adsb.PersonHolder( security.ScopeFrom( c ) , user_id ) }
	return
}

// sourceKeys is the sources that take a key, as one person sees them, or as
// the instance does with 0.
func ( handlers *Handlers ) sourceKeys( c fiber.Ctx , user_id uint64 ) ( reply *sourceKeysReply , err error ) {
	// In control the database's own key is the server's: see sources.go.
	if security.InControl( c ) {
		err = refuse( fiber.StatusNotFound , "not found" )
		return
	}
	rows := []sourceKeyRow{}
	for _ , source := range adsb.Sources {
		if source.TakesKey() == false { continue }
		servers , get_err := models.GetSource( handlers.Instances.Control() , 0 , source.Name )
		if get_err != nil {
			err = get_err
			return
		}
		shared , get_err := models.GetSource( handlers.store( c ) , 0 , source.Name )
		if get_err != nil {
			err = get_err
			return
		}
		mine := shared
		if user_id != 0 {
			if mine , get_err = models.GetSource( handlers.store( c ) , user_id , source.Name ); get_err != nil {
				err = get_err
				return
			}
		}
		row := sourceKeyRow{
			Name: source.Name , Label: source.Label , Website: source.Website , Reserve: source.Reserve,
			Enabled: servers.Off == false , NeedsKey: source.NeedsKey , KeyPair: source.KeyPair , KeySet: mine.Key != "" , KeyFrom: keyFromNobody , Daily: source.DailyLimit( true ),
		}
		switch {
		case user_id != 0 && mine.Key != "":
			row.KeyFrom = keyFromYou
		case shared.Key != "":
			row.KeyFrom = keyFromInstance
		case servers.Key != "":
			row.KeyFrom = keyFromServer
		}
		if row.KeySet {
			status := handlers.Feed.StatusOf( sourceHolder( c , user_id ) , source.Name )
			row.UsedToday = mine.UsedToday( time.Now() )
			row.LastOK , row.LastCount , row.LastError , row.RetryAt = status.LastOK , status.LastCount , status.LastError , status.RetryAt
		}
		rows = append( rows , row )
	}
	reply = &sourceKeysReply{ Sources: rows }
	return
}

func ( handlers *Handlers ) saveSourceKey( c fiber.Ctx , user_id uint64 , in *sourceKeyRequest ) ( reply *okReply , err error ) {
	if security.InControl( c ) {
		err = refuse( fiber.StatusNotFound , "not found" )
		return
	}
	source := adsb.FindSource( in.Name )
	if source == nil || source.TakesKey() == false {
		err = refuse( fiber.StatusNotFound , "no such source" )
		return
	}
	if err = checkKeyPair( source , in.Key ); err != nil { return }
	set_err := models.SetSourceKey( handlers.store( c ) , user_id , source.Name , in.Key )
	if errors.Is( set_err , models.ErrSourceKey ) {
		err = refuse( fiber.StatusBadRequest , set_err.Error() )
		return
	}
	if set_err != nil {
		err = set_err
		return
	}
	handlers.Feed.Forget( sourceHolder( c , user_id ) , source.Name )
	whose := keyFromInstance
	if user_id != 0 { whose = keyFromYou }
	handlers.audit( c , logs.KindAdmin , "source key set" , fiber.Map{ "source": source.Name , "for": whose , "removed": in.Key == "" } )
	reply = &okReply{ Ok: true }
	return
}

// @route("GET /api/sources", summary="Your keys for aircraft sources",
//     tag="Sources",
//     description="The aircraft sources that take a key, and whose is used for you: yours, else your instance's, else the server's. A key itself is never shown.",
//     mcp="sources_list", read_only=True, errors=(404,),
// )
func ( handlers *Handlers ) listMySources( c fiber.Ctx , in *apidoc.None ) ( reply *sourceKeysReply , err error ) {
	reply , err = handlers.sourceKeys( c , security.UserFrom( c ).ID )
	return
}

// @route("POST /api/sources/{name}/key", summary="Set your own key for a source",
//     tag="Sources", errors=(404,),
//     description="Your zones are then asked about with your key instead of a shared one. It is stored encrypted and never shown again. An empty key removes it, and the shared one is used again if there is one.",
//     mcp="sources_set_key",
// )
func ( handlers *Handlers ) setMySourceKey( c fiber.Ctx , in *sourceKeyRequest ) ( reply *okReply , err error ) {
	reply , err = handlers.saveSourceKey( c , security.UserFrom( c ).ID , in )
	return
}

// @route("GET /api/admin/sources", summary="The instance's keys for aircraft sources",
//     tag="Sources", role=ADMIN,
//     description="The aircraft sources that take a key, and whether this instance has one for everyone in it. A key itself is never shown.",
//     mcp="admin_sources_list", read_only=True, errors=(404,),
// )
func ( handlers *Handlers ) listInstanceSources( c fiber.Ctx , in *apidoc.None ) ( reply *sourceKeysReply , err error ) {
	reply , err = handlers.sourceKeys( c , 0 )
	return
}

// @route("POST /api/admin/sources/{name}/key", summary="Set the instance's key for a source",
//     tag="Sources", role=ADMIN, errors=(404,),
//     description="Used for everyone in this instance who has no key of their own, in place of the server's. It is stored encrypted and never shown again. An empty key removes it.",
//     mcp="admin_sources_set_key",
// )
func ( handlers *Handlers ) setInstanceSourceKey( c fiber.Ctx , in *sourceKeyRequest ) ( reply *okReply , err error ) {
	reply , err = handlers.saveSourceKey( c , 0 , in )
	return
}
