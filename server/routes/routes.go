// Package routes contains one file per group of endpoints, plus this file,
// which is the only place that knows the full URL map.
//
// The API here stays deliberately small: it covers logging in, managing who
// can log in, issuing the API keys that let non-browser callers in, and
// reading the UI's text. Everything else an app does belongs in a new file in
// this package (server side) and in static/js/ (browser side) -- see
// references/architecture.md for where the line sits and why.
package routes

import (
	json "encoding/json"
	errors "errors"
	log "log"
	sync "sync"

	fiber "github.com/gofiber/fiber/v3"

	apidoc "flyovernotifier/server/apidoc"
	brand "flyovernotifier/server/brand"
	adsb "flyovernotifier/server/adsb"
	changes "flyovernotifier/server/changes"
	config "flyovernotifier/server/config"
	db "flyovernotifier/server/db"
	instances "flyovernotifier/server/instances"
	livereload "flyovernotifier/server/livereload"
	errorpage "flyovernotifier/server/errorpage"
	flights "flyovernotifier/server/flights"
	flyover "flyovernotifier/server/flyover"
	jobs "flyovernotifier/server/jobs"
	language "flyovernotifier/server/language"
	logs "flyovernotifier/server/logs"
	middleware "flyovernotifier/server/middleware"
	metrics "flyovernotifier/server/metrics"
	mcp "flyovernotifier/server/mcp"
	models "flyovernotifier/server/models"
	places "flyovernotifier/server/places"
	push "flyovernotifier/server/push"
	security "flyovernotifier/server/security"
	static "flyovernotifier/server/static"
	webhooks "flyovernotifier/server/webhooks"
	stream "flyovernotifier/server/stream"
)

// Handlers carries the dependencies every route needs. Passing this in
// rather than reaching for package-level globals is what makes the handlers
// testable and keeps the wiring visible in main.go.
type Handlers struct {
	// Instances is control.db and every instance's database. A handler
	// never reaches for one itself: it reads the one its request is bound
	// to, handlers.store( c ) (spec INST-7). Only the owner's Instances
	// screen works on the registry.
	Instances *instances.Manager
	// Settings is the running configuration: read it through cfg(), once per
	// request, since config.yaml can change while the server runs.
	Settings *config.Holder
	Guard    *security.Guard
	Language *language.Language
	Static   *static.Server
	Pins     *models.AttemptGuard[ models.ScopedID ]
	// Codes counts wrong two-factor codes per account, wherever they are
	// typed. Six digits with a window of three steps would otherwise fall to
	// a patient guesser.
	Codes *models.AttemptGuard[ models.ScopedID ]
	// Per name typed, not per account, so a lockout does not say which names
	// are real; and per address, across names.
	PasswordNames     *models.AttemptGuard[ string ]
	PasswordAddresses *models.AttemptGuard[ string ]
	// Version is reported to MCP clients as serverInfo.version, and to the
	// page on every API reply (X-App-Version) so it can notice an upgrade.
	Version string
	// Skill and SkillCommit are the webserver skill and its commit this app
	// was scaffolded from (.skill-origin.yaml, stamped at build time), for
	// /api/me. Empty when the build had no such file.
	Skill       string
	SkillCommit string
	// Changes tells open pages that something they show has changed (one
	// stream per page, server/changes), set by main.go. Nil tells nobody.
	Changes *changes.Notifier
	// LiveReload is set by main.go when server.live_reload says open pages
	// hear about frontend changes. Nil, the route does not exist.
	LiveReload *livereload.Watcher
	// Logs is the activity log (server/logs), set by main.go after New. Nil
	// or switched off, nothing is logged and its routes answer 404
	// (RequireLogs).
	Logs *logs.Logger
	// Jobs is the background job registry (server/jobs), set by main.go.
	Jobs *jobs.Registry
	// Webhooks is how a route says something happened (server/webhooks), set
	// by main.go. Nil is fine: nothing is sent.
	Webhooks *webhooks.Dispatcher
	// Feed is the aircraft around every watched place (server/adsb), Live
	// where the people with follow zones are (server/flyover), and Notifier
	// how a message reaches someone (server/push). New makes them; main.go
	// starts the feed.
	Feed     *adsb.Feed
	Live     *flyover.Live
	Arrivals *flyover.Arrivals
	// Views is the maps people have open, which the feed asks about too.
	Views    *flyover.Views
	Notifier *push.Notifier
	// Passed is the visits to a zone that are not written down yet
	// (flyover.Engine), set by main.go. Nil is fine: there are none.
	Passed   func( scope string , zone *models.Zone ) []models.Visit
	// Routes is the airports flights go between (server/flights).
	Routes   *flights.Routes
	// Airports is the list of every airport there is (server/flights).
	Airports *flights.Airports
	// Origins puts together one aircraft's flight from everything that knows
	// about it (server/flights).
	Origins  *flights.Origins
	// Places finds a place by its name (server/places).
	Places   *places.Finder
	// Tiles is Google's map, for the people who search with Google.
	Tiles    *places.Tiles
	// Metrics counts requests for /metrics, set by main.go.
	Metrics *metrics.Recorder
	// LogStreams is who has the Logs screen open with Live on, one hub per
	// scope, set by main.go.
	LogStreams *stream.Hubs
	// ErrorPages is what a browser gets while the app is in maintenance mode,
	// set by main.go. Nil is fine: everyone gets the JSON answer.
	ErrorPages *errorpage.Pages
	// OpenAPI is config/api.json, set by main.go.
	OpenAPI []byte
	// APIDoc is config/api.md, set by main.go: the /docs/api page reads it.
	APIDoc []byte
	// MCPManifest is config/mcp.json, set by main.go.
	MCPManifest []byte
	// MCPDoc is config/mcp.md, set by main.go: the /docs/mcp page reads it.
	MCPDoc []byte
	// MCP is the /mcp server, with every tool registered, set by Register.
	MCP *mcp.Server

	uploads       models.UploadLocks
	uiEventBudget eventBudget
	readiness     readiness
	tileMeter     tileMeter
	sharedLooks   sharedLooks
	// mapLinks is held while a map's address changes.
	mapLinks      sync.Mutex
}

func New( manager *instances.Manager , settings *config.Holder , guard *security.Guard , lang *language.Language , static_server *static.Server , version string ) ( handlers *Handlers ) {
	handlers = &Handlers{
		Instances: manager,
		Settings: settings,
		Guard:    guard,
		Language: lang,
		Static:   static_server,
		Pins:     models.NewAttemptGuard[ models.ScopedID ]( models.AttemptMaxFailures ),
		Codes:    models.NewAttemptGuard[ models.ScopedID ]( models.AttemptMaxFailures ),
		PasswordNames:     models.NewAttemptGuard[ string ]( models.AttemptMaxFailures ),
		PasswordAddresses: models.NewAttemptGuard[ string ]( passwordAddressMaxFailures ),
		Version:  version,
		Feed:     adsb.New( manager.Control() , settings ),
		Live:     flyover.NewLive(),
		Arrivals: flyover.NewArrivals(),
		Views:    flyover.NewViews(),
		Routes:   flights.NewRoutes(),
		Airports: flights.NewAirports(),
		Places:   places.NewFinder(),
		Tiles:    places.NewTiles(),
		Notifier: push.NewNotifier( manager , settings ),
	}
	handlers.Origins = flights.NewOrigins( handlers.Feed , handlers.Routes , handlers.Airports , settings )
	return
}

//go:generate go run ../apidoc/gen

// Register wires every route. The API routes are declared beside their
// handlers, each with its // @route(...) declaration, and mountDeclared
// (routes_generated.go, written by go generate) mounts them, the most
// specific path first, each behind the guards its declaration says:
//
//   - Anyone signed in, by a browser session or an API key, is the default.
//     role=Admin is the admins, and role=Owner the owner from a browser
//     session; everyone else gets the 404 an unknown route gets.
//   - access=SessionOnly turns an API key away. It guards what a key must
//     not reach: minting and managing API keys, your own password, PIN and
//     two-factor, other people's files. A key that could do those could
//     turn itself into a session or carry off every account's files.
//   - An admin-scoped key may manage accounts and hand out login and invite
//     links. Every link records the key that made it, and revoking or
//     deleting that key voids the links it made that can still be used
//     (models.RevokeAPIKey), so revoking a leaked key still ends what it
//     could hand out. Who may delete or demote whom is in the models.
//   - access=Public needs no sign-in: logging in, the UI's text, health.
//   - A feature that can be switched off while the server runs has a switch
//     in featureGuards: its routes answer 404 while it is off, before
//     anything else is asked.
//
// Read routes_generated.go to see the whole surface of this server. Only the
// pages a link opens and the catch-alls are written out here.
func ( handlers *Handlers ) Register( app *fiber.App ) {
	// Resolve the session once, before anything else looks at the request.
	app.Use( handlers.Guard.LoadUser )
	apidoc.CheckCSRF = handlers.Guard.CheckCSRF
	apidoc.LogFailure = bulkFailure

	// Every API reply says which build answered it, so a page left open
	// across a deploy finds out on its next call (static/js/fresh.js).
	app.Use( "/api" , func( c fiber.Ctx ) ( err error ) {
		c.Set( "X-App-Version" , handlers.Version )
		err = c.Next()
		return
	} )

	// Next, because it needs to know who is asking and has to come before
	// every route below. See maintenance.go.
	app.Use( handlers.Maintenance )

	// A viewer reads and changes nothing: one rule for every route, so a
	// route added later cannot forget it (security.ViewOnly).
	app.Use( handlers.Guard.ViewOnly )

	// The pages a login link and an invite link open. Opening one only shows
	// a page; the link is spent by the POST that page sends when the person
	// confirms. See auth.go and join.go.
	app.Get( "/login/*" , handlers.ShowLoginPage )
	app.Get( "/i/:scope" , handlers.ShowInstanceSignIn )
	app.Get( "/view/*" , handlers.ShowViewPage )
	app.Get( "/join/*" , handlers.ShowJoinPage )
	app.Get( "/m/*" , handlers.ShowMapPage )
	// Where an older kind of saved map was: bookmarks still name them.
	app.Get( "/maps/*" , func( c fiber.Ctx ) error { return c.Redirect().To( "/map" ) } )
	// Pages that are now the one at /alerts.
	for _ , old := range []string{ "/zones" , "/plane-alerts" } {
		app.Get( old , func( c fiber.Ctx ) error { return c.Redirect().To( "/alerts" ) } )
	}
	// The readable API and MCP references, for an app with no app.repo to
	// link to (api_docs_md.go).
	app.Get( "/docs/*" , handlers.ShowDocsPage )

	// MCP: agents calling the app with an API key (see server/mcp and
	// mcp_tools.go). Every tool runs at the key's effective role, so this is
	// the API in another shape, not a wider one.
	mcp_server := mcp.New( handlers.Settings.Boot().ProjectName , handlers.Version )
	handlers.registerMCPTools( mcp_server )
	mcp_server.Instructions = handlers.mcpInstructions
	handlers.MCP = mcp_server

	handlers.mountDeclared( app )

	// Open pages wait here to hear about a change to the frontend
	// (server.live_reload; server/livereload, static/js/live.js). Not part of
	// the API.
	if handlers.LiveReload != nil {
		app.Get( "/api/live" , handlers.LiveReload.Handler )
	}

	// Any other /api/ path is a JSON 404, not a static page.
	app.Get( "/api/*" , func( c fiber.Ctx ) ( err error ) {
		err = apidoc.Refuse( c , fiber.StatusNotFound , "not found" , "" )
		return
	} )

	// The icon in every size, the web manifest and /js/brand.js, made from
	// app.name, app.accent and app.initials (server/brand). Before the
	// catch-all, so they win over any file of the same name.
	brand.New( handlers.Settings , handlers.Static.FS() ).Register( app )

	// Catch-all static serving. Must be registered last -- it matches every
	// remaining path, so anything added after this line never runs.
	app.Get( "/*" , handlers.Static.Handler )
}

// featureGuards are the switches of the features that can be off while the
// server runs, by feature name: a route whose op says feature=x answers 404
// while x is off, exactly what an unregistered route would say. The route
// table puts the switch in front of every other guard. apidoc/gen reads
// this map's keys.
func ( handlers *Handlers ) featureGuards() ( guards map[string]fiber.Handler ) {
	guards = map[string]fiber.Handler{
		"invite_links": handlers.RequireInviteLinks,
		"passwords":    handlers.RequirePasswords,
		"two_factor":   handlers.RequireTwoFactor,
		"files":        handlers.RequireFiles,
		"webhooks":     handlers.RequireWebhooks,
		"api_keys":     handlers.RequireAPIKeys,
		"mcp":          handlers.RequireMCP,
		"metrics":      handlers.RequireMetrics,
		"logs":         handlers.RequireLogs,
	}
	return
}

func ( handlers *Handlers ) cfg() ( cfg *config.Config ) {
	cfg = handlers.Settings.Get()
	return
}

// RequireMCP makes /mcp answer 404 while server.mcp or auth.api_keys is off.
func ( handlers *Handlers ) RequireMCP( c fiber.Ctx ) ( err error ) {
	cfg := handlers.cfg()
	if cfg.MCPEnabled == false || cfg.APIKeysEnabled == false {
		err = notFound( c , "not found" )
		return
	}
	err = c.Next()
	return
}

// notFound keeps an error body the shape every refusal has, so the frontend
// has one shape to handle and no guard accidentally leaks internal detail.
func notFound( c fiber.Ctx , message string ) ( err error ) {
	err = apidoc.Refuse( c , fiber.StatusNotFound , message , "" )
	return
}

func forbidden( c fiber.Ctx , message string ) ( err error ) {
	err = apidoc.Refuse( c , fiber.StatusForbidden , message , "" )
	return
}

// restoreRefusal answers each way a restore can be refused.
func restoreRefusal( cause error ) ( refused *refusal ) {
	switch {
	case errors.Is( cause , models.ErrRestoreGone ):
		refused = refuse( fiber.StatusNotFound , cause.Error() )
	case errors.Is( cause , models.ErrRestoreForbidden ):
		refused = refuse( fiber.StatusForbidden , cause.Error() )
	case errors.Is( cause , models.ErrRestoreOutranked ):
		refused = refuse( fiber.StatusForbidden , cause.Error() )
	case errors.Is( cause , models.ErrRestoreExpired ):
		refused = refuse( fiber.StatusConflict , cause.Error() )
	case errors.Is( cause , models.ErrAPIKeyLimit ):
		refused = refuse( fiber.StatusConflict , "its owner already has the maximum number of live API keys" )
	case errors.Is( cause , models.ErrOwnerProtected ):
		refused = refuse( fiber.StatusForbidden , "nobody can restore the owner account's keys" ).coded( apidoc.CodeOwnerProtected )
	case errors.Is( cause , models.ErrOwnerRequired ):
		refused = refuse( fiber.StatusForbidden , "only the owner can restore an admin account's keys" ).coded( apidoc.CodeOwnerRequired )
	default:
		refused = internalFailure( cause )
	}
	return
}

// serverError ends a request that failed on our side. It writes nothing:
// handing cause back up is what gets it to the log, and to the ErrorHandler
// (server/middleware/errors.go), which answers with the generic message and a
// reference the person can quote. The cause itself never reaches them.
func serverError( _ fiber.Ctx , cause error ) ( err error ) {
	err = cause
	if err == nil {
		err = errors.New( "internal error" )
	}
	return
}

// bulkFailure logs an item of a bulk request that failed on our side, the
// way the ErrorHandler logs a request, and answers the reference to it.
func bulkFailure( c fiber.Ctx , cause error ) ( request_id string ) {
	request_id = middleware.RequestIDFrom( c )
	log.Printf( "[error] %s %s %s (bulk item): %v" , request_id , c.Method() , c.Path() , cause )
	return
}

// jsonObjects is rows as the JSON objects they encode to, for a reply that
// passes on what another package keeps without saying its shape.
func jsonObjects[ T any ]( rows []T ) ( objects []map[string]any , err error ) {
	objects = []map[string]any{}
	encoded , err := json.Marshal( rows )
	if err != nil { return }
	err = json.Unmarshal( encoded , &objects )
	if objects == nil { objects = []map[string]any{} }
	return
}

// store is the one database this request may read: its own instance's, or
// control.db on the owner's own screens (security.StoreFrom).
func ( handlers *Handlers ) store( c fiber.Ctx ) ( store *db.Store ) {
	store = security.StoreFrom( c )
	return
}
