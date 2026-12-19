// Follow my location: while it is on and this page is open, this device's
// position goes to the server, which moves the zones that go around it.
// Every device that may use its location has a zone of its own, made once and
// kept: the device is told apart by an id this browser keeps.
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
  // This browser's own id, and whether its zone was ever made for this person:
  // one they deleted is not made again until they press Follow.
  deviceKey: "location-device",
  madeKey: "",

  async init( me ) {
    if ( me.viewing || me.role === "viewer" ) return;
    this.madeKey = "location-zone-made:" + me.id;
    Dom.get( "follow-start" ).addEventListener( "click" , () => this.start( false ) );
    Dom.onPress( Dom.get( "follow-stop" ) , () => this.stop() );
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

  // resumed is carrying on after a reload, which leaves the map where it was.
  start( resumed ) {
    if ( this.on() ) return;
    this.resumed = resumed;
    if ( !window.isSecureContext || !navigator.geolocation ) {
      App.showError( I18n.get( "map.follow_insecure" ) );
      return;
    }
    window.localStorage.setItem( this.storageKey , "on" );
    // Pressed: a zone deleted before is wanted again.
    if ( !resumed && this.made() && !this.zone() ) window.localStorage.removeItem( this.madeKey );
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
      await Api.post( "/api/location/forget" , { device_id: this.device() } );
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
    const body = { lat: this.last.latitude , lon: this.last.longitude , device_id: this.device() };
    if ( this.last.altitude !== null && this.last.altitude > -500 && this.last.altitude < 10000 ) body.altitude_m = this.last.altitude;
    this.sent = { lat: body.lat , lon: body.lon , at: Date.now() };
    // Before the position: a zone that waits for any device is still waiting.
    if ( first ) await this.list( true );
    if ( !this.on() ) return;
    try {
      await Api.post( "/api/location" , body );
    } catch ( error ) {
      // Tried again at the next turn of the timer.
      this.sent = null;
      return;
    }
    Zones.position = { lat: body.lat , lon: body.lon };
    Zones.rows.filter( ( zone ) => zone.device_id === body.device_id ).forEach( ( zone ) => { zone.position = Zones.position; } );
    if ( first ) {
      await Zones.refresh();
      if ( !this.resumed ) FlyoverMap.map.setView( [ body.lat , body.lon ] , Math.max( FlyoverMap.map.getZoom() , 10 ) );
      this.resumed = true;
    } else Zones.paint();
  },
};
