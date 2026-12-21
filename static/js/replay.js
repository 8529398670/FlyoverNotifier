// The flight behind a past alert, in a dialog over the History screen: the
// path predicted when the alert was sent, the one really flown, and the
// aircraft moved along it. An alert from before flights were recorded has only
// an approximate line (GET /api/alerts/{id}/replay).
//
// An aircraft still on that flight can be followed from here: Live asks every
// few seconds where it is (GET /api/alerts/{id}/live) and adds it to the path.
const Replay = {
  map: null,
  baseLayer: null,
  googleMark: null,
  credit: "",
  layer: null,
  flownLine: null,
  flownEdge: null,
  marker: null,
  // Where the aircraft counts as hearable at the height it is shown at, and
  // the outlines for every height in this replay, by how far they reach.
  area: null,
  outlines: new Map(),
  rule: null,
  alert: null,
  // The flown path: { at (ms) , lat , lon , altitude_ft }, oldest first.
  flown: [],
  at: 0,
  playing: false,
  frame: 0,
  lastFrame: 0,
  // Counts openings, so a slow answer cannot fill a later one.
  turn: 0,
  // Following it now. liveState is the last answer's, "" before one.
  live: false,
  liveState: "",
  liveTimer: 0,
  searchSince: 0,
  liveMs: 5000,
  searchMs: 3000,
  lostMs: 15000,
  // How long one that is not heard is still looked for, and how long after an
  // alert its aircraft can be followed (liveFor in the server).
  giveUpMs: 5 * 60 * 1000,
  liveForMs: 12 * 60 * 60 * 1000,
  // Whether the map moves along with the aircraft: not once it was dragged.
  chasing: true,
  aheadLine: null,
  // The part of the flight around the pass ends this long after it.
  aroundMs: 2 * 60 * 1000,
  // Quieter than this an estimate means only that it was far away.
  leastDb: 20,
  colors: { ahead: "#7b1fa2" , flown: "#00796b" , predicted: "#c62828" , zone: "#1f5fd6" , hearable: "#b26a00" },

  init() {
    const element = Dom.get( "replay-modal" );
    element.addEventListener( "shown.bs.modal" , () => this.load() );
    element.addEventListener( "hidden.bs.modal" , () => {
      this.turn += 1;
      this.stopLive();
      this.pause();
      if ( this.returnTo && this.returnTo.isConnected ) this.returnTo.focus( { preventScroll: true } );
    } );
    Dom.get( "replay-play" ).addEventListener( "click" , () => {
      const playing = this.playing;
      const wasLive = this.live;
      this.stopLive();
      if ( playing && !wasLive ) this.pause();
      else {
        // Live ends at the end: the replay is from the start, at the zone.
        if ( wasLive ) {
          this.at = this.last();
          if ( this.home.isValid() ) this.map.fitBounds( this.home , { animate: false , maxZoom: 15 } );
        }
        this.play();
      }
    } );
    Dom.get( "replay-live" ).addEventListener( "click" , () => {
      if ( !this.live ) this.startLive();
    } );
    Dom.get( "replay-time" ).addEventListener( "input" , ( event ) => {
      this.stopLive();
      this.pause();
      this.show( this.flown[ 0 ].at + Number( event.target.value ) * 1000 );
    } );
    this.paintPlay();
  },

  // live opens it following the aircraft.
  open( alert , live = false ) {
    this.alert = alert;
    this.openLive = live;
    this.liveState = "";
    this.paintLive();
    this.returnTo = document.activeElement;
    Dom.text( Dom.get( "replay-title" ) , this.fill( "replay.title" , { aircraft: alert.name , zone: alert.zone_name } ) );
    Dom.text( Dom.get( "replay-summary" ) , I18n.get( "ui.loading" ) );
    Dom.show( Dom.get( "replay-controls" ) , false );
    Dom.show( Dom.get( "replay-why" ) , false );
    Dom.swap( Dom.get( "replay-key" ) );
    if ( this.layer ) this.layer.clearLayers();
    bootstrap.Modal.getOrCreateInstance( Dom.get( "replay-modal" ) ).show();
  },

  fill( key , values ) {
    return Object.entries( values ).reduce( ( text , [ name , value ] ) => text.replace( "{" + name + "}" , () => value ) , I18n.get( key ) );
  },

  // Leaflet measures its box as it starts, so not before the dialog is open.
  async load() {
    const turn = this.turn += 1;
    this.prepareMap();
    let reply;
    try {
      reply = await Api.request( "/api/alerts/" + encodeURIComponent( this.alert.id ) + "/replay" );
    } catch ( error ) {
      if ( turn === this.turn ) Dom.text( Dom.get( "replay-summary" ) , error.message );
      return;
    }
    if ( turn !== this.turn ) return;
    this.draw( reply );
    if ( this.openLive ) this.startLive();
    else if ( Date.now() - Date.parse( this.alert.created_at ) < this.liveForMs ) this.askLive();
  },

  prepareMap() {
    if ( !this.map ) {
      this.map = L.map( "replay-map" ).setView( [ 0 , 0 ] , 2 );
      this.layer = L.layerGroup().addTo( this.map );
      this.map.on( "moveend" , () => this.askCredit() );
      this.map.on( "dragstart" , () => { this.chasing = false; } );
    }
    this.map.invalidateSize();
    this.setBase();
  },

  // The same map as the Map screen's: a zone can be a place Google found,
  // which may only be shown on Google's.
  setBase() {
    const provider = FlyoverMap.provider || "";
    if ( this.baseLayer && this.provider === provider ) return;
    this.provider = provider;
    if ( this.baseLayer ) this.baseLayer.remove();
    if ( this.googleMark ) this.googleMark.remove();
    this.paintCredit( "" );
    const google = provider === "google";
    this.baseLayer = google ? L.tileLayer( "/api/map-tiles/google/{z}/{x}/{y}" , { maxZoom: 22 } ) : FlyoverMap.openStreetMap( provider );
    this.baseLayer.addTo( this.map );
    if ( !google ) return;
    this.googleMark = L.control( { position: "bottomleft" } );
    this.googleMark.onAdd = () => Dom.el( "div" , { class: "google-maps-mark" , text: "Google Maps" , attrs: { translate: "no" } } );
    this.googleMark.addTo( this.map );
  },

  paintCredit( text ) {
    // Leaflet takes it as HTML.
    const safe = Dom.el( "span" , { text } ).innerHTML;
    if ( this.credit ) this.map.attributionControl.removeAttribution( this.credit );
    this.credit = safe;
    if ( safe ) this.map.attributionControl.addAttribution( safe );
  },

  // Whose data Google's map shows depends on the part in view.
  async askCredit() {
    if ( this.provider !== "google" ) return;
    const bounds = this.map.getBounds();
    const digits = ( value , most ) => Number( Math.max( -most , Math.min( most , value ) ).toFixed( 4 ) );
    const question = {
      south: digits( bounds.getSouth() , 90 ) , north: digits( bounds.getNorth() , 90 ),
      west: digits( bounds.getWest() , 180 ) , east: digits( bounds.getEast() , 180 ),
      zoom: Math.round( this.map.getZoom() ),
    };
    try {
      const answer = await Api.request( "/api/map-tiles/google/attribution" + Api.query( question ) );
      if ( this.provider === "google" ) this.paintCredit( answer.copyright );
    } catch ( error ) { /* the map itself shows when Google does not answer */ }
  },

  // ---- drawing

  // Points with each longitude on the side of the 180th meridian nearer the
  // first one, so a line across it does not go around the world.
  near( points ) {
    if ( points.length === 0 ) return [];
    const first = this.origin === null ? points[ 0 ].lon : this.origin;
    this.origin = first;
    return points.map( ( point ) => Object.assign( {} , point , { lon: point.lon + 360 * Math.round( ( first - point.lon ) / 360 ) } ) );
  },

  line( points , style ) {
    const places = points.map( ( point ) => [ point.lat , point.lon ] );
    const edge = L.polyline( places , { interactive: false , color: "#ffffff" , weight: 7 , opacity: 0.85 } ).addTo( this.layer );
    const line = L.polyline( places , Object.assign( { interactive: false , weight: 3 } , style ) ).addTo( this.layer );
    return [ edge , line ];
  },

  dot( point , text , style ) {
    L.circleMarker( [ point.lat , point.lon ] , Object.assign( { radius: 6 , weight: 2 , fillOpacity: 1 } , style ) )
      .bindTooltip( text , { direction: "top" , offset: [ 0 , -8 ] } ).addTo( this.layer );
  },

  draw( reply ) {
    this.layer.clearLayers();
    this.origin = null;
    this.marker = null;
    this.area = null;
    this.aheadLine = null;
    this.flownWhole = null;
    this.chasing = true;
    this.rule = reply.rule;
    this.reply = reply;
    this.flown = this.timed( reply.flown );
    const predicted = this.timed( reply.predicted );
    const line = this.near( reply.line );
    // The whole flight can be hundreds of miles: the map starts at the pass.
    const past = Date.parse( this.alert.pass_at ) + this.aroundMs;
    const around = this.flown.filter( ( fix ) => fix.at <= past );
    const bounds = L.latLngBounds( around.concat( predicted , line ).map( ( point ) => [ point.lat , point.lon ] ) );
    const key = [];
    this.outlines = new Map();
    this.addOutlines( reply.hearable );
    if ( this.outlines.size > 0 ) {
      // Under the zone, which is inside it.
      this.area = L.polygon( [] , { interactive: false , color: this.colors.hearable , weight: 2 , dashArray: "3 5" , fillOpacity: 0.14 } ).addTo( this.layer );
      this.showArea( reply.pass_reach_m );
      if ( reply.pass_reach_m !== null ) bounds.extend( this.area.getBounds() );
      key.push( [ "replay.key_hearable" , this.colors.hearable , "dotted" ] );
    }
    if ( reply.zone ) {
      bounds.extend( this.drawZone( reply.zone ).getBounds() );
      key.push( [ this.alert.event ? "replay.key_airport" : "replay.key_zone" , this.colors.zone , "" ] );
    }
    if ( predicted.length > 1 ) {
      this.line( predicted , { color: this.colors.predicted , dashArray: "8 6" } );
      key.push( [ "replay.key_predicted" , this.colors.predicted , "dashed" ] );
    }
    if ( line.length > 1 ) {
      this.line( line , { color: this.colors.predicted , dashArray: "8 6" } );
      this.addMarker( line[ 0 ] , this.heading( line[ 0 ] , line[ 1 ] ) );
      key.push( [ "replay.key_estimated" , this.colors.predicted , "dashed" ] );
    }
    const replayable = this.flown.length > 1;
    if ( replayable ) {
      this.drawFlown();
      key.push( [ "replay.key_flown" , this.colors.flown , "" ] );
      const alerted = this.placeAt( Date.parse( this.alert.created_at ) );
      this.dot( alerted , I18n.get( "replay.key_alert" ) , { color: this.colors.predicted , fillColor: "#ffffff" } );
      if ( reply.nearest ) this.dot( this.near( [ reply.nearest ] )[ 0 ] , I18n.get( "replay.key_nearest" ) , { color: "#ffffff" , fillColor: this.colors.flown } );
    }
    this.key = key;
    this.paintKey();
    Dom.text( Dom.get( "replay-summary" ) , this.summary( reply ) );
    const why = this.why( reply );
    Dom.text( Dom.get( "replay-why" ) , why );
    Dom.show( Dom.get( "replay-why" ) , why !== "" );
    Dom.show( Dom.get( "replay-controls" ) , replayable );
    this.map.invalidateSize();
    this.home = bounds.isValid() ? bounds.pad( 0.08 ) : bounds;
    if ( this.home.isValid() ) this.map.fitBounds( this.home , { animate: false , maxZoom: 15 } );
    if ( !replayable ) return;
    this.show( this.flown[ 0 ].at );
    if ( !this.openLive && !window.matchMedia( "(prefers-reduced-motion: reduce)" ).matches ) this.play();
  },

  timed( fixes ) {
    return this.near( fixes ).map( ( fix ) => Object.assign( fix , { at: Date.parse( fix.at ) } ) );
  },

  addOutlines( areas ) {
    areas.forEach( ( area ) => this.outlines.set( area.reach_m , this.near( area.outline ).map( ( point ) => [ point.lat , point.lon ] ) ) );
  },

  // The whole of it faint, and over that what has been flown so far.
  drawFlown() {
    this.flownWhole = L.polyline( this.flown.map( ( fix ) => [ fix.lat , fix.lon ] ) , { interactive: false , color: this.colors.flown , weight: 3 , opacity: 0.45 } ).addTo( this.layer );
    [ this.flownEdge , this.flownLine ] = this.line( [] , { color: this.colors.flown } );
    if ( !this.marker ) this.addMarker( this.flown[ 0 ] , 0 );
  },

  paintKey() {
    const rows = this.live ? this.key.concat( [ [ "replay.key_ahead" , this.colors.ahead , "dashed" ] ] ) : this.key;
    Dom.swap( Dom.get( "replay-key" ) , ...rows.map( ( [ text , color , style ] ) => {
      const sample = Dom.el( "span" , { class: "replay-line" + ( style ? " is-" + style : "" ) , attrs: { "aria-hidden": "true" } } );
      sample.style.borderColor = color;
      return Dom.el( "span" , { children: [ sample , Dom.el( "span" , { text: I18n.get( text ) } ) ] } );
    } ) );
  },

  drawZone( zone ) {
    const style = { interactive: false , color: this.colors.zone , weight: 2 , fillOpacity: 0.12 };
    if ( zone.shape === "polygon" ) return L.polygon( this.near( zone.points ).map( ( point ) => [ point.lat , point.lon ] ) , style ).addTo( this.layer );
    const center = this.near( [ zone.center ] )[ 0 ];
    return L.circle( [ center.lat , center.lon ] , Object.assign( { radius: zone.radius_m } , style ) ).addTo( this.layer );
  },

  // With no reach it is too high to be heard from anywhere.
  showArea( reach_m ) {
    if ( this.area ) this.area.setLatLngs( this.outlines.get( reach_m ) || [] );
  },

  // Why the zone alerted: what was expected, and what it counts.
  why( reply ) {
    const rule = reply.rule;
    if ( this.alert.plane_alert_id ) return this.fill( this.alert.event ? "replay.why_" + this.alert.event : "replay.why_plane" , { airport: this.alert.zone_name , alert: this.alert.plane_alert_name , distance: Units.distance( this.alert.distance_m ) } );
    if ( !rule ) return "";
    const values = { distance: Units.distance( this.alert.distance_m ) , altitude: Units.height( this.alert.altitude_ft ) , db: this.alert.loudest_db.toFixed( 0 ) , least: rule.heard_above_db.toFixed( 0 ) };
    const overhead = rule.mode === "overhead";
    const parts = [ overhead ? I18n.get( "replay.why_overhead" ) : this.fill( this.alert.overhead ? "replay.why_over" : "replay.why_aside" , values ) ];
    if ( !overhead ) parts.push( this.fill( rule.mode === "military" ? "replay.why_least_military" : "replay.why_least" , values ) );
    if ( !overhead && rule.overhead_counts ) parts.push( I18n.get( "replay.why_military" ) );
    if ( !overhead && rule.ignore_height ) parts.push( I18n.get( "replay.why_height" ) );
    if ( !rule.saved ) parts.push( I18n.get( "replay.why_now" ) );
    return parts.join( " " );
  },

  addMarker( point , heading ) {
    this.marker = L.marker( [ point.lat , point.lon ] , { icon: FlyoverMap.icon( this.alert.icon ) , interactive: false , keyboard: false , zIndexOffset: 1000 } ).addTo( this.layer );
    this.marker.getElement().classList.add( "is-coming" );
    this.turnTo( heading );
  },

  turnTo( heading ) {
    if ( AircraftIcons.of( this.alert.icon ).fixed ) return;
    this.marker.getElement().querySelector( "svg" ).style.transform = "rotate(" + heading + "deg)";
  },

  // Over this little way the world is flat.
  heading( from , to ) {
    const east = ( to.lon - from.lon ) * Math.cos( ( from.lat + to.lat ) * Math.PI / 360 );
    return Math.atan2( east , to.lat - from.lat ) * 180 / Math.PI;
  },

  summary( reply ) {
    if ( reply.kind !== "recorded" ) return I18n.get( reply.kind === "estimated" ? "replay.estimated" : "replay.none" );
    if ( reply.live && !reply.nearest && Date.now() < Date.parse( this.alert.pass_at ) + this.aroundMs ) return I18n.get( "replay.live" );
    if ( this.flown.length < 2 ) return I18n.get( "replay.too_short" );
    if ( !reply.zone ) return I18n.get( "replay.no_zone" );
    if ( !reply.nearest ) return this.fill( "replay.no_pass" , { zone: this.alert.zone_name } );
    const late = Math.round( ( Date.parse( reply.nearest.at ) - Date.parse( this.alert.pass_at ) ) / 1000 );
    const difference = Math.abs( late ) < 5 ? I18n.get( "replay.as_predicted" ) : this.fill( late > 0 ? "replay.later" : "replay.earlier" , { count: String( Math.abs( late ) ) } );
    return this.fill( reply.nearest.distance_m === 0 ? "replay.passed_over" : "replay.passed_aside" , {
      zone: this.alert.zone_name , distance: Units.distance( reply.nearest.distance_m ) , time: this.clock( Date.parse( reply.nearest.at ) ) , difference,
    } );
  },

  // ---- moving

  last() { return this.flown[ this.flown.length - 1 ].at; },

  // Where it was at a moment, between the two positions around it.
  placeAt( at ) {
    let index = this.flown.findIndex( ( fix ) => fix.at > at );
    if ( index === -1 ) index = this.flown.length - 1;
    index = Math.max( 1 , index );
    const from = this.flown[ index - 1 ];
    const to = this.flown[ index ];
    const part = Math.max( 0 , Math.min( 1 , ( at - from.at ) / ( to.at - from.at ) ) );
    const between = ( a , b ) => a + part * ( b - a );
    const known = [ from.altitude_ft , to.altitude_ft ].every( ( feet ) => feet !== null );
    return {
      index,
      lat: between( from.lat , to.lat ),
      lon: between( from.lon , to.lon ),
      altitude_ft: known ? between( from.altitude_ft , to.altitude_ft ) : null,
      heading: this.heading( from , to ),
      // The estimates are for the nearer of the two.
      near: part < 0.5 ? from : to,
    };
  },

  show( at ) {
    this.at = Math.max( this.flown[ 0 ].at , Math.min( this.last() , at ) );
    const place = this.placeAt( this.at );
    this.marker.setLatLng( [ place.lat , place.lon ] );
    this.turnTo( place.heading );
    const path = this.flown.slice( 0 , place.index ).concat( place ).map( ( fix ) => [ fix.lat , fix.lon ] );
    this.flownEdge.setLatLngs( path );
    this.flownLine.setLatLngs( path );
    this.keepInView( place );
    const slider = Dom.get( "replay-time" );
    slider.max = String( Math.ceil( ( this.last() - this.flown[ 0 ].at ) / 1000 ) );
    const when = this.fill( "replay.now" , { time: this.clock( this.at ) , when: this.fromAlert() } );
    slider.value = String( Math.round( ( this.at - this.flown[ 0 ].at ) / 1000 ) );
    slider.setAttribute( "aria-valuetext" , when );
    this.showArea( place.near.reach_m );
    const now = [ when ];
    if ( place.altitude_ft !== null ) now.push( Units.height( place.altitude_ft ) );
    if ( place.near.db !== null && this.rule && this.rule.mode !== "overhead" ) {
      const level = place.near.counts ? ( place.near.db < this.rule.heard_above_db ? "replay.loud_anyway" : "replay.loud_counts" ) : place.near.db < this.leastDb ? "replay.loud_none" : "replay.loud_less";
      now.push( this.fill( level , { db: place.near.db.toFixed( 0 ) } ) );
    }
    Dom.text( Dom.get( "replay-now" ) , now.join( " · " ) );
  },

  // Only while it moves by itself: a map that jumps under a hand is no help.
  keepInView( place ) {
    if ( !this.chasing || !this.playing ) return;
    const spot = L.latLng( place.lat , place.lon );
    if ( !this.map.getBounds().pad( -0.1 ).contains( spot ) ) this.map.panTo( spot , { animate: false } );
  },

  fromAlert() {
    const seconds = Math.round( ( this.at - Date.parse( this.alert.created_at ) ) / 1000 );
    const size = Math.abs( seconds );
    const length = Math.floor( size / 60 ) + ":" + String( size % 60 ).padStart( 2 , "0" );
    return this.fill( seconds < 0 ? "replay.before_alert" : "replay.after_alert" , { length } );
  },

  clock( at ) {
    return new Date( at ).toLocaleTimeString( [] , { hour: "numeric" , minute: "2-digit" , second: "2-digit" } );
  },

  play() {
    this.chasing = true;
    if ( this.at >= this.last() ) this.show( this.flown[ 0 ].at );
    this.playing = true;
    this.run();
  },

  run() {
    window.cancelAnimationFrame( this.frame );
    this.lastFrame = performance.now();
    this.paintPlay();
    this.frame = window.requestAnimationFrame( ( now ) => this.step( now ) );
  },

  pause() {
    this.playing = false;
    window.cancelAnimationFrame( this.frame );
    this.paintPlay();
  },

  step( now ) {
    if ( !this.playing ) return;
    const passed = Math.max( 0 , now - this.lastFrame );
    this.lastFrame = now;
    this.show( this.at + passed * ( this.live ? this.livePace() : Number( Dom.get( "replay-speed" ).value ) ) );
    if ( this.at >= this.last() && !this.live ) this.pause();
    else this.frame = window.requestAnimationFrame( ( next ) => this.step( next ) );
  },

  paintPlay() {
    // Live, the button is the way to the replay.
    const playing = this.playing && !this.live;
    const label = I18n.get( playing ? "replay.pause" : "replay.play" );
    const button = Dom.get( "replay-play" );
    button.setAttribute( "aria-label" , label );
    button.title = label;
    Dom.get( "replay-play-icon" ).className = "bi " + ( playing ? "bi-pause-fill" : "bi-play-fill" );
  },

  // ---- following it live

  startLive() {
    this.live = true;
    this.searchSince = Date.now();
    this.chasing = true;
    // Close enough to see it move, whatever the replay showed.
    if ( this.flown.length > 1 ) {
      this.map.setView( this.spot( this.flown[ this.flown.length - 1 ] ) , Math.max( this.map.getZoom() , 11 ) , { animate: false } );
      this.at = this.last();
      this.playing = true;
      this.run();
    }
    this.paintKey();
    this.paintLive();
    this.askLive();
  },

  stopLive() {
    window.clearTimeout( this.liveTimer );
    if ( !this.live ) return;
    this.live = false;
    if ( this.aheadLine ) this.aheadLine.forEach( ( line ) => line.remove() );
    this.aheadLine = null;
    if ( this.reply ) Dom.text( Dom.get( "replay-summary" ) , this.summary( this.reply ) );
    this.paintKey();
    this.paintLive();
  },

  spot( point ) { return [ point.lat , point.lon ]; },

  // It is shown where it was one answer ago, moving on to where it was at the
  // last one. Far behind, it hurries.
  livePace() {
    const behind = ( this.last() - this.at ) / 1000;
    return behind > 60 ? 1e6 : Math.max( 0.5 , behind / 6 );
  },

  // Asks where it is now. Without Live on it is only to know whether to offer
  // it.
  async askLive() {
    window.clearTimeout( this.liveTimer );
    const turn = this.turn;
    let wait = this.liveMs;
    try {
      const last = this.flown.length > 0 ? new Date( this.last() ).toISOString() : "";
      const reply = await Api.request( "/api/alerts/" + encodeURIComponent( this.alert.id ) + "/live" + Api.query( last ? { since: last } : {} ) );
      if ( turn !== this.turn ) return;
      this.liveState = reply.state;
      if ( this.live ) this.takeLive( reply );
    } catch ( error ) {
      if ( turn !== this.turn ) return;
      if ( this.live ) Dom.text( Dom.get( "replay-summary" ) , error.message );
      wait = this.lostMs;
    }
    this.paintLive();
    if ( this.liveState === "searching" ) wait = this.searchMs;
    if ( this.liveState === "lost" ) wait = this.lostMs;
    if ( this.liveState === "flying" ) this.searchSince = Date.now();
    const again = this.live ? this.liveState !== "landed" && Date.now() - this.searchSince < this.giveUpMs : this.liveState === "searching" && Date.now() - this.searchSince < this.lostMs;
    if ( again ) this.liveTimer = window.setTimeout( () => this.askLive() , wait );
  },

  takeLive( reply ) {
    Dom.text( Dom.get( "replay-summary" ) , this.fill( "replay.state_" + reply.state , { aircraft: this.alert.name } ) );
    if ( reply.state !== "flying" ) return;
    this.addOutlines( reply.hearable );
    const first = this.flown.length < 2;
    const had = this.flown.length;
    const since = had > 0 ? this.last() : 0;
    this.flown = this.flown.concat( this.timed( reply.flown ).filter( ( fix ) => fix.at > since ) );
    if ( this.flown.length < 2 ) return;
    if ( this.flownWhole ) this.flownWhole.setLatLngs( this.flown.map( this.spot ) );
    else {
      this.drawFlown();
      this.key.push( [ "replay.key_flown" , this.colors.flown , "" ] );
      this.paintKey();
      Dom.show( Dom.get( "replay-controls" ) , true );
    }
    if ( this.aheadLine ) this.aheadLine.forEach( ( line ) => line.remove() );
    this.aheadLine = this.line( this.near( reply.path ) , { color: this.colors.ahead , dashArray: "8 6" } );
    this.marker.setZIndexOffset( 1000 );
    if ( window.matchMedia( "(prefers-reduced-motion: reduce)" ).matches || first ) this.at = this.last();
    if ( first ) this.map.setView( this.spot( this.flown[ this.flown.length - 1 ] ) , 11 , { animate: false } );
    this.playing = true;
    this.run();
  },

  // Live is offered for an aircraft that can be followed, and stays while it is.
  paintLive() {
    const button = Dom.get( "replay-live" );
    Dom.show( button , this.live || this.liveState === "flying" );
    button.setAttribute( "aria-pressed" , String( this.live ) );
    button.classList.toggle( "btn-danger" , this.live );
    button.classList.toggle( "btn-outline-danger" , !this.live );
    Dom.get( "replay-speed" ).disabled = this.live;
    this.paintPlay();
  },
};
