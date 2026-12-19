package adsb

import (
	context "context"
	log "log"
	http "net/http"
	regexp "regexp"
	strings "strings"
	sync "sync"
	time "time"

	models "flyovernotifier/server/models"
)

const (
	// locateKept is how long an answer about one aircraft stands, found or not.
	locateKept = time.Minute
	// LocateMost is how many aircraft one request asks about.
	LocateMost = 50
	// locateWait is the longest to wait for a turn between the questions about
	// people's places, which go first.
	locateWait = 6 * time.Second
	// locateTimeout is short because someone is waiting for the answer.
	locateTimeout = 6 * time.Second
)

// ownAddress is an aircraft's own 24-bit address: one that starts with a ~ is
// not, and can be anybody's.
var ownAddress = regexp.MustCompile( `^[0-9a-f]{6}$` )

type location struct {
	aircraft *Aircraft
	until    time.Time
}

// locations is what Locate remembers. The lock is held while a request is out,
// so two people asking about the same aircraft spend one.
type locations struct {
	lock   sync.Mutex
	known  map[ string ]location
	nextAt time.Time
}

// Locate finds aircraft by their addresses wherever they are, for those that
// have left every place the feed asks about. It asks adsb.fi, the one source
// that answers for many at once without a key, so only for people who want it.
// answered is those it could find out about: one in there and not in found is
// not heard by anyone now.
func ( feed *Feed ) Locate( hexes []string ) ( found map[ string ]Aircraft , answered map[ string ]bool ) {
	found , answered = map[ string ]Aircraft{} , map[ string ]bool{}
	feed.located.lock.Lock()
	defer feed.located.lock.Unlock()
	now := time.Now()
	for hex , old := range feed.located.known {
		if now.After( old.until ) { delete( feed.located.known , hex ) }
	}
	asking , listed := []string{} , map[ string ]bool{}
	for _ , hex := range hexes {
		if listed[ hex ] || ownAddress.MatchString( hex ) == false { continue }
		listed[ hex ] = true
		if _ , known := feed.located.known[ hex ]; known == false && len( asking ) < LocateMost { asking = append( asking , hex ) }
	}
	if len( asking ) > 0 {
		list , ok := feed.askWhere( asking )
		if ok {
			until := time.Now().Add( locateKept )
			for _ , hex := range asking { feed.located.known[ hex ] = location{ until: until } }
			for _ , each := range list {
				if time.Since( each.SeenAt ) > keepFor || listed[ each.Hex ] == false { continue }
				feed.located.known[ each.Hex ] = location{ each , until }
			}
		}
	}
	for hex := range listed {
		old , known := feed.located.known[ hex ]
		if known == false { continue }
		answered[ hex ] = true
		if old.aircraft != nil { found[ hex ] = *old.aircraft }
	}
	return
}

// askWhere makes the request. ok is false when there is no answer to go by.
func ( feed *Feed ) askWhere( hexes []string ) ( list []*Aircraft , ok bool ) {
	settings := feed.settings.Get().Flyover
	if settings.Enabled == false || settings.ADSBFiAircraftURL == "" || time.Now().Before( feed.located.nextAt ) { return }
	source := FindSource( SourceADSBFi )
	record , err := models.GetSource( feed.control , 0 , source.Name )
	if err != nil || record.Off || feed.turn( source ) == false { return }
	ctx , cancel := context.WithTimeout( feed.context , locateTimeout )
	defer cancel()
	request , err := http.NewRequestWithContext( ctx , http.MethodGet , strings.TrimRight( settings.ADSBFiAircraftURL , "/" ) + "/hex/" + strings.Join( hexes , "," ) , nil )
	if err != nil { return }
	request.Header.Set( "Accept" , "application/json" )
	request.Header.Set( "User-Agent" , "flyover-notifier" )
	response , err := feed.client.Do( request )
	if err != nil {
		feed.located.nextAt = time.Now().Add( backoffFirst )
		return
	}
	defer response.Body.Close()
	now := time.Now()
	if response.StatusCode != http.StatusOK {
		wait := max( retryAfter( response.Header ) , time.Minute )
		if response.StatusCode < 500 && response.StatusCode != http.StatusTooManyRequests { wait = max( wait , refusedWait ) }
		wait = min( wait , waitMax )
		feed.located.nextAt = now.Add( wait )
		log.Printf( "[adsb] %s: looking up aircraft was answered %d" , source.Name , response.StatusCode )
		// Too many requests counts for every question from here.
		if response.StatusCode == http.StatusTooManyRequests { feed.hold( source , now.Add( wait ) ) }
		return
	}
	list , err = Parse( response.Body , source.Name , now )
	if err != nil {
		feed.located.nextAt = now.Add( time.Minute )
		return
	}
	ok = true
	return
}

// turn waits until a source can be asked one more thing with the server's key,
// and takes that moment. It gives up when the source is backing off.
func ( feed *Feed ) turn( source *Source ) ( ok bool ) {
	deadline := time.Now().Add( locateWait )
	for {
		feed.lock.Lock()
		state , now := feed.lanes[ laneID{ source.Name , ServerHolder } ] , time.Now()
		if state == nil || now.Before( state.RetryAt ) {
			feed.lock.Unlock()
			return
		}
		next := state.nextAt
		if now.Before( next ) == false {
			state.nextAt = now.Add( source.Gap )
			ok = true
		}
		feed.lock.Unlock()
		if ok || next.After( deadline ) { return }
		select {
		case <-feed.context.Done():
			return
		case <-time.After( time.Until( next ) ):
		}
	}
}

// hold leaves a source alone until a moment.
func ( feed *Feed ) hold( source *Source , until time.Time ) {
	feed.lock.Lock()
	defer feed.lock.Unlock()
	state := feed.lanes[ laneID{ source.Name , ServerHolder } ]
	if state == nil || state.nextAt.After( until ) { return }
	state.nextAt , state.RetryAt = until , until
}
