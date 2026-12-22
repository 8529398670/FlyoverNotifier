package push

import (
	bytes "bytes"
	json "encoding/json"
	errors "errors"
	fmt "fmt"
	io "io"
	log "log"
	http "net/http"
	strings "strings"
	sync "sync"
	time "time"

	config "flyovernotifier/server/config"
	db "flyovernotifier/server/db"
	instances "flyovernotifier/server/instances"
	models "flyovernotifier/server/models"
)

// The ways a message reaches someone.
const (
	ChannelPush     = models.WayPush
	ChannelPushover = models.WayPushover
	ChannelIPB      = models.WayIPB
)

const (
	// ttlMin keeps a push service trying a little even for a pass that is
	// happening now: a TTL of 0 drops it unless the phone is awake.
	ttlMin = 20 * time.Second
	// Trying again after a failure that may pass, while there is still time.
	retryFirst = 2 * time.Second
	retryMost  = 4
	// atOnce bounds how many messages are being sent together.
	atOnce = 16
	// Pushover asks for at least this between two tries.
	pushoverRetryFirst = 5 * time.Second
	// An emergency is repeated every so many seconds, for at most so many.
	// Both are Pushover's own limits.
	emergencyPriority = 2
	emergencyEvery    = 30
	emergencyMost     = 10800
)

// Message is one notification for one person. A flyover is no use once it has
// passed, so nothing is kept to send later: it is tried until Until, and then
// dropped. One that Pushover took stays there until the person deletes it.
type Message struct {
	Title string
	Body  string
	// Path is the page a tap opens.
	Path  string
	Tag   string
	Until time.Time
	// Urgency is for Pushover and iPB: see models.UrgencyOr.
	Urgency string
	// Sound is for Pushover alone. Empty is the person's usual one.
	Sound string
}

// Ways is which of them to use.
type Ways struct {
	Push     bool
	Pushover bool
	IPB      bool
}

// Outcome is how one device, Pushover or iPB took a message.
type Outcome struct {
	Channel string `json:"channel" jsonschema:"enum=push,enum=pushover,enum=ipb"`
	Ok      bool   `json:"ok"`
	Reason  string `json:"reason,omitempty" jsonschema_description:"Why it failed."`
}

func ( Outcome ) APIName() ( name string ) { name = "NotificationOutcome"; return }

// Notifier sends messages to people over Web Push, Pushover and iPB.
type Notifier struct {
	manager  *instances.Manager
	settings *config.Holder
	client   *http.Client
	slots    chan struct{}
	sending  sync.WaitGroup
	// pushoverWait is pushoverRetryFirst, but for a test.
	pushoverWait time.Duration
}

func NewNotifier( manager *instances.Manager , settings *config.Holder ) ( notifier *Notifier ) {
	notifier = &Notifier{ manager: manager , settings: settings , client: NewClient() , slots: make( chan struct{} , atOnce ) , pushoverWait: pushoverRetryFirst }
	return
}

// Send delivers in the background. Failures are logged without the message.
func ( notifier *Notifier ) Send( scope string , user_id uint64 , message Message , ways Ways ) {
	notifier.SendWhenReady( scope , user_id , func() Message { return message } , ways )
}

// SendWhenReady is Send for a message that takes a while to write: write is
// called in the background too.
func ( notifier *Notifier ) SendWhenReady( scope string , user_id uint64 , write func() Message , ways Ways ) {
	notifier.sending.Add( 1 )
	go func() {
		defer notifier.sending.Done()
		message := write()
		notifier.slots <- struct{}{}
		defer func() { <-notifier.slots }()
		store , release , err := notifier.manager.Acquire( scope )
		if err != nil {
			log.Printf( "[notify] %s: %v" , scope , err )
			return
		}
		defer release()
		outcomes , err := notifier.Deliver( store , user_id , message , ways )
		if err != nil { log.Printf( "[notify] user %d: %v" , user_id , err ) }
		for _ , outcome := range outcomes {
			if outcome.Ok == false { log.Printf( "[notify] user %d: %s: %s" , user_id , outcome.Channel , outcome.Reason ) }
		}
	}()
}

// Wait is for shutdown: it returns when everything is sent, or after limit.
func ( notifier *Notifier ) Wait( limit time.Duration ) {
	done := make( chan struct{} )
	go func() {
		notifier.sending.Wait()
		close( done )
	}()
	select {
	case <-done:
	case <-time.After( limit ):
	}
}

// Deliver sends to one person the ways asked for, and says how each went. Nothing to send to is an empty list.
func ( notifier *Notifier ) Deliver( store *db.Store , user_id uint64 , message Message , ways Ways ) ( outcomes []Outcome , err error ) {
	lock , sending := sync.Mutex{} , sync.WaitGroup{}
	outcomes = []Outcome{}
	run := func( channel string , wait time.Duration , send func() ( reason string , again bool ) ) {
		sending.Add( 1 )
		go func() {
			defer sending.Done()
			reason := insist( message.Until , wait , send )
			lock.Lock()
			defer lock.Unlock()
			outcomes = append( outcomes , Outcome{ Channel: channel , Ok: reason == "" , Reason: reason } )
		}()
	}
	if ways.Push {
		subscriptions , list_err := models.PushSubscriptionsFor( store , user_id )
		err = errors.Join( err , list_err )
		if len( subscriptions ) > 0 {
			sender , payload , prepare_err := notifier.prepare( store , message )
			err = errors.Join( err , prepare_err )
			if prepare_err == nil {
				for _ , subscription := range subscriptions {
					run( ChannelPush , retryFirst , func() ( string , bool ) { return sendPush( store , sender , subscription , payload , message.Until ) } )
				}
			}
		}
	}
	if ways.Pushover {
		token , key , pushover_err := notifier.pushoverFor( store , user_id )
		err = errors.Join( err , pushover_err )
		if address := notifier.pushoverAddress( "/1/messages.json" ); address != "" && token != "" && key != "" {
			run( ChannelPushover , notifier.pushoverWait , func() ( string , bool ) { return notifier.sendMessage( address , token , key , message , message.Sound , 0 , pushoverPasses ) } )
		}
	}
	if ways.IPB {
		address , token , ipb_err := models.GetIPB( notifier.manager.Control() )
		err = errors.Join( err , ipb_err )
		prefs , prefs_err := models.GetFlyoverPrefs( store , user_id )
		err = errors.Join( err , prefs_err )
		if ipb_err == nil && prefs_err == nil && address != "" {
			key , key_err := prefs.OpenIPBKey( store )
			err = errors.Join( err , key_err )
			if key != "" {
				run( ChannelIPB , retryFirst , func() ( string , bool ) {
					return notifier.sendMessage( strings.TrimRight( address , "/" ) + "/api/v1/messages" , token , key , message , "" , max( time.Until( message.Until ) , ttlMin ) , passing )
				} )
			}
		}
	}
	sending.Wait()
	return
}

// pushoverFor is what Pushover needs to reach one person. Their own app token
// comes before the owner's, and is never swapped for it when it fails: the
// person is told instead.
func ( notifier *Notifier ) pushoverFor( store *db.Store , user_id uint64 ) ( token string , key string , err error ) {
	prefs , err := models.GetFlyoverPrefs( store , user_id )
	if err != nil { return }
	key , token , err = prefs.OpenPushover( store )
	if err != nil || token != "" { return }
	token , err = models.GetPushoverToken( notifier.manager.Control() )
	return
}

// insist tries again after a failure that may pass, until there is no point.
func insist( until time.Time , wait time.Duration , send func() ( reason string , again bool ) ) ( reason string ) {
	for try := 1; ; try++ {
		again := false
		if reason , again = send(); reason == "" || again == false || try == retryMost { return }
		if time.Now().Add( wait ).After( until ) { return }
		time.Sleep( wait )
		wait *= 2
	}
}

func ( notifier *Notifier ) prepare( store *db.Store , message Message ) ( sender *Sender , payload []byte , err error ) {
	cfg := notifier.settings.Get()
	public_key , private_key , err := models.LoadVAPIDKeys( store )
	if err != nil { return }
	payload , err = Payload( Notification{ Title: message.Title , Body: message.Body , Navigate: strings.TrimRight( cfg.URL , "/" ) + message.Path , Tag: message.Tag } )
	if err != nil { return }
	subject := cfg.Flyover.PushSubject
	if subject == "" { subject = cfg.URL }
	sender = &Sender{ PublicKey: public_key , PrivateKey: private_key , Subject: subject , Client: notifier.client }
	return
}

// passing is a status worth trying again after.
func passing( status int ) ( result bool ) {
	result = status == http.StatusTooManyRequests || status >= 500
	return
}

func sendPush( store *db.Store , sender *Sender , subscription *models.PushSubscription , payload []byte , until time.Time ) ( reason string , again bool ) {
	result , err := sender.Send( subscription , payload , max( time.Until( until ) , ttlMin ) , "high" )
	if err != nil {
		reason , again = Cause( err ) , errors.Is( err , ErrUnknownService ) == false
		return
	}
	if result.Gone {
		if delete_err := models.DeletePushSubscription( store , subscription.ID ); delete_err != nil { log.Printf( "[notify] could not forget a device: %v" , delete_err ) }
	}
	if result.Status >= 300 {
		reason , again = strings.TrimSpace( fmt.Sprintf( "%d %s" , result.Status , result.Reason ) ) , passing( result.Status )
	}
	return
}

// priorities is Pushover's number for each urgency. iPB takes the same ones.
var priorities = map[ string ]int{ models.UrgencyQuiet: -1 , models.UrgencyNormal: 0 , models.UrgencyHigh: 1 , models.UrgencyEmergency: emergencyPriority }

// sendMessage posts to Pushover, or to the owner's iPB server, which takes
// Pushover's field names. endpoint is the whole address. sound is Pushover's
// name for one, empty to leave it out. ttl is after how long the service
// deletes the message again, 0 for never. passes says which statuses are worth
// trying again after.
func ( notifier *Notifier ) sendMessage( endpoint string , token string , key string , message Message , sound string , ttl time.Duration , passes func( status int ) bool ) ( reason string , again bool ) {
	fields := map[string]any{
		"token":    token,
		"user":     key,
		"title":    cut( message.Title , 250 ),
		"message":  cut( message.Body , 1024 ),
		"priority": priorities[ models.UrgencyOr( message.Urgency ) ],
	}
	if ttl > 0 { fields[ "ttl" ] = int( ttl.Seconds() ) }
	if fields[ "priority" ] == emergencyPriority {
		// Repeated until it is acknowledged, or the aircraft has passed.
		fields[ "retry" ] = emergencyEvery
		fields[ "expire" ] = min( max( int( time.Until( message.Until ).Seconds() ) , emergencyEvery ) , emergencyMost )
	}
	if base := strings.TrimRight( notifier.settings.Get().URL , "/" ); base != "" { fields[ "url" ] = base + message.Path }
	if sound != "" { fields[ "sound" ] = sound }
	status , errs , err := notifier.ask( endpoint , fields )
	if err != nil {
		reason , again = Cause( err ) , true
		return
	}
	if status >= 300 { reason , again = strings.TrimSpace( fmt.Sprintf( "%d %s" , status , strings.Join( errs , ", " ) ) ) , passes( status ) }
	return
}

// ask posts JSON and reads the answer's errors, which both services give as a
// list.
func ( notifier *Notifier ) ask( endpoint string , fields map[string]any ) ( status int , errs []string , err error ) {
	body , err := json.Marshal( fields )
	if err != nil { return }
	request , err := http.NewRequest( http.MethodPost , endpoint , bytes.NewReader( body ) )
	if err != nil { return }
	request.Header.Set( "Content-Type" , "application/json" )
	response , err := notifier.client.Do( request )
	if err != nil { return }
	defer response.Body.Close()
	answer := struct {
		Errors []string `json:"errors"`
	}{}
	json.NewDecoder( io.LimitReader( response.Body , 64 * 1024 ) ).Decode( &answer )
	status , errs = response.StatusCode , answer.Errors
	return
}

// pushoverPasses is which of Pushover's refusals to try again after. It asks
// that no 4xx be repeated: a 429 there is a month's messages used up.
func pushoverPasses( status int ) ( result bool ) {
	result = status >= 500
	return
}

func ( notifier *Notifier ) pushoverAddress( path string ) ( address string ) {
	if base := strings.TrimRight( notifier.settings.Get().Flyover.PushoverURL , "/" ); base != "" { address = base + path }
	return
}

// CheckPushover asks Pushover whether it knows the key and the token. refusal
// is its own words when it does not. checked is false when it gave no clear
// answer, which says nothing about either.
func ( notifier *Notifier ) CheckPushover( token string , key string ) ( refusal string , checked bool ) {
	status , errs , err := notifier.ask( notifier.pushoverAddress( "/1/users/validate.json" ) , map[string]any{ "token": token , "user": key } )
	switch {
	case err != nil || status == http.StatusTooManyRequests || status >= 500 || ( status >= 300 && status < 400 ):
	case status >= 400:
		checked , refusal = true , strings.Join( errs , ", " )
		if refusal == "" { refusal = fmt.Sprintf( "status %d" , status ) }
	default:
		checked = true
	}
	return
}

func cut( text string , limit int ) ( result string ) {
	runes := []rune( text )
	result = text
	if len( runes ) > limit { result = string( runes[ :limit ] ) }
	return
}
