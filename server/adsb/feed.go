package adsb

import (
	context "context"
	errors "errors"
	fmt "fmt"
	log "log"
	math "math"
	http "net/http"
	url "net/url"
	slices "slices"
	strconv "strconv"
	sync "sync"
	time "time"

	config "flyovernotifier/server/config"
	db "flyovernotifier/server/db"
	geo "flyovernotifier/server/geo"
	models "flyovernotifier/server/models"
)

const (
	// tick is how often the feed looks for a source that is due.
	tick = time.Second
	// askTimeout bounds one request.
	askTimeout = 12 * time.Second
	// keepFor is how long an aircraft stays after its last position. Past
	// about a minute a straight-line guess is no longer worth much.
	keepFor = 75 * time.Second
	// reserveAfter is how long an area goes unanswered before a reserve
	// source is asked about it.
	reserveAfter = 30 * time.Second
	// zoneTurns is how many turns zones that are behind take before a map
	// someone has open gets one.
	zoneTurns = 2
	// laneKept is how long a lane nobody needs is remembered, so a zone
	// switched off and on again does not forget a refusal.
	laneKept = time.Hour
	// Backing off after a failure: doubling from the first to the last.
	backoffFirst = 15 * time.Second
	backoffMax   = 10 * time.Minute
	// refusedWait is after a 4xx, which asking again soon will not change and
	// which adsb.fi counts toward blocking the address.
	refusedWait = 10 * time.Minute
	// waitMax caps what a service's own Retry-After can hold us to.
	waitMax = 24 * time.Hour
	// A turn rate is measured between reports this far apart: closer is
	// noise, further hides what happened between them.
	turnMinGap = 4 * time.Second
	turnMaxGap = 40 * time.Second
	// turnMaxDps is past any ordinary turn; more is a bad report.
	turnMaxDps = 6
)

// Key is one person's or one instance's own key for a source, used in place of
// the server's.
type Key struct {
	// Holder says whose it is: PersonHolder or InstanceHolder.
	Holder string
	// Secret is empty when the saved key could not be read.
	Secret string
	// Spend counts a request of that cost against this key's day (see
	// models.SpendSource).
	Spend func( source string , cost int , daily int , now time.Time ) ( ok bool , err error )
}

// ServerHolder is who holds the owner's keys, and the sources that need none.
const ServerHolder = ""

func InstanceHolder( scope string ) ( holder string ) {
	holder = "instance:" + scope
	return
}

func PersonHolder( scope string , user_id uint64 ) ( holder string ) {
	holder = fmt.Sprintf( "person:%s:%d" , scope , user_id )
	return
}

// Asker is one person: the circles they need, and the keys to ask with, by
// source name. A source without one here is asked with the server's key.
type Asker struct {
	Areas []Area
	// Views is what each map they have open shows, its middle first. These
	// are asked about in the turns Areas leave over, so that looking around
	// does not hold up alerts.
	Views [][]Area
	// Learning is the circles watched to learn what flies there, and the wide
	// ones of plane alerts. They share the turns of Views, and never cost a
	// reserve source a request.
	Learning []Area
	Keys     map[ string ]Key
	// Choice is the sources they want asked.
	Choice Choice
}

// place is a wanted circle as someone with that Choice sees it: only the
// sources they admit can answer for it.
type place struct {
	circle Area
	seen   Choice
}

func placeOf( area Area , choice Choice ) ( result place ) {
	result = place{ coarse( area ) , choice.Seen() }
	return
}

// answeredBy is whether a source's answer about an area is one for the place.
func ( wanted place ) answeredBy( source *Source , area Area ) ( result bool ) {
	result = wanted.seen.Admits( source.Name ) && covers( area , wanted.circle )
	return
}

// Status is how one source is doing with one key.
type Status struct {
	LastOK    time.Time
	LastError string
	LastCount int
	RetryAt   time.Time
}

type laneID struct {
	source string
	holder string
}

// lane is one source asked with one key, about the places of the people who
// use that key. Each has its own turn, waits and failures, so a key that is
// refused or used up holds back nobody else.
type lane struct {
	Status
	key      Key
	areas    []Area
	// views are the areas of open maps that areas do not already cover.
	views    []Area
	places   map[ place ]bool
	// asked is when each area was last asked about, by a main source.
	asked    map[ Area ]time.Time
	// run is how many turns in a row the views have been passed over.
	run      int
	wantedAt time.Time
	busy     bool
	// nextAt is when it may ask again at all, pacedAt when it may ask again
	// about somewhere it has asked about before.
	nextAt   time.Time
	pacedAt  time.Time
	failures int
	// token is what the key was last exchanged for, when the source needs
	// that. Only ask touches these, and one request is out at a time.
	token      string
	tokenFor   string
	tokenUntil time.Time
}

type fixID struct {
	hex    string
	source string
}

// fix is an older report kept to measure the turn from.
type fix struct {
	track float64
	at    time.Time
}

// Feed keeps the latest aircraft around the areas it is given. One goroutine
// decides who to ask; each request runs on its own.
type Feed struct {
	control  *db.Store
	settings *config.Holder
	client   *http.Client

	lock sync.Mutex
	// answered is when each wanted place was last answered for, by any source
	// it admits, with any key.
	answered map[ place ]time.Time
	// unheard is the places no answer has covered since they were wanted.
	unheard map[ place ]bool
	// reserved is when a reserve source was last asked about a place, so two
	// of them never spend a request on the same one at once.
	reserved map[ place ]time.Time
	// aircraft is by address and then by source, so that a person who wants
	// only some of the sources is shown nothing from the others.
	aircraft map[ string ]map[ string ]*Aircraft
	fixes    map[ fixID ]fix
	// medical is the aircraft a source has said are air ambulances. It is kept
	// after they are out of sight: only some sources name the owner, and
	// another may be the first to see the aircraft again.
	medical  map[ fixID ]bool
	// hidden is the same for those with a hidden owner.
	hidden   map[ fixID ]bool
	// trails is where each aircraft has been, oldest first (trail.go).
	trails   map[ fixID ][]heard
	lanes    map[ laneID ]*lane
	// tracks is for where flights began (departure.go), and traces for the
	// same from adsb.lol (trace.go).
	tracks   tracks
	traces   tracks
	// located is aircraft looked up by address (locate.go).
	located  locations

	stop    context.CancelFunc
	context context.Context
	done    sync.WaitGroup
}

func New( control *db.Store , settings *config.Holder ) ( feed *Feed ) {
	feed = &Feed{
		control:  control,
		settings: settings,
		client: &http.Client{
			Timeout: askTimeout,
			// A key goes out in a header: never follow it somewhere else.
			CheckRedirect: func( *http.Request , []*http.Request ) error { return http.ErrUseLastResponse },
		},
		answered: map[ place ]time.Time{},
		unheard:  map[ place ]bool{},
		reserved: map[ place ]time.Time{},
		aircraft: map[ string ]map[ string ]*Aircraft{},
		fixes:    map[ fixID ]fix{},
		medical:  map[ fixID ]bool{},
		hidden:   map[ fixID ]bool{},
		trails:   map[ fixID ][]heard{},
		lanes:    map[ laneID ]*lane{},
		tracks:   tracks{ known: map[ departureID ]departureAnswer{} },
		traces:   tracks{ known: map[ departureID ]departureAnswer{} },
		located:  locations{ known: map[ string ]location{} },
	}
	for _ , source := range Sources { feed.lanes[ laneID{ source.Name , ServerHolder } ] = &lane{} }
	feed.context , feed.stop = context.WithCancel( context.Background() )
	return
}

// Start begins asking. It is not a job in server/jobs: those start at most
// every 30 seconds, and this has to ask every few.
func ( feed *Feed ) Start() {
	feed.done.Add( 1 )
	go func() {
		defer feed.done.Done()
		ticker := time.NewTicker( tick )
		defer ticker.Stop()
		for {
			select {
			case <-feed.context.Done():
				return
			case <-ticker.C:
				feed.step( time.Now() )
			}
		}
	}()
}

// Close stops asking and waits for requests in flight, which it cancels.
func ( feed *Feed ) Close() {
	feed.stop()
	feed.done.Wait()
}

// Watch replaces who is asked for. No areas, no requests.
func ( feed *Feed ) Watch( askers []Asker ) {
	now := time.Now()
	wanted := map[ laneID ][]Area{}
	viewed := map[ laneID ][]Area{}
	keys := map[ laneID ]Key{}
	places := map[ laneID ]map[ place ]bool{}
	every := map[ place ]bool{}
	for _ , asker := range askers {
		for _ , area := range asker.Areas { every[ placeOf( area , asker.Choice ) ] = true }
		middles , all := []Area{} , []Area{}
		for _ , view := range asker.Views {
			if len( view ) > 0 { middles = append( middles , view[ 0 ] ) }
			all = append( all , view... )
		}
		for _ , area := range all { every[ placeOf( area , asker.Choice ) ] = true }
		for _ , area := range asker.Learning { every[ placeOf( area , asker.Choice ) ] = true }
		for _ , source := range Sources {
			if asker.Choice.Wants( source.Name ) == false { continue }
			id := laneID{ source.Name , ServerHolder }
			if key , own := asker.Keys[ source.Name ]; own && source.TakesKey() {
				id.holder = key.Holder
				keys[ id ] = key
			}
			wanted[ id ] = append( wanted[ id ] , asker.Areas... )
			if places[ id ] == nil { places[ id ] = map[ place ]bool{} }
			// A reserve source has too few requests for the whole of a wide map.
			views := slices.Concat( all , asker.Learning )
			if source.Reserve { views = middles }
			viewed[ id ] = append( viewed[ id ] , views... )
			for _ , area := range append( views[ :len( views ):len( views ) ] , asker.Areas... ) { places[ id ][ placeOf( area , asker.Choice ) ] = true }
		}
	}

	plans , view_plans := map[ laneID ][]Area{} , map[ laneID ][]Area{}
	for id , areas := range wanted {
		plans[ id ] = FindSource( id.source ).plan( areas )
		for _ , view := range FindSource( id.source ).plan( viewed[ id ] ) {
			if slices.ContainsFunc( plans[ id ] , func( area Area ) bool { return covers( area , view ) } ) == false { view_plans[ id ] = append( view_plans[ id ] , view ) }
		}
	}

	feed.lock.Lock()
	defer feed.lock.Unlock()
	for id := range wanted {
		state , known := feed.lanes[ id ]
		// A changed key starts afresh. A request still out with the old one
		// reports to the old lane, which nobody reads any more.
		if known == false || state.key.Secret != keys[ id ].Secret {
			state = &lane{}
			feed.lanes[ id ] = state
		}
		state.key , state.areas , state.views , state.places , state.wantedAt = keys[ id ] , plans[ id ] , view_plans[ id ] , places[ id ] , now
		for area , when := range state.asked {
			if now.Sub( when ) > keepFor { delete( state.asked , area ) }
		}
	}
	for id , state := range feed.lanes {
		if len( plans[ id ] ) + len( view_plans[ id ] ) > 0 { continue }
		state.areas , state.views , state.places = nil , nil , nil
		if id.holder != ServerHolder && now.Sub( state.wantedAt ) > laneKept { delete( feed.lanes , id ) }
	}

	answered := map[ place ]time.Time{}
	for each := range every {
		when , known := feed.answered[ each ]
		// A new place gets its grace from now, so the main sources are tried
		// before a reserve one is.
		if known == false {
			when = now
			feed.unheard[ each ] = true
		}
		answered[ each ] = when
	}
	for each := range feed.reserved {
		if every[ each ] == false { delete( feed.reserved , each ) }
	}
	for each := range feed.unheard {
		if every[ each ] == false { delete( feed.unheard , each ) }
	}
	feed.answered = answered
}

// Waiting is whether any of these areas has not been answered for yet since
// someone first wanted it.
func ( feed *Feed ) Waiting( areas []Area , choice Choice ) ( result bool ) {
	feed.lock.Lock()
	defer feed.lock.Unlock()
	for _ , area := range areas {
		wanted := placeOf( area , choice )
		_ , known := feed.answered[ wanted ]
		if known == false || feed.unheard[ wanted ] { result = true }
	}
	return
}

// Aircraft is everything known now to someone with that Choice: the freshest
// position of each aircraft from the sources they admit, with what only
// another of those knows filled in. The values are copies.
func ( feed *Feed ) Aircraft( choice Choice ) ( list []Aircraft ) {
	feed.lock.Lock()
	defer feed.lock.Unlock()
	list = make( []Aircraft , 0 , len( feed.aircraft ) )
	oldest := time.Now().Add( -keepFor )
	for hex , reports := range feed.aircraft {
		for name , report := range reports {
			if report.SeenAt.Before( oldest ) == false { continue }
			delete( reports , name )
			delete( feed.fixes , fixID{ hex , name } )
			delete( feed.trails , fixID{ hex , name } )
		}
		if len( reports ) == 0 {
			delete( feed.aircraft , hex )
			continue
		}
		var freshest *Aircraft
		for _ , source := range Sources {
			report := reports[ source.Name ]
			if report == nil || choice.Admits( source.Name ) == false { continue }
			if freshest == nil || report.SeenAt.After( freshest.SeenAt ) { freshest = report }
		}
		if freshest == nil { continue }
		merged := *freshest
		for _ , source := range Sources {
			if choice.Admits( source.Name ) == false { continue }
			if report := reports[ source.Name ]; report != nil { fill( &merged , report ) }
			if feed.medical[ fixID{ hex , source.Name } ] { merged.Medical = true }
			if feed.hidden[ fixID{ hex , source.Name } ] { merged.HiddenOwner = true }
		}
		if merged.Military { merged.Medical = false }
		list = append( list , merged )
	}
	return
}

// StatusOf is how a source is doing with one holder's key.
func ( feed *Feed ) StatusOf( holder string , name string ) ( status Status ) {
	feed.lock.Lock()
	defer feed.lock.Unlock()
	if state , known := feed.lanes[ laneID{ name , holder } ]; known { status = state.Status }
	return
}

// Retry forgets a source's failures with the server's key, for after that key
// or the source's switch changed.
func ( feed *Feed ) Retry( name string ) {
	feed.lock.Lock()
	defer feed.lock.Unlock()
	state , known := feed.lanes[ laneID{ name , ServerHolder } ]
	if known == false { return }
	state.failures , state.nextAt , state.RetryAt , state.LastError = 0 , time.Time{} , time.Time{} , ""
}

// Forget drops what is known about a person's or an instance's key after it
// changed. The next Watch brings the new one.
func ( feed *Feed ) Forget( holder string , name string ) {
	if holder == ServerHolder { return }
	feed.lock.Lock()
	defer feed.lock.Unlock()
	delete( feed.lanes , laneID{ name , holder } )
}

// Healthy is whether all of one person's areas have been answered for lately,
// by sources they admit.
func ( feed *Feed ) Healthy( areas []Area , choice Choice ) ( ok bool ) {
	feed.lock.Lock()
	defer feed.lock.Unlock()
	ok = true
	for _ , area := range areas {
		when , known := feed.answered[ placeOf( area , choice ) ]
		if known && time.Since( when ) > 2 * reserveAfter { ok = false }
	}
	return
}

// step asks every source that is due, with each key, about its next area.
func ( feed *Feed ) step( now time.Time ) {
	settings := feed.settings.Get().Flyover
	if settings.Enabled == false { return }
	for _ , source := range Sources {
		due := feed.due( source , now )
		if len( due ) == 0 { continue }
		record , err := models.GetSource( feed.control , 0 , source.Name )
		if err != nil || record.Off { continue }
		for _ , each := range due {
			state , key , err := each.state , each.key , error( nil )
			if key.Holder == ServerHolder {
				key , err = feed.serverKey( record )
				if err == nil && key.Secret == "" && source.NeedsKey { continue }
				if err != nil { log.Printf( "[adsb] %s: its key could not be read: %v" , source.Name , err ) }
			}
			// Nobody else's lane exists without a key, so an empty one there
			// is a key that did not open.
			if err != nil || ( key.Holder != ServerHolder && key.Secret == "" ) {
				feed.failed( source , state , now , "its key could not be read" , refusedWait )
				continue
			}
			// Looked up only now: an earlier lane may have just asked a
			// reserve source about the same place.
			area , found := feed.next( source , state , now )
			if found == false { continue }
			if daily := source.DailyLimit( key.Secret != "" ); daily > 0 {
				cost := 1
				if source.cost != nil { cost = source.cost( area ) }
				allowed , spend_err := key.Spend( source.Name , cost , daily , now )
				if spend_err != nil { continue }
				if allowed == false {
					tomorrow := now.UTC().Truncate( 24 * time.Hour ).Add( 24 * time.Hour )
					feed.failed( source , state , now , "today's requests are used up" , tomorrow.Sub( now ) )
					continue
				}
			}
			feed.begin( source , state , area , now )
			feed.done.Add( 1 )
			go func() {
				defer feed.done.Done()
				feed.ask( source , state , settings , key.Secret , area )
			}()
		}
	}
}

// serverKey is the owner's key for a source, with an empty Secret when there
// is none.
func ( feed *Feed ) serverKey( record *models.SourceRecord ) ( key Key , err error ) {
	key.Spend = func( name string , cost int , daily int , now time.Time ) ( ok bool , err error ) {
		ok , err = models.SpendSource( feed.control , 0 , name , cost , daily , now )
		return
	}
	key.Secret , err = record.OpenKey( feed.control )
	return
}

// dueLane carries a copy of the lane's key, which Watch may replace.
type dueLane struct {
	state *lane
	key   Key
}

// due is a source's lanes that have an area to ask about now.
func ( feed *Feed ) due( source *Source , now time.Time ) ( result []dueLane ) {
	feed.lock.Lock()
	defer feed.lock.Unlock()
	for id , state := range feed.lanes {
		if id.source != source.Name { continue }
		if _ , found := feed.nextLocked( source , state , now ); found { result = append( result , dueLane{ state , state.key } ) }
	}
	return
}

func ( feed *Feed ) next( source *Source , state *lane , now time.Time ) ( area Area , due bool ) {
	feed.lock.Lock()
	defer feed.lock.Unlock()
	area , due = feed.nextLocked( source , state , now )
	return
}

// nextLocked is the area a lane should ask about, if it is due at all. A main
// source takes the one asked about longest ago: of the zones' once that was
// source.Every ago, else of the views'. With too many of both to keep up with
// a view gets one turn after every zoneTurns. Somewhere not asked about yet
// goes first. A reserve source gets the one that has waited longest, once it
// has waited too long.
func ( feed *Feed ) nextLocked( source *Source , state *lane , now time.Time ) ( area Area , due bool ) {
	if len( state.areas ) + len( state.views ) == 0 || state.busy || now.Before( state.nextAt ) { return }
	if source.Reserve == false {
		// Somewhere new does not wait for the pace kept by what is known.
		if now.Before( state.pacedAt ) {
			for _ , each := range append( state.areas[ :len( state.areas ):len( state.areas ) ] , state.views... ) {
				if state.asked[ each ].IsZero() {
					area , due = each , true
					return
				}
			}
			return
		}
		oldest := func( areas []Area ) ( found Area ) {
			for index , each := range areas {
				if index == 0 || state.asked[ each ].Before( state.asked[ found ] ) { found = each }
			}
			return
		}
		area , due = oldest( state.areas ) , true
		if len( state.views ) == 0 { return }
		overdue := len( state.areas ) > 0 && now.Sub( state.asked[ area ] ) >= source.Every
		if overdue == false || ( state.run >= zoneTurns && len( state.areas ) > 1 ) { area = oldest( state.views ) }
		return
	}
	waited := reserveAfter
	for _ , each := range append( state.areas[ :len( state.areas ):len( state.areas ) ] , state.views... ) {
		for wanted := range state.places {
			if wanted.answeredBy( source , each ) == false { continue }
			if now.Sub( feed.reserved[ wanted ] ) < askTimeout + tick { continue }
			if since := now.Sub( feed.answered[ wanted ] ); since >= waited { area , due , waited = each , true , since }
		}
	}
	return
}

func ( feed *Feed ) begin( source *Source , state *lane , area Area , now time.Time ) {
	feed.lock.Lock()
	defer feed.lock.Unlock()
	state.busy = true
	if state.asked == nil { state.asked = map[ Area ]time.Time{} }
	state.asked[ area ] = now
	state.run++
	if slices.Contains( state.areas , area ) == false { state.run = 0 }
	if source.Reserve {
		for wanted := range feed.answered {
			if wanted.answeredBy( source , area ) { feed.reserved[ wanted ] = now }
		}
	}
	state.pacedAt = now.Add( source.gap( len( state.areas ) + len( state.views ) ) )
	state.nextAt = state.pacedAt
	if source.Reserve == false { state.nextAt = now.Add( source.Gap ) }
}

// failed notes a failure. wait is how long to leave the source alone; 0 backs
// off further with each failure in a row.
func ( feed *Feed ) failed( source *Source , state *lane , now time.Time , message string , wait time.Duration ) {
	feed.lock.Lock()
	defer feed.lock.Unlock()
	state.busy = false
	state.failures++
	if wait <= 0 {
		wait = time.Duration( math.Min( float64( backoffMax ) , float64( backoffFirst ) * math.Pow( 2 , float64( min( state.failures - 1 , 10 ) ) ) ) )
	}
	state.nextAt = now.Add( min( wait , waitMax ) )
	state.RetryAt = state.nextAt
	if message != state.LastError { log.Printf( "[adsb] %s: %s" , source.Name , message ) }
	state.LastError = message
}

// ask makes one request and takes in the answer.
func ( feed *Feed ) ask( source *Source , state *lane , settings config.FlyoverSection , key string , area Area ) {
	if source.token != nil && key != "" {
		token , err := feed.tokenOf( source , state , settings , key )
		if err != nil {
			if feed.context.Err() != nil { return }
			wait := time.Duration( 0 )
			if errors.Is( err , errKeyRefused ) { wait = refusedWait }
			feed.failed( source , state , time.Now() , plain( err ) , wait )
			return
		}
		key = token
	}
	request , err := source.request( settings , key , area )
	if err != nil {
		feed.failed( source , state , time.Now() , "its address could not be used" , refusedWait )
		return
	}
	response , err := feed.client.Do( request.WithContext( feed.context ) )
	if err != nil {
		if feed.context.Err() != nil { return }
		feed.failed( source , state , time.Now() , plain( err ) , 0 )
		return
	}
	defer response.Body.Close()
	now := time.Now()
	if response.StatusCode != http.StatusOK {
		if response.StatusCode == http.StatusUnauthorized { state.token = "" }
		wait := retryAfter( response.Header )
		if wait == 0 && response.StatusCode < 500 { wait = refusedWait }
		if response.StatusCode == http.StatusTooManyRequests { wait = max( wait , time.Minute ) }
		message := fmt.Sprintf( "answered %d" , response.StatusCode )
		if response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden { message += ": the key was refused" }
		feed.failed( source , state , now , message , wait )
		return
	}
	parse := source.parse
	if parse == nil { parse = Parse }
	list , err := parse( response.Body , source.Name , now )
	if err != nil {
		feed.failed( source , state , now , err.Error() , 0 )
		return
	}
	feed.take( source , state , area , list , now , exhausted( response.Header ) )
}

// tokenOf is what to send for a key that has to be exchanged first. It is
// kept until shortly before it ends.
func ( feed *Feed ) tokenOf( source *Source , state *lane , settings config.FlyoverSection , key string ) ( token string , err error ) {
	if state.token == "" || state.tokenFor != key || time.Now().After( state.tokenUntil ) {
		fresh , lasts , fetch_err := fetchToken( feed.context , feed.client , source.token( settings ) , key )
		if fetch_err != nil {
			err = fetch_err
			return
		}
		state.token , state.tokenFor , state.tokenUntil = fresh , key , time.Now().Add( lasts )
	}
	token = state.token
	return
}

// plain is an error without the address: the http package quotes the whole
// URL, and with it the area.
func plain( err error ) ( message string ) {
	var wrapped *url.Error
	if errors.As( err , &wrapped ) { err = wrapped.Err }
	message = err.Error()
	return
}

// retryAfter reads a wait in seconds or as a date. 0 is none given. OpenSky
// has a header of its own for it.
func retryAfter( header http.Header ) ( wait time.Duration ) {
	value := header.Get( "Retry-After" )
	if value == "" { value = header.Get( "X-Rate-Limit-Retry-After-Seconds" ) }
	if seconds , err := strconv.Atoi( value ); err == nil {
		if seconds > 0 { wait = time.Duration( seconds ) * time.Second }
		return
	}
	if when , err := http.ParseTime( value ); err == nil { wait = max( time.Until( when ) , 0 ) }
	return
}

// exhausted is how long until the quota returns, when an answer says it was
// the last one. adsb.lol sends these headers.
func exhausted( header http.Header ) ( wait time.Duration ) {
	if header.Get( "X-RateLimit-Remaining" ) != "0" { return }
	if seconds , err := strconv.Atoi( header.Get( "X-RateLimit-Reset" ) ); err == nil && seconds > 0 { wait = time.Duration( seconds ) * time.Second }
	return
}

// take merges an answer in with what the same source said before: the freshest
// position of each aircraft wins, and what an answer leaves out is kept.
func ( feed *Feed ) take( source *Source , state *lane , area Area , list []*Aircraft , now time.Time , wait time.Duration ) {
	feed.lock.Lock()
	defer feed.lock.Unlock()
	if state.LastError != "" { log.Printf( "[adsb] %s: answering again" , source.Name ) }
	state.busy , state.failures = false , 0
	state.LastOK , state.LastError , state.LastCount , state.RetryAt = now , "" , len( list ) , time.Time{}
	if wait > 0 {
		state.nextAt = now.Add( min( wait , waitMax ) )
		state.RetryAt = state.nextAt
	}
	for wanted := range feed.answered {
		if wanted.answeredBy( source , area ) {
			feed.answered[ wanted ] = now
			delete( feed.unheard , wanted )
		}
	}
	for _ , fresh := range list {
		if fresh.Medical { feed.medical[ fixID{ fresh.Hex , source.Name } ] = true }
		if fresh.HiddenOwner { feed.hidden[ fixID{ fresh.Hex , source.Name } ] = true }
		if feed.aircraft[ fresh.Hex ] == nil { feed.aircraft[ fresh.Hex ] = map[ string ]*Aircraft{} }
		known := feed.aircraft[ fresh.Hex ][ source.Name ]
		if known != nil && fresh.SeenAt.After( known.SeenAt ) == false {
			fill( known , fresh )
			continue
		}
		if known != nil { fill( fresh , known ) }
		feed.measureTurn( fresh , known )
		feed.keepTrail( fresh )
		feed.aircraft[ fresh.Hex ][ source.Name ] = fresh
	}
}

// fill copies into to what it lacks and from has.
func fill( to *Aircraft , from *Aircraft ) {
	if to.Flight == "" { to.Flight = from.Flight }
	if to.Registration == "" { to.Registration = from.Registration }
	if to.Type == "" { to.Type = from.Type }
	if to.Description == "" { to.Description = from.Description }
	if to.Category == "" { to.Category = from.Category }
	if to.Owner == "" { to.Owner = from.Owner }
	to.Military = to.Military || from.Military
	to.Medical = to.Medical || from.Medical
	to.HiddenOwner = to.HiddenOwner || from.HiddenOwner
}

// measureTurn works out how fast the track is changing, between reports from
// one source. The older report is kept until it is far enough back to measure from.
func ( feed *Feed ) measureTurn( fresh *Aircraft , known *Aircraft ) {
	if fresh.HasVector == false { return }
	id := fixID{ fresh.Hex , fresh.Source }
	old , has := feed.fixes[ id ]
	gap := fresh.SeenAt.Sub( old.at )
	if has == false || gap > turnMaxGap {
		feed.fixes[ id ] = fix{ track: fresh.TrackDeg , at: fresh.SeenAt }
		return
	}
	if gap < turnMinGap {
		if known != nil { fresh.TurnDps = known.TurnDps }
		return
	}
	rate := geo.Turn( old.track , fresh.TrackDeg ) / gap.Seconds()
	if math.Abs( rate ) <= turnMaxDps { fresh.TurnDps = rate }
	feed.fixes[ id ] = fix{ track: fresh.TrackDeg , at: fresh.SeenAt }
}
