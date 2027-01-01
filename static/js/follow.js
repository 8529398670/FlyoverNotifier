// Follow my location: while it is on and this page is open, this device's
// position goes to the server, which moves the zones that go around it.
// Every device that may use its location has a zone of its own, made once and
// kept: the device is told apart by an id this browser keeps.
// A web page stops running when the phone locks or another app is in front, so
// the screen is kept awake while following. The server forgets a position
// after ten minutes (server/flyover/live.go).
// The map stays on the person until they move it elsewhere, with north up or
// the way they are going up (map_turn.js).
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
  // This browser's own id, and whether its zone was ever made for this person:
  // one they deleted is not made again until they press Follow.
  deviceKey: "location-device",
  madeKey: "",
  // Which way is up, kept in this browser.
  headingUp: false,
  headingKey: "map-heading-up",
  // Which way they are going, in degrees from north, or null before that is
  // known. Kept while they stand still.
  heading: null,
  // Where they were when it was last worked out.
  headingFrom: null,
  // Slower than this, in meters a second, a direction means nothing.
  leastSpeed: 1,
  // Whether the map stays on them, and where it was last sent for that.
  centered: false,
  aim: null,
  steering: false,
  // The map was moved elsewhere once its middle is this far from there.
  awayPixels: 40,
  leastZoom: 10,

  async init( me ) {
    if ( me.viewing || me.role === "viewer" ) return;
    There.init();
    this.madeKey = "location-zone-made:" + me.id;
    Dom.get( "follow-start" ).addEventListener( "click" , () => this.start( false ) );
    Dom.onPress( Dom.get( "follow-stop" ) , () => this.stop() );
    this.headingUp = window.localStorage.getItem( this.headingKey ) === "on";
    Dom.get( "follow-turn" ).addEventListener( "click" , () => this.turn() );
    Dom.get( "follow-center" ).addEventListener( "click" , () => this.center() );
    FlyoverMap.map.on( "moveend" , () => this.moved() );
    document.addEventListener( "visibilitychange" , () => {
      if ( this.on() && !document.hidden ) this.stayAwake();
    } );
    const allowed = await this.permission();
    if ( window.localStorage.getItem( this.storageKey ) === "on" ) {
      // Carries on after a reload, in this browser only, unless that would
      // make the browser ask again: then it waits for a press.
      if ( this.made() && !this.zone() ) this.end();
      else if ( allowed === "prompt" ) Dom.toast( I18n.get( "map.follow_paused" ) );
      else this.start( true );
    } else if ( allowed === "granted" ) this.list( false );
  },

  // "granted", "prompt" or "denied", without asking. "" when the browser will
  // not say.
  async permission() {
    try {
      return ( await navigator.permissions.query( { name: "geolocation" } ) ).state;
    } catch ( error ) { return ""; }
  },

  // ---- this device's zone

  device() {
    let id = window.localStorage.getItem( this.deviceKey );
    if ( !id ) {
      id = Array.from( window.crypto.getRandomValues( new Uint8Array( 16 ) ) , ( byte ) => byte.toString( 16 ).padStart( 2 , "0" ) ).join( "" );
      window.localStorage.setItem( this.deviceKey , id );
    }
    return id;
  },

  made() {
    return this.madeKey !== "" && window.localStorage.getItem( this.madeKey ) === this.device();
  },

  zone() {
    return Zones.rows.find( ( zone ) => zone.device_id === this.device() ) || null;
  },

  // Puts this device among the person's zones, once. following is whether it
  // sends its position: then it takes over a zone that waits for any device.
  async list( following ) {
    if ( this.madeKey === "" || this.made() ) return;
    const work = () => this.makeZone( following );
    try {
      // Two tabs opened together are one device.
      if ( navigator.locks ) await navigator.locks.request( "location-zone" , work );
      else await work();
    } catch ( error ) { App.showError( error.message ); }
  },

  async makeZone( following ) {
    if ( this.made() ) return;
    await Zones.refresh();
    if ( !this.zone() ) {
      const device = { device_id: this.device() , device_name: Sessions.device( { user_agent: navigator.userAgent } ).slice( 0 , 80 ) };
      const loose = following && Zones.rows.find( ( zone ) => zone.shape === "follow" && !zone.device_id && zone.waiting );
      if ( loose ) await Api.post( "/api/zones/" + loose.id , Object.assign( Zones.settingsOf( loose ) , device ) );
      else await Api.post( "/api/zones" , Object.assign( Zones.settingsOf( Zones.fresh() ) , { shape: "follow" , name: device.device_name } , device ) );
      await Zones.refresh();
    }
    window.localStorage.setItem( this.madeKey , this.device() );
  },

  // Its zone was deleted, here or on another device: nothing goes around it.
  check() {
    if ( this.on() && !this.zone() ) this.stop();
  },

  on() {
    return this.watch !== null;
  },

  // resumed is carrying on after a reload, which leaves the map where it was
  // unless it turns with them.
  start( resumed ) {
    if ( this.on() ) return;
    if ( !window.isSecureContext || !navigator.geolocation ) {
      App.showError( I18n.get( "map.follow_insecure" ) );
      return;
    }
    window.localStorage.setItem( this.storageKey , "on" );
    // Pressed: a zone deleted before is wanted again.
    if ( !resumed && this.made() && !this.zone() ) window.localStorage.removeItem( this.madeKey );
    this.sent = null;
    this.centered = !resumed || this.headingUp;
    this.watch = navigator.geolocation.watchPosition( ( fix ) => {
      const first = !this.last;
      this.last = fix.coords;
      this.takeHeading( fix.coords );
      FlyoverMap.showHere( null );
      this.steer( first );
      this.send();
    } , ( error ) => this.failed( error ) , { enableHighAccuracy: true , maximumAge: 10000 , timeout: 30000 } );
    this.timer = window.setInterval( () => this.send() , There.soonMs );
    this.stayAwake();
    this.paint();
  },

  async stop() {
    this.end();
    try {
      await Api.post( "/api/location/forget" , { device_id: this.device() } );
      await Zones.refresh();
    } catch ( error ) { App.showError( error.message ); }
  },

  end() {
    if ( this.watch !== null ) navigator.geolocation.clearWatch( this.watch );
    window.clearInterval( this.timer );
    this.watch = null;
    this.last = null;
    this.heading = null;
    this.headingFrom = null;
    this.leave();
    window.localStorage.removeItem( this.storageKey );
    if ( this.lock ) this.lock.release();
    this.lock = null;
    this.paint();
  },

  paint() {
    // What is sent while following says where they are too.
    There.look();
    Dom.show( Dom.get( "follow-start" ) , !this.on() );
    Dom.show( Dom.get( "follow-stop" ) , this.on() );
    const turn = Dom.get( "follow-turn" );
    const label = I18n.get( this.headingUp ? "map.turn_stop" : "map.turn_start" );
    turn.setAttribute( "aria-label" , label );
    turn.title = label;
    turn.classList.toggle( "is-on" , this.headingUp );
    Dom.show( turn , this.on() );
    Dom.show( Dom.get( "follow-center" ) , this.on() && !this.centered );
    // Zooming would otherwise move the map off them.
    const zoom = this.centered ? "center" : true;
    Object.assign( FlyoverMap.map.options , { scrollWheelZoom: zoom , touchZoom: zoom , doubleClickZoom: zoom } );
  },

  // ---- the map stays on them

  // Switches between north up and the way they are going up.
  turn() {
    this.headingUp = !this.headingUp;
    window.localStorage.setItem( this.headingKey , this.headingUp ? "on" : "off" );
    Dom.toast( I18n.get( !this.headingUp ? "map.turn_north" : this.heading === null ? "map.turn_waiting" : "map.turn_heading" ) );
    this.center();
  },

  center() {
    this.centered = true;
    this.steer( true );
    this.paint();
  },

  // close is whether to zoom in from far out.
  steer( close ) {
    const map = FlyoverMap.map;
    if ( !this.last || !this.centered ) return;
    // Not under a hand that is moving or zooming the map.
    if ( map.dragging.moving() || map._animatingZoom || ( map.touchZoom && map.touchZoom._zooming ) ) return;
    this.steering = true;
    if ( this.headingUp && this.heading !== null ) MapTurn.to( this.heading );
    else MapTurn.flat();
    this.aim = FlyoverMap.at( { lat: this.last.latitude , lon: this.last.longitude } );
    if ( close && map.getZoom() < this.leastZoom ) map.setView( this.aim , this.leastZoom );
    else map.panTo( this.aim );
    this.steering = false;
  },

  // They moved the map, or something else did. It stays turned as it was.
  moved() {
    if ( !this.centered || !this.aim || this.steering || !FlyoverMap.fitted ) return;
    const map = FlyoverMap.map;
    if ( map.latLngToContainerPoint( this.aim ).distanceTo( map.getSize().divideBy( 2 ) ) <= this.awayPixels ) return;
    this.centered = false;
    this.paint();
  },

  // The map is wanted elsewhere, with north up.
  leave() {
    if ( !this.centered && !MapTurn.on ) return;
    this.centered = false;
    this.aim = null;
    MapTurn.flat();
    this.paint();
  },

  // The device's own answer, else the way from where they were. A computer
  // gives none, and a phone none while it stands still.
  takeHeading( coords ) {
    const here = [ coords.latitude , coords.longitude ];
    if ( Number.isFinite( coords.speed ) && coords.speed < this.leastSpeed ) return;
    if ( Number.isFinite( coords.heading ) && coords.heading >= 0 ) {
      this.heading = coords.heading;
      this.headingFrom = here;
      return;
    }
    if ( !this.headingFrom ) this.headingFrom = here;
    if ( FlyoverMap.map.distance( this.headingFrom , here ) < Math.max( 15 , coords.accuracy ) ) return;
    this.heading = this.bearing( this.headingFrom , here );
    this.headingFrom = here;
  },

  bearing( from , to ) {
    const radians = Math.PI / 180;
    const [ a , b , across ] = [ from[ 0 ] * radians , to[ 0 ] * radians , ( to[ 1 ] - from[ 1 ] ) * radians ];
    const east = Math.sin( across ) * Math.cos( b );
    const north = Math.cos( a ) * Math.sin( b ) - Math.sin( a ) * Math.cos( b ) * Math.cos( across );
    return ( Math.atan2( east , north ) / radians + 360 ) % 360;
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
    return Boolean( this.last ) && this.dueAfter( this.sent , this.last );
  },

  // Whether a position is worth sending, after the one sent before it.
  dueAfter( sent , coords ) {
    const soon = There.soon( coords );
    if ( !sent ) return true;
    const waited = Date.now() - sent.at;
    // The timer may turn a moment early.
    if ( soon ) return waited >= There.soonMs - 500;
    if ( waited < this.leastMs ) return false;
    return waited >= this.mostMs || FlyoverMap.map.distance( [ sent.lat , sent.lon ] , [ coords.latitude , coords.longitude ] ) >= this.movedMeters;
  },

  async send() {
    if ( !this.due() ) return;
    const first = !this.sent;
    const body = { lat: this.last.latitude , lon: this.last.longitude , device_id: this.device() , ...There.sure( this.last ) };
    if ( this.last.altitude !== null && this.last.altitude > -500 && this.last.altitude < 10000 ) body.altitude_m = this.last.altitude;
    this.sent = { lat: body.lat , lon: body.lon , at: Date.now() };
    // Before the position: a zone that waits for any device is still waiting.
    if ( first ) await this.list( true );
    if ( !this.on() ) return;
    let reply;
    try {
      reply = await Api.post( "/api/location" , body );
    } catch ( error ) {
      // Tried again at the next turn of the timer.
      this.sent = null;
      return;
    }
    Zones.position = { lat: body.lat , lon: body.lon };
    Zones.rows.filter( ( zone ) => zone.device_id === body.device_id ).forEach( ( zone ) => { zone.position = Zones.position; } );
    There.took( reply );
    if ( first ) await Zones.refresh();
    else Zones.paint();
  },
};
