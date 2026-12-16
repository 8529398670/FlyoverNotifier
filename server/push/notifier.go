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
	ChannelPush = "push"
	ChannelIPB  = "ipb"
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
	// ipbPriority is iPB's "high": Urgency high, so it wakes the phone.
	ipbPriority = 1
)

// Message is one notification for one person. A flyover is no use once it has
// passed, so nothing is kept to send later: it is tried until Until, and then
// dropped.
type Message struct {
	Title string
	Body  string
	// Path is the page a tap opens.
	Path  string
	Tag   string
	Until time.Time
}

// Outcome is how one device, or iPB, took a message.
type Outcome struct {
	Channel string `json:"channel" jsonschema:"enum=push,enum=ipb"`
	Ok      bool   `json:"ok"`
	Reason  string `json:"reason,omitempty" jsonschema_description:"Why it failed."`
}

func ( Outcome ) APIName() ( name string ) { name = "NotificationOutcome"; return }

// Notifier sends messages to people over Web Push and iPB.
type Notifier struct {
	manager  *instances.Manager
	settings *config.Holder
	client   *http.Client
	slots    chan struct{}
	sending  sync.WaitGroup
}

func NewNotifier( manager *instances.Manager , settings *config.Holder ) ( notifier *Notifier ) {
	notifier = &Notifier{ manager: manager , settings: settings , client: NewClient() , slots: make( chan struct{} , atOnce ) }
	return
}

// Send delivers in the background. Failures are logged without the message.
func ( notifier *Notifier ) Send( scope string , user_id uint64 , message Message , push bool , ipb bool ) {
	notifier.sending.Add( 1 )
	go func() {
		defer notifier.sending.Done()
		notifier.slots <- struct{}{}
		defer func() { <-notifier.slots }()
		store , release , err := notifier.manager.Acquire( scope )
		if err != nil {
			log.Printf( "[notify] %s: %v" , scope , err )
			return
		}
		defer release()
		outcomes , err := notifier.Deliver( store , user_id , message , push , ipb )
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

// Deliver sends to every device of one person, and to their iPB, and says how
// each went. Nothing to send to is an empty list.
func ( notifier *Notifier ) Deliver( store *db.Store , user_id uint64 , message Message , push bool , ipb bool ) ( outcomes []Outcome , err error ) {
	lock , sending := sync.Mutex{} , sync.WaitGroup{}
	outcomes = []Outcome{}
	run := func( channel string , send func() ( reason string , again bool ) ) {
		sending.Add( 1 )
		go func() {
			defer sending.Done()
			reason := insist( message.Until , send )
			lock.Lock()
			defer lock.Unlock()
			outcomes = append( outcomes , Outcome{ Channel: channel , Ok: reason == "" , Reason: reason } )
		}()
	}
	if push {
		subscriptions , list_err := models.PushSubscriptionsFor( store , user_id )
		err = errors.Join( err , list_err )
		if len( subscriptions ) > 0 {
			sender , payload , prepare_err := notifier.prepare( store , message )
			err = errors.Join( err , prepare_err )
			if prepare_err == nil {
				for _ , subscription := range subscriptions {
					run( ChannelPush , func() ( string , bool ) { return sendPush( store , sender , subscription , payload , message.Until ) } )
				}
			}
		}
	}
	if ipb {
		address , token , ipb_err := models.GetIPB( notifier.manager.Control() )
		err = errors.Join( err , ipb_err )
		prefs , prefs_err := models.GetFlyoverPrefs( store , user_id )
		err = errors.Join( err , prefs_err )
		if ipb_err == nil && prefs_err == nil && address != "" {
			key , key_err := prefs.OpenIPBKey( store )
			err = errors.Join( err , key_err )
			if key != "" {
				run( ChannelIPB , func() ( string , bool ) { return notifier.sendIPB( address , token , key , message ) } )
			}
		}
	}
	sending.Wait()
	return
}

// insist tries again after a failure that may pass, until there is no point.
func insist( until time.Time , send func() ( reason string , again bool ) ) ( reason string ) {
	wait := retryFirst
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

// sendIPB posts to the owner's iPB server (its POST /api/v1/messages, which
// takes Pushover's field names).
func ( notifier *Notifier ) sendIPB( address string , token string , key string , message Message ) ( reason string , again bool ) {
	fields := map[string]any{
		"token":    token,
		"user":     key,
		"title":    cut( message.Title , 250 ),
		"message":  cut( message.Body , 1024 ),
		"priority": ipbPriority,
		"ttl":      int( max( time.Until( message.Until ) , ttlMin ).Seconds() ),
	}
	if base := strings.TrimRight( notifier.settings.Get().URL , "/" ); base != "" { fields[ "url" ] = base + message.Path }
	body , err := json.Marshal( fields )
	if err != nil {
		reason = err.Error()
		return
	}
	request , err := http.NewRequest( http.MethodPost , strings.TrimRight( address , "/" ) + "/api/v1/messages" , bytes.NewReader( body ) )
	if err != nil {
		reason = "the iPB address could not be used"
		return
	}
	request.Header.Set( "Content-Type" , "application/json" )
	response , err := notifier.client.Do( request )
	if err != nil {
		reason , again = Cause( err ) , true
		return
	}
	defer response.Body.Close()
	answer := struct {
		Errors []string `json:"errors"`
	}{}
	json.NewDecoder( io.LimitReader( response.Body , 64 * 1024 ) ).Decode( &answer )
	if response.StatusCode >= 300 {
		reason , again = strings.TrimSpace( fmt.Sprintf( "%d %s" , response.StatusCode , strings.Join( answer.Errors , ", " ) ) ) , passing( response.StatusCode )
	}
	return
}

func cut( text string , limit int ) ( result string ) {
	runes := []rune( text )
	result = text
	if len( runes ) > limit { result = string( runes[ :limit ] ) }
	return
}
