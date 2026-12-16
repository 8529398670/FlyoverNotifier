// Follow my location: while it is on and this page is open, the phone's
// position goes to the server, which moves the zones that go around a person.
// A web page stops running when the phone locks or another app is in front, so
// the screen is kept awake while following. The server forgets a position
// after ten minutes (server/flyover/live.go).
const Follow = {
  // Sent again after this much movement, and at least this often.
  movedMeters: 100,
  leastMs: 10 * 1000,
  mostMs: 60 * 1000,
  storageKey: "follow-location",
  watch: null,
  timer: null,
  last: null,
  sent: null,
  lock: null,

  init( me ) {
    if ( me.viewing || me.role === "viewer" ) return;
    Dom.get( "follow-start" ).addEventListener( "click" , () => this.start( false ) );
    Dom.onPress( Dom.get( "follow-stop" ) , () => this.stop() );
    document.addEventListener( "visibilitychange" , () => {
      if ( this.on() && !document.hidden ) this.stayAwake();
    } );
    // Carries on after a reload, in this browser only.
    if ( window.localStorage.getItem( this.storageKey ) === "on" ) this.start( true );
  },

  on() {
    return this.watch !== null;
  },

  // resumed is carrying on after a reload, which leaves the map where it was.
  start( resumed ) {
    if ( this.on() ) return;
    this.resumed = resumed;
    if ( !window.isSecureContext || !navigator.geolocation ) {
      App.showError( I18n.get( "map.follow_insecure" ) );
      return;
    }
    window.localStorage.setItem( this.storageKey , "on" );
    this.sent = null;
    this.watch = navigator.geolocation.watchPosition( ( fix ) => {
      this.last = fix.coords;
      this.send();
    } , ( error ) => this.failed( error ) , { enableHighAccuracy: true , maximumAge: 10000 , timeout: 30000 } );
    this.timer = window.setInterval( () => this.send() , this.leastMs );
    this.stayAwake();
    this.paint();
  },

  async stop() {
    this.end();
    try {
      await Api.post( "/api/location/forget" );
      await Zones.refresh();
    } catch ( error ) { App.showError( error.message ); }
  },

  end() {
    if ( this.watch !== null ) navigator.geolocation.clearWatch( this.watch );
    window.clearInterval( this.timer );
    this.watch = null;
    this.last = null;
    window.localStorage.removeItem( this.storageKey );
    if ( this.lock ) this.lock.release();
    this.lock = null;
    this.paint();
  },

  paint() {
    Dom.show( Dom.get( "follow-start" ) , !this.on() );
    Dom.show( Dom.get( "follow-stop" ) , this.on() );
  },

  // A refusal is final; anything else (no signal indoors) may pass.
  failed( error ) {
    if ( error.code === error.PERMISSION_DENIED ) {
      this.end();
      App.showError( I18n.get( "map.follow_denied" ) );
      return;
    }
    if ( !this.last ) Dom.toast( I18n.get( "map.follow_failed" ) , "error" );
  },

  async stayAwake() {
    if ( !navigator.wakeLock ) return;
    try {
      this.lock = await navigator.wakeLock.request( "screen" );
    } catch ( error ) { /* a low battery refuses it */ }
  },

  due() {
    if ( !this.last ) return false;
    if ( !this.sent ) return true;
    const waited = Date.now() - this.sent.at;
    if ( waited < this.leastMs ) return false;
    return waited >= this.mostMs || FlyoverMap.map.distance( [ this.sent.lat , this.sent.lon ] , [ this.last.latitude , this.last.longitude ] ) >= this.movedMeters;
  },

  async send() {
    if ( !this.due() ) return;
    const first = !this.sent;
    const body = { lat: this.last.latitude , lon: this.last.longitude };
    if ( this.last.altitude !== null && this.last.altitude > -500 && this.last.altitude < 10000 ) body.altitude_m = this.last.altitude;
    this.sent = { lat: body.lat , lon: body.lon , at: Date.now() };
    try {
      await Api.post( "/api/location" , body );
    } catch ( error ) {
      // Tried again at the next turn of the timer.
      this.sent = null;
      return;
    }
    Zones.position = { lat: body.lat , lon: body.lon };
    if ( first ) {
      await Zones.refresh();
      if ( !this.resumed ) FlyoverMap.map.setView( [ body.lat , body.lon ] , Math.max( FlyoverMap.map.getZoom() , 10 ) );
      this.resumed = true;
    } else Zones.paint();
  },
};
