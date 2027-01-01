// Zones that alert only while the person is there. The server works out from
// this device's position when they get to one and when they leave
// (server/flyover/arrive.go), and watches it from then on, so the page can be
// closed.
//
// While Follow is on, what it sends is enough. Otherwise the position is only
// checked, whenever this page is in front: nothing goes around it, and the
// server does not keep it.
const There = {
  ready: false,
  // The zone this device is at, "" for none, as the server last said.
  at: "",
  watch: null,
  timer: null,
  last: null,
  sent: null,
  // They pressed the button, so the browser has been asked since it opened.
  agreed: false,
  // Since when it may be about to arrive somewhere.
  since: null,
  // Asked this often then, and otherwise as Follow does.
  soonMs: 5000,

  init() {
    this.ready = true;
    Dom.get( "there-check" ).addEventListener( "click" , () => {
      this.agreed = true;
      this.look();
    } );
    document.addEventListener( "visibilitychange" , () => this.look() );
    this.look();
  },

  zones() {
    return Zones.rows.filter( ( zone ) => zone.enabled && zone.alert_when === "there" );
  },

  // Starts or stops checking, whichever is right now.
  async look() {
    if ( !this.ready ) return;
    const wanted = () => !document.hidden && !Follow.on() && this.zones().length > 0 && window.isSecureContext && Boolean( navigator.geolocation );
    if ( !wanted() ) {
      this.stop();
      Dom.show( Dom.get( "there-ask" ) , false );
      return;
    }
    const allowed = this.agreed ? "granted" : await Follow.permission();
    // Something may have changed while the browser answered.
    if ( !wanted() ) return;
    // Refused is an answer. Not asked yet, or a browser that will not say,
    // waits for a press.
    Dom.show( Dom.get( "there-ask" ) , allowed !== "granted" && allowed !== "denied" );
    if ( allowed === "granted" ) this.start();
  },

  start() {
    if ( this.watch !== null ) return;
    this.sent = null;
    this.last = null;
    this.watch = navigator.geolocation.watchPosition( ( fix ) => {
      this.last = fix.coords;
      this.send();
    } , ( error ) => {
      // Anything but a refusal may pass.
      if ( error.code !== error.PERMISSION_DENIED ) return;
      this.stop();
      if ( this.agreed ) App.showError( I18n.get( "map.follow_denied" ) );
      this.agreed = false;
    } , { enableHighAccuracy: true , maximumAge: 5000 , timeout: 30000 } );
    this.timer = window.setInterval( () => this.send() , this.soonMs );
  },

  stop() {
    if ( this.watch !== null ) navigator.geolocation.clearWatch( this.watch );
    window.clearInterval( this.timer );
    this.watch = null;
    this.last = null;
  },

  // Whether they are near the middle of a zone that only waits for them to
  // stay a while. Not for much longer than that takes: they may have said that
  // they left.
  soon( coords ) {
    const waits = this.zones().filter( ( zone ) => zone.there_on === "arrive" && zone.id !== this.at ).filter( ( zone ) => {
      const middle = Zones.middleOf( zone );
      return middle && FlyoverMap.map.distance( [ middle.lat , middle.lon ] , [ coords.latitude , coords.longitude ] ) <= zone.there_distance_m + 100;
    } );
    if ( waits.length === 0 ) {
      this.since = null;
      return false;
    }
    if ( this.since === null ) this.since = Date.now();
    return Date.now() - this.since < 60000 + 1000 * Math.max( ...waits.map( ( zone ) => zone.there_seconds ) );
  },

  // How sure a position is, for what is sent with it.
  sure( coords ) {
    return Number.isFinite( coords.accuracy ) && coords.accuracy >= 0 ? { accuracy_m: Math.min( coords.accuracy , 100000000 ) } : {};
  },

  async send() {
    if ( !this.last || !Follow.dueAfter( this.sent , this.last ) ) return;
    const here = this.last;
    this.sent = { lat: here.latitude , lon: here.longitude , at: Date.now() };
    try {
      this.took( await Api.post( "/api/location" , { lat: here.latitude , lon: here.longitude , device_id: Follow.device() , check_only: true , ...this.sure( here ) } ) );
    } catch ( error ) {
      // Tried again at the next turn of the timer.
      this.sent = null;
    }
  },

  // What the server made of a position.
  took( reply ) {
    const moved = reply.zone_id !== this.at;
    this.at = reply.zone_id;
    if ( reply.arrived ) Dom.toast( I18n.get( "zones.there_arrived" ).replace( "{zone}" , () => reply.zone_name ) );
    if ( moved ) Zones.refresh().catch( () => {} );
  },
};
