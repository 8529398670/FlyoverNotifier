package adsb

import (
	context "context"
	errors "errors"
	fmt "fmt"
	log "log"
	math "math"
	http "net/http"
	url "net/url"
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

// Status is how one source is doing, for the owner's Sources screen.
type Status struct {
	LastOK    time.Time
	LastError string
	LastCount int
	RetryAt   time.Time
}

type sourceState struct {
	Status
	busy     bool
	nextAt   time.Time
	turn     int
	failures int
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

	lock     sync.Mutex
	areas    []Area
	answered map[ Area ]time.Time
	// reserved is when a reserve source was last asked about an area, so two
	// of them never spend a request on the same one at once.
	reserved map[ Area ]time.Time
	aircraft map[ string ]*Aircraft
	fixes    map[ string ]fix
	sources  map[ string ]*sourceState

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
		answered: map[ Area ]time.Time{},
		reserved: map[ Area ]time.Time{},
		aircraft: map[ string ]*Aircraft{},
		fixes:    map[ string ]fix{},
		sources:  map[ string ]*sourceState{},
	}
	for _ , source := range Sources { feed.sources[ source.Name ] = &sourceState{} }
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

// Watch replaces what is asked about. No areas, no requests.
func ( feed *Feed ) Watch( wanted []Area ) {
	planned := Plan( wanted )
	feed.lock.Lock()
	defer feed.lock.Unlock()
	answered := map[ Area ]time.Time{}
	now := time.Now()
	for _ , area := range planned {
		when , known := feed.answered[ area ]
		// A new area gets its grace from now, so the main sources are tried
		// before a reserve one is.
		if known == false { when = now }
		answered[ area ] = when
	}
	for area := range feed.reserved {
		if _ , wanted := answered[ area ]; wanted == false { delete( feed.reserved , area ) }
	}
	feed.areas , feed.answered = planned , answered
}

// Aircraft is everything known now. The values are copies.
func ( feed *Feed ) Aircraft() ( list []Aircraft ) {
	feed.lock.Lock()
	defer feed.lock.Unlock()
	list = make( []Aircraft , 0 , len( feed.aircraft ) )
	oldest := time.Now().Add( -keepFor )
	for hex , aircraft := range feed.aircraft {
		if aircraft.SeenAt.Before( oldest ) {
			delete( feed.aircraft , hex )
			delete( feed.fixes , hex )
			continue
		}
		list = append( list , *aircraft )
	}
	return
}

// Statuses is how every source is doing, by name.
func ( feed *Feed ) Statuses() ( result map[ string ]Status ) {
	feed.lock.Lock()
	defer feed.lock.Unlock()
	result = map[ string ]Status{}
	for name , state := range feed.sources { result[ name ] = state.Status }
	return
}

// Retry forgets a source's failures, for after its key or switch changed.
func ( feed *Feed ) Retry( name string ) {
	feed.lock.Lock()
	defer feed.lock.Unlock()
	state , known := feed.sources[ name ]
	if known == false { return }
	state.failures , state.nextAt , state.RetryAt , state.LastError = 0 , time.Time{} , time.Time{} , ""
}

// Healthy is whether every area has been answered for lately.
func ( feed *Feed ) Healthy() ( ok bool ) {
	feed.lock.Lock()
	defer feed.lock.Unlock()
	ok = true
	for _ , when := range feed.answered {
		if time.Since( when ) > 2 * reserveAfter { ok = false }
	}
	return
}

// step asks every source that is due about its next area.
func ( feed *Feed ) step( now time.Time ) {
	settings := feed.settings.Get().Flyover
	if settings.Enabled == false { return }
	for _ , source := range Sources {
		area , due := feed.next( source , now )
		if due == false { continue }
		record , err := models.GetSource( feed.control , source.Name )
		if err != nil || record.Off { continue }
		key , err := record.OpenKey( feed.control )
		if err != nil {
			log.Printf( "[adsb] %s: its key could not be read: %v" , source.Name , err )
			feed.failed( source , now , "its key could not be read" , refusedWait )
			continue
		}
		if source.NeedsKey && key == "" { continue }
		if source.Daily > 0 {
			allowed , spend_err := models.SpendSource( feed.control , source.Name , source.Daily , now )
			if spend_err != nil { continue }
			if allowed == false {
				tomorrow := now.UTC().Truncate( 24 * time.Hour ).Add( 24 * time.Hour )
				feed.failed( source , now , "today's requests are used up" , tomorrow.Sub( now ) )
				continue
			}
		}
		feed.begin( source , area , now )
		feed.done.Add( 1 )
		go func() {
			defer feed.done.Done()
			feed.ask( source , settings , key , area )
		}()
	}
}

// next is the area a source should be asked about, if it is due at all. A
// main source goes round them in turn; a reserve source gets the one that has
// waited longest, once it has waited too long.
func ( feed *Feed ) next( source *Source , now time.Time ) ( area Area , due bool ) {
	feed.lock.Lock()
	defer feed.lock.Unlock()
	state := feed.sources[ source.Name ]
	if len( feed.areas ) == 0 || state.busy || now.Before( state.nextAt ) { return }
	if source.Reserve == false {
		area , due = feed.areas[ state.turn % len( feed.areas ) ] , true
		return
	}
	waited := reserveAfter
	for _ , each := range feed.areas {
		if now.Sub( feed.reserved[ each ] ) < askTimeout + tick { continue }
		if since := now.Sub( feed.answered[ each ] ); since >= waited { area , due , waited = each , true , since }
	}
	return
}

func ( feed *Feed ) begin( source *Source , area Area , now time.Time ) {
	feed.lock.Lock()
	defer feed.lock.Unlock()
	state := feed.sources[ source.Name ]
	state.busy = true
	state.turn++
	if source.Reserve { feed.reserved[ area ] = now }
	state.nextAt = now.Add( source.gap( len( feed.areas ) ) )
}

// failed notes a failure. wait is how long to leave the source alone; 0 backs
// off further with each failure in a row.
func ( feed *Feed ) failed( source *Source , now time.Time , message string , wait time.Duration ) {
	feed.lock.Lock()
	defer feed.lock.Unlock()
	state := feed.sources[ source.Name ]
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
func ( feed *Feed ) ask( source *Source , settings config.FlyoverSection , key string , area Area ) {
	request , err := source.request( settings , key , area )
	if err != nil {
		feed.failed( source , time.Now() , "its address could not be used" , refusedWait )
		return
	}
	response , err := feed.client.Do( request.WithContext( feed.context ) )
	if err != nil {
		if feed.context.Err() != nil { return }
		// The http package quotes the whole URL, and with it the area.
		var wrapped *url.Error
		if errors.As( err , &wrapped ) { err = wrapped.Err }
		feed.failed( source , time.Now() , err.Error() , 0 )
		return
	}
	defer response.Body.Close()
	now := time.Now()
	if response.StatusCode != http.StatusOK {
		wait := retryAfter( response.Header )
		if wait == 0 && response.StatusCode < 500 { wait = refusedWait }
		if response.StatusCode == http.StatusTooManyRequests { wait = max( wait , time.Minute ) }
		message := fmt.Sprintf( "answered %d" , response.StatusCode )
		if response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden { message += ": the key was refused" }
		feed.failed( source , now , message , wait )
		return
	}
	list , err := Parse( response.Body , source.Name , now )
	if err != nil {
		feed.failed( source , now , err.Error() , 0 )
		return
	}
	feed.take( source , area , list , now , exhausted( response.Header ) )
}

// retryAfter reads a wait in seconds or as a date. 0 is none given.
func retryAfter( header http.Header ) ( wait time.Duration ) {
	value := header.Get( "Retry-After" )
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

// take merges an answer in: the freshest position of each aircraft wins,
// whichever source it came from, and what only one source knows is kept.
func ( feed *Feed ) take( source *Source , area Area , list []*Aircraft , now time.Time , wait time.Duration ) {
	feed.lock.Lock()
	defer feed.lock.Unlock()
	state := feed.sources[ source.Name ]
	if state.LastError != "" { log.Printf( "[adsb] %s: answering again" , source.Name ) }
	state.busy , state.failures = false , 0
	state.LastOK , state.LastError , state.LastCount , state.RetryAt = now , "" , len( list ) , time.Time{}
	if wait > 0 {
		state.nextAt = now.Add( min( wait , waitMax ) )
		state.RetryAt = state.nextAt
	}
	if _ , wanted := feed.answered[ area ]; wanted { feed.answered[ area ] = now }
	for _ , fresh := range list {
		known := feed.aircraft[ fresh.Hex ]
		if known != nil && fresh.SeenAt.After( known.SeenAt ) == false {
			fill( known , fresh )
			continue
		}
		if known != nil { fill( fresh , known ) }
		feed.measureTurn( fresh , known )
		feed.aircraft[ fresh.Hex ] = fresh
	}
}

// fill copies into to what it lacks and from has.
func fill( to *Aircraft , from *Aircraft ) {
	if to.Flight == "" { to.Flight = from.Flight }
	if to.Registration == "" { to.Registration = from.Registration }
	if to.Type == "" { to.Type = from.Type }
	if to.Description == "" { to.Description = from.Description }
	if to.Category == "" { to.Category = from.Category }
	to.Military = to.Military || from.Military
}

// measureTurn works out how fast the track is changing. The older report is
// kept until it is far enough back to measure from.
func ( feed *Feed ) measureTurn( fresh *Aircraft , known *Aircraft ) {
	if fresh.HasVector == false { return }
	old , has := feed.fixes[ fresh.Hex ]
	gap := fresh.SeenAt.Sub( old.at )
	if has == false || gap > turnMaxGap {
		feed.fixes[ fresh.Hex ] = fix{ track: fresh.TrackDeg , at: fresh.SeenAt }
		return
	}
	if gap < turnMinGap {
		if known != nil { fresh.TurnDps = known.TurnDps }
		return
	}
	rate := geo.Turn( old.track , fresh.TrackDeg ) / gap.Seconds()
	if math.Abs( rate ) <= turnMaxDps { fresh.TurnDps = rate }
	feed.fixes[ fresh.Hex ] = fix{ track: fresh.TrackDeg , at: fresh.SeenAt }
}
