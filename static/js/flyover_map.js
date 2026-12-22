// The Map screen: the map itself, the aircraft on it and the On the way list.
// The zones beside it are zones.js, the maps people save maps.js, the place
// search places.js, following a phone follow.js, turning the map map_turn.js,
// and the ground under it vector_base.js.
//
// Aircraft are asked for by what the map shows, wherever it is scrolled: again
// each time it moves, and every few seconds, only while this screen is showing
// and the tab is in front. Positions move all the time, so there is nothing
// for the server to nudge about (changes.js).
const FlyoverMap = {
  everyMs: 5000,
  // Sooner, while the server is still hearing about somewhere new.
  lookingMs: 1500,
  // That many times at most, for somewhere no source answers about.
  lookingMost: 8,
  looked: 0,
  // Once the map has stopped moving.
  settleMs: 250,
  // However much it moves, no more often than this.
  leastMs: 1000,
  askedAt: 0,
  settling: null,
  // Tells this page's map from the person's others.
  viewID: Math.random().toString( 36 ).slice( 2 , 10 ),
  // Where the map was left, in this browser.
  placeKey: "map-place",
  nearZoom: 8,
  map: null,
  zoneLayer: null,
  // Where an aircraft counts as hearable from each zone: the one whose details
  // are open, else a usual one. Under everything else.
  hearLayer: null,
  hearable: true,
  hearableKey: "map-hearable",
  usual: { kind: "airliner" , altitude_ft: 5000 , typical: true },
  // What the areas on the map are for, and the zones they are around.
  heard: "",
  hearing: 0,
  // Bring the area of the zone in the form into view once it is drawn.
  fitHeard: false,
  // Keep it in view, once, after someone changed what decides its size.
  keepHeard: false,
  zones: [],
  pathLayer: null,
  // Where the opened aircraft has been, under the paths.
  trailLayer: null,
  trailStyle: { color: "#00796b" , weight: 3 , edge: 7 },
  markers: {},
  timer: null,
  asking: false,
  // It moved while a question was out: ask again straight after.
  moved: false,
  hereMarker: null,
  // How a path is drawn, by what it is going to do (reachOf). The edge is a
  // pale line under it, so it stands out from the roads on the map.
  pathStyles: {
    alert: { color: "#c62828" , weight: 4 , edge: 8 },
    reach: { color: "#8e24aa" , weight: 3 , edge: 7 , dashArray: "8 6" },
    none: { color: "#37474f" , weight: 2 , opacity: 0.6 },
  },
  // Paths for every aircraft, or only for those that will reach a zone or the
  // person.
  allPaths: true,
  pathsKey: "map-all-paths",
  // The last answer, to draw again when that changes.
  payload: null,
  // The mark whose tooltip is open: marks are made again with each answer.
  openMark: "",
  // Where each opened aircraft is flying, by its hex and name, and when that
  // was asked. The server works out the landing again each time.
  flights: {},
  flightEveryMs: 60000,

  // What someone shared is being looked at (shared_map.js), not one's own.
  visiting: false,
  airportLayer: null,
  // The saved map it was last moved to, "" for everything.
  openMap: "",

  async init( me ) {
    Dom.show( Dom.get( "map-panel" ) , true );
    // The first screen for anyone who has it.
    Nav.fallback = "map";
    this.build();

    this.hearable = window.localStorage.getItem( this.hearableKey ) !== "off";
    this.paintHearable();
    Dom.all( "[data-hearable]" ).forEach( ( button ) => button.addEventListener( "click" , () => {
      this.hearable = !this.hearable;
      window.localStorage.setItem( this.hearableKey , this.hearable ? "on" : "off" );
      this.paintHearable();
      this.drawHearable( true );
    } ) );

    // Leaflet measures its box once, and a hidden screen has no size.
    window.addEventListener( "nav" , ( event ) => {
      if ( event.detail.screen === "map" ) this.opened();
      else this.setFull( false );
    } );
    Places.init();
    try {
      await Zones.init( me );
    } finally {
      // Places.take sets it, unless the zones did not load.
      if ( !this.baseLayer ) this.setBase( "" );
    }
    Follow.init( me );
  },

  // Someone else's map, with SharedMap's answers in place of the person's own.
  visit() {
    this.visiting = true;
    this.build();
    this.setBase( "" );
    this.drawVisited();
    this.map.invalidateSize();
    this.showView( SharedMap.map.view );
    this.fitted = true;
    this.poll();
  },

  drawVisited() {
    this.drawZones( SharedMap.zones() , null );
    this.drawAirports();
  },

  // The map itself and what goes with it wherever it is shown.
  build() {
    this.map = L.map( "flyover-map" , { worldCopyJump: true , maxZoom: 18 , minZoom: 3 } ).setView( [ 39.5 , -98.35 ] , 4 );
    this.map.attributionControl.setPrefix( false );
    MapTurn.init( this.map );
    this.hearLayer = L.layerGroup().addTo( this.map );
    this.zoneLayer = L.layerGroup().addTo( this.map );
    this.airportLayer = L.layerGroup().addTo( this.map );
    this.trailLayer = L.layerGroup().addTo( this.map );
    this.pathLayer = L.layerGroup().addTo( this.map );
    Dom.get( "map-fit" ).addEventListener( "click" , () => this.fit() );
    this.initFull();
    this.initSheet();
    this.allPaths = window.localStorage.getItem( this.pathsKey ) !== "off";
    this.paintPaths();
    Dom.get( "map-paths" ).addEventListener( "click" , () => {
      this.allPaths = !this.allPaths;
      window.localStorage.setItem( this.pathsKey , this.allPaths ? "on" : "off" );
      this.paintPaths();
      if ( this.payload ) this.draw( this.payload );
    } );
    this.map.on( "moveend" , () => this.onMoved() );
    this.map.on( "zoomend" , () => this.paintZoom() );
    this.paintZoom();
    AircraftIcons.fillKey( Dom.get( "aircraft-key" ) );
    document.addEventListener( "visibilitychange" , () => this.poll() );
  },

  // ---- full screen

  // The map fills the page, and the page the screen where the browser lets
  // it: an iPhone does not. It is the whole page that goes full screen, not
  // the map alone, so messages still show over it.
  full: false,
  // How far down the page was: without the map in it, it is too short to stay
  // there.
  pageTop: 0,

  initFull() {
    Dom.get( "map-full" ).addEventListener( "click" , () => this.setFull( !this.full ) );
    document.addEventListener( "fullscreenchange" , () => {
      if ( !document.fullscreenElement ) this.setFull( false );
    } );
    document.addEventListener( "keydown" , ( event ) => {
      if ( event.key === "Escape" && this.full && !event.defaultPrevented ) this.setFull( false );
    } );
  },

  setFull( full ) {
    if ( full === this.full ) return;
    this.full = full;
    if ( full ) this.pageTop = window.scrollY;
    document.documentElement.classList.toggle( "map-is-full" , full );
    if ( !full && Dom.get( "map-panel" ).classList.contains( "view-active" ) ) window.scrollTo( { top: this.pageTop , behavior: "instant" } );
    const button = Dom.get( "map-full" );
    const label = I18n.get( full ? "map.full_stop" : "map.full_start" );
    button.setAttribute( "aria-label" , label );
    button.title = label;
    button.classList.toggle( "is-on" , full );
    Dom.get( "map-full-icon" ).className = "bi " + ( full ? "bi-fullscreen-exit" : "bi-fullscreen" );
    this.map.invalidateSize();
    // Refused, it still fills the page.
    if ( full && document.documentElement.requestFullscreen ) document.documentElement.requestFullscreen().catch( () => {} );
    if ( !full && document.fullscreenElement ) document.exitFullscreen().catch( () => {} );
  },

  // ---- the map under everything

  // Who finds this person's places ("" before that is known), and what is
  // drawn for them. Google's results may only be shown on Google's map, so
  // when that fails it says so, and never shows another in its place.
  provider: null,
  baseLayer: null,
  googleMark: null,
  credit: "",
  creditTimer: null,

  credits( provider ) {
    const credits = [ "&copy; <a href=\"https://www.openstreetmap.org/copyright\" target=\"_blank\" rel=\"noopener\">OpenStreetMap</a>" ];
    // The search's free plan asks for this.
    if ( provider === "geoapify" ) credits.push( "Powered by <a href=\"https://www.geoapify.com/\" target=\"_blank\" rel=\"noopener\">Geoapify</a>" );
    return credits;
  },

  // Names that stay upright when the map turns, or finished pictures where
  // those cannot be drawn.
  ground( provider ) {
    const credits = [ "<a href=\"https://openfreemap.org\" target=\"_blank\" rel=\"noopener\">OpenFreeMap</a>" , "<a href=\"https://www.openmaptiles.org/\" target=\"_blank\" rel=\"noopener\">&copy; OpenMapTiles</a>" ];
    const layer = new VectorBase( { attribution: credits.concat( this.credits( provider ) ).join( " | " ) } );
    layer.on( "failed" , () => {
      if ( this.baseLayer !== layer ) return;
      layer.remove();
      this.baseLayer = this.openStreetMap( provider ).addTo( this.map );
    } );
    return layer;
  },

  openStreetMap( provider ) {
    // crossOrigin: this page only takes a picture from another site when it
    // is asked for that way (Cross-Origin-Embedder-Policy). referrerPolicy:
    // OpenStreetMap refuses tiles to a page that does not say where it is.
    return L.tileLayer( "https://tile.openstreetmap.org/{z}/{x}/{y}.png" , {
      maxZoom: 19,
      crossOrigin: "anonymous",
      referrerPolicy: "strict-origin-when-cross-origin",
      attribution: this.credits( provider ).join( " | " ),
    } );
  },

  setBase( provider ) {
    if ( this.baseLayer && this.provider === provider ) return;
    this.provider = provider;
    const google = provider === "google";
    if ( this.baseLayer ) this.baseLayer.remove();
    this.paintCredit( "" );
    Dom.show( Dom.get( "map-google-failed" ) , false );
    if ( google ) {
      // Through this server, which adds the key (routes/map_tiles.go).
      this.baseLayer = L.tileLayer( "/api/map-tiles/google/{z}/{x}/{y}" , { maxZoom: 22 } );
      let failed = false;
      const paint = () => Dom.show( Dom.get( "map-google-failed" ) , failed );
      this.baseLayer.on( "loading" , () => { failed = false; } );
      this.baseLayer.on( "tileerror" , () => {
        failed = true;
        paint();
      } );
      this.baseLayer.on( "load" , paint );
    } else {
      this.baseLayer = this.ground( provider );
    }
    this.baseLayer.addTo( this.map );
    if ( !this.googleMark ) {
      this.googleMark = L.control( { position: "bottomleft" } );
      this.googleMark.onAdd = () => Dom.el( "div" , { class: "google-maps-mark" , text: "Google Maps" , attrs: { translate: "no" } } );
    }
    this.googleMark.remove();
    if ( google ) {
      this.googleMark.addTo( this.map );
      this.askCredit();
    }
  },

  paintCredit( text ) {
    const control = this.map.attributionControl;
    // Leaflet takes it as HTML.
    const safe = Dom.el( "span" , { text } ).innerHTML;
    if ( this.credit ) control.removeAttribution( this.credit );
    this.credit = safe;
    if ( safe ) control.addAttribution( safe );
  },

  // Whose data Google's map shows depends on the part in view.
  askCredit() {
    window.clearTimeout( this.creditTimer );
    if ( this.provider !== "google" ) return;
    this.creditTimer = window.setTimeout( async () => {
      if ( this.provider !== "google" || !this.showing() ) return;
      const question = Object.assign( this.box() , { zoom: Math.round( this.map.getZoom() ) } );
      try {
        const answer = await Api.request( "/api/map-tiles/google/attribution" + Api.query( question ) );
        if ( this.provider === "google" ) this.paintCredit( answer.copyright );
      } catch ( error ) { /* the map itself says when Google does not answer */ }
    } , this.settleMs );
  },

  paintPaths() {
    const button = Dom.get( "map-paths" );
    button.setAttribute( "aria-pressed" , String( this.allPaths ) );
    Dom.get( "map-paths-mark" ).classList.toggle( "bi-check-square" , this.allPaths );
    Dom.get( "map-paths-mark" ).classList.toggle( "bi-square" , !this.allPaths );
  },

  paintHearable() {
    Dom.all( "[data-hearable]" ).forEach( ( button ) => {
      button.setAttribute( "aria-pressed" , String( this.hearable ) );
      button.querySelector( ".bi" ).classList.toggle( "bi-check-square" , this.hearable );
      button.querySelector( ".bi" ).classList.toggle( "bi-square" , !this.hearable );
    } );
    Dom.show( Dom.get( "zone-hearable-off" ) , !this.hearable );
  },

  // The aircraft whose details are open, or null.
  openAircraft() {
    const marker = Object.values( this.markers ).find( ( each ) => each.isPopupOpen() );
    return marker ? marker.aircraft : null;
  },

  // Asks again only when the aircraft, its height or the zones have changed.
  // The zone in the form is not among the zones, and is asked about as the
  // form has it.
  async drawHearable( again ) {
    if ( this.visiting ) return;
    const note = Dom.get( "map-hearable-note" );
    // Someone who may only look cannot ask about a form, and has not changed
    // the zone in it.
    const zones = ( App.viewOnly() ? Zones.rows : this.zones ).filter( ( zone ) => Zones.isOn( zone ) && zone.mode !== "overhead" );
    const draft = Zones.hearingDraft();
    if ( !this.hearable || ( zones.length === 0 && !draft ) ) {
      this.hearing += 1;
      this.heard = "";
      this.keepHeard = false;
      Dom.show( Dom.get( "zone-hearable-quiet" ) , false );
      this.hearLayer.clearLayers();
      Dom.show( note , false );
      return;
    }
    const open = this.openAircraft();
    const known = open && !open.on_ground && open.altitude_ft !== null;
    const question = known ? { kind: open.kind , altitude_ft: Math.round( open.altitude_ft / 100 ) * 100 , civilian: !open.military , hex: open.hex } : this.usual;
    const key = JSON.stringify( [ question , known ? open.hex : "" , draft ] );
    if ( !again && key === this.heard ) {
      this.keepHeard = false;
      return;
    }
    this.heard = key;
    const turn = this.hearing += 1;
    let reply;
    let drafted;
    try {
      [ reply , drafted ] = await Promise.all( [
        zones.length > 0 ? Api.request( "/api/zones/hearable" + Api.query( question ) ) : { areas: [] },
        draft ? Api.post( "/api/zones/hearable/preview" , Object.assign( {} , question , draft ) ) : { area: null },
      ] );
    } catch ( error ) {
      // The next answer about the aircraft asks again.
      if ( turn !== this.hearing ) return;
      this.heard = "";
      // Left there, the last shape would look like the answer.
      this.hearLayer.clearLayers();
      Dom.text( note , I18n.get( "map.hearable_failed" ) );
      Dom.show( note , true );
      return;
    }
    if ( turn !== this.hearing ) return;
    this.hearLayer.clearLayers();
    const areas = reply.areas.filter( ( area ) => zones.some( ( zone ) => zone.id === area.zone_id ) );
    if ( drafted.area ) areas.push( drafted.area );
    areas.forEach( ( area ) => {
      const shape = L.polygon( area.outline.map( ( point ) => [ point.lat , point.lon ] ) , { interactive: false , color: "#b26a00" , weight: 2 , dashArray: "3 5" , fillOpacity: 0.12 } ).addTo( this.hearLayer );
      if ( area === drafted.area ) this.keepInView( shape.getBounds() );
    } );
    if ( draft ) this.fitHeard = this.keepHeard = false;
    // Nothing is drawn around the zone in the form: say why, beside the slider
    // too.
    const quiet = !known && draft && !drafted.area && draft.shape !== "follow";
    Dom.text( Dom.get( "zone-hearable-quiet" ) , I18n.get( "map.hearable_quiet" ).replace( "{altitude}" , Units.height( question.altitude_ft ) ) );
    Dom.show( Dom.get( "zone-hearable-quiet" ) , quiet );
    const text = quiet ? "map.hearable_quiet" : !known ? "map.hearable_usual" : areas.length > 0 ? "map.hearable_open" : "map.hearable_none";
    Dom.text( note , I18n.get( text ).replace( "{aircraft}" , () => ( known ? open.name : "" ) ).replace( "{altitude}" , Units.height( question.altitude_ft ) ) );
    Dom.show( note , true );
  },

  // Moves the map to an area that was just asked for, or that a change made too
  // large or too small to see. A menu open over the map does not count as view.
  keepInView( bounds ) {
    // What follows is for an upright map.
    if ( MapTurn.on && ( this.fitHeard || this.keepHeard ) ) Follow.leave();
    const size = this.map.getSize();
    const menu = document.querySelector( "#zone-bar .dropdown-menu.show" );
    const pad = { left: 0 , right: 0 , top: 0 };
    if ( menu ) {
      const [ over , frame ] = [ menu.getBoundingClientRect() , this.map.getContainer().getBoundingClientRect() ];
      const hidden = { left: over.right - frame.left , right: frame.right - over.left , top: over.bottom - frame.top };
      const share = { left: hidden.left / size.x , right: hidden.right / size.x , top: hidden.top / size.y };
      // The side of the menu with the most map left beside it.
      const side = Object.keys( share ).sort( ( a , b ) => share[ a ] - share[ b ] )[ 0 ];
      if ( Object.values( hidden ).every( ( pixels ) => pixels > 0 ) && share[ side ] < 0.6 ) pad[ side ] = hidden[ side ];
    }
    const from = this.map.latLngToContainerPoint( bounds.getNorthWest() );
    const to = this.map.latLngToContainerPoint( bounds.getSouthEast() );
    const outside = from.x < pad.left || from.y < pad.top || to.x > size.x - pad.right || to.y > size.y;
    if ( !this.fitHeard && !( this.keepHeard && ( outside || to.x - from.x < 60 ) ) ) return;
    this.map.fitBounds( bounds.pad( 0.1 ) , { paddingTopLeft: [ pad.left , pad.top ] , paddingBottomRight: [ pad.right , 0 ] , animate: false } );
  },

  // Far out, the icons are drawn smaller so they do not hide each other.
  paintZoom() {
    Dom.get( "flyover-map" ).classList.toggle( "is-far" , this.map.getZoom() < this.nearZoom );
  },

  showing() {
    return Dom.get( "map-panel" ).classList.contains( "view-active" ) && !document.hidden;
  },

  opened() {
    this.map.invalidateSize();
    if ( !this.fitted || this.openMap !== Maps.id() ) {
      this.openMap = Maps.id();
      this.start();
      this.fitted = true;
      this.drawAirports();
    }
    this.askCredit();
    this.poll();
    this.openLink();
  },

  // ---- the aircraft an alert is about

  // The hex of the one to open as soon as it is drawn.
  linked: "",

  // An alert opens /map?aircraft=...&alert=... (server/flyover/message.go).
  // The address is cleaned at once, so a reload does not do it again.
  async openLink() {
    const link = new URLSearchParams( window.location.search );
    const hex = link.get( "aircraft" );
    if ( !hex ) return;
    window.history.replaceState( null , "" , window.location.pathname );
    try {
      // With no box this is everything around the person and their zones.
      const payload = await Api.request( "/api/aircraft" );
      const aircraft = payload.aircraft.find( ( each ) => each.hex === hex );
      if ( aircraft ) {
        this.linked = hex;
        this.map.setView( this.at( aircraft ) , Math.max( this.map.getZoom() , 12 ) );
        this.poll();
        return;
      }
      // It has gone: its flight is under History.
      const past = await Api.request( "/api/alerts" );
      const alert = past.alerts.find( ( each ) => each.id === link.get( "alert" ) );
      if ( alert ) {
        Nav.go( "/alerts/history" );
        Replay.open( alert );
      } else Dom.toast( I18n.get( "map.aircraft_gone" ) );
    } catch ( error ) { App.showError( error.message ); }
  },

  openLinked() {
    if ( !this.linked || !this.markers[ this.linked ] ) return;
    const hex = this.linked;
    this.linked = "";
    this.focus( hex );
  },

  // Goes to a saved map's view, whatever the shape of this screen.
  showView( view ) {
    const east = view.east > view.west ? view.east : view.east + 360;
    this.map.fitBounds( [ [ view.south , view.west ] , [ view.north , east ] ] , { animate: false } );
  },

  // Where to open: a saved map's own view, else where it was left, else the
  // zones.
  start() {
    const map = Maps.now();
    if ( map ) {
      this.showView( map.view );
      return;
    }
    const place = this.savedPlace();
    if ( place ) this.map.setView( [ place.lat , place.lon ] , place.zoom );
    else this.fit();
  },

  savedPlace() {
    try {
      const place = JSON.parse( window.localStorage.getItem( this.placeKey ) );
      return place && [ place.lat , place.lon , place.zoom ].every( Number.isFinite ) ? place : null;
    } catch ( error ) { return null; }
  },

  onMoved() {
    if ( !this.fitted ) return;
    // The server looks where the map opens, not where a visitor has moved it.
    if ( this.visiting ) {
      if ( this.payload ) this.drawStatus( this.payload );
      return;
    }
    this.askCredit();
    const center = this.map.getCenter().wrap();
    if ( !this.openMap && !Maps.id() ) window.localStorage.setItem( this.placeKey , JSON.stringify( { lat: center.lat , lon: center.lng , zoom: this.map.getZoom() } ) );
    window.clearTimeout( this.settling );
    this.settling = window.setTimeout( () => this.poll() , Math.max( this.settleMs , this.askedAt + this.leastMs - Date.now() ) );
    this.looked = 0;
  },

  // The part of the world in sight, as GET /api/aircraft takes it.
  box() {
    const bounds = this.map.getBounds();
    const whole = bounds.getEast() - bounds.getWest() >= 360;
    const around = ( lon ) => L.latLng( 0 , lon ).wrap().lng;
    const digits = ( value ) => Number( value.toFixed( 4 ) );
    return {
      south: digits( Math.max( bounds.getSouth() , -90 ) ),
      north: digits( Math.min( bounds.getNorth() , 90 ) ),
      west: whole ? -180 : digits( around( bounds.getWest() ) ),
      east: whole ? 180 : digits( around( bounds.getEast() ) ),
    };
  },

  // A place on the copy of the world in sight: the map can be scrolled past
  // the 180th meridian.
  at( point ) {
    return [ point.lat , point.lon + 360 * Math.round( ( this.map.getCenter().lng - point.lon ) / 360 ) ];
  },

  // Everything the person's zones cover, with the sky around them: closer in,
  // an aircraft three minutes away would be off the map.
  fit() {
    const bounds = L.latLngBounds( [] );
    if ( this.visiting ) {
      this.showView( SharedMap.map.view );
      return;
    }
    // The zone in the form is in a layer of its own, with the dots to drag.
    [ this.zoneLayer , Zones.layer ].forEach( ( layers ) => layers.eachLayer( ( layer ) => { if ( layer.getBounds ) bounds.extend( layer.getBounds() ); } ) );
    if ( this.hereMarker ) bounds.extend( this.hereMarker.getLatLng() );
    if ( bounds.isValid() ) this.map.fitBounds( bounds.pad( 1.5 ) , { maxZoom: 11 } );
  },

  // zones are rows from GET /api/zones, position the person's or null. A zone
  // around one device has its own.
  drawZones( zones , position ) {
    this.zoneLayer.clearLayers();
    zones.forEach( ( zone ) => {
      const layer = this.shapeOf( zone , position );
      if ( layer ) layer.bindTooltip( zone.name ).addTo( this.zoneLayer );
    } );
    this.zones = zones;
    this.drawHearable( true );
  },

  // The airports that the open map's plane alerts are about.
  drawAirports() {
    if ( !this.airportLayer ) return;
    const map = this.visiting ? null : Maps.now();
    const airports = this.visiting ? SharedMap.map.airports : PlaneAlerts.rows.filter( ( alert ) => map && alert.airport && map.plane_alert_ids.includes( alert.id ) ).map( ( alert ) => alert.airport );
    this.airportLayer.clearLayers();
    airports.forEach( ( airport ) => {
      const icon = L.divIcon( { className: "airport-mark" , iconSize: null , html: Dom.el( "span" , { text: airport.code } ) } );
      L.marker( [ airport.lat , airport.lon ] , { icon , alt: airport.name , keyboard: false } ).bindTooltip( airport.name ).addTo( this.airportLayer );
    } );
  },

  // The answer about the aircraft: a visitor's, or the person's own with only
  // what is about the zones on the map that is open.
  async ask() {
    if ( this.visiting ) return SharedMap.aircraft();
    const map = Maps.now();
    const question = Object.assign( this.box() , { view: this.viewID } , map ? { map_id: map.id } : {} );
    const payload = await Api.request( "/api/aircraft" + Api.query( question ) );
    const here = Maps.now();
    if ( here ) {
      payload.aircraft.forEach( ( aircraft ) => [ "passes" , "skips" , "crossings" ].forEach( ( part ) => {
        aircraft[ part ] = aircraft[ part ].filter( ( each ) => here.zone_ids.includes( each.zone_id ) );
      } ) );
    }
    return payload;
  },

  shapeOf( zone , position ) {
    const on = Zones.isOn( zone );
    const style = { color: on ? "#1f5fd6" : "#6c7f80" , weight: 2 , fillOpacity: 0.12 , dashArray: on ? null : "4 4" };
    if ( zone.shape === "polygon" ) return L.polygon( zone.points.map( ( point ) => [ point.lat , point.lon ] ) , style );
    const center = zone.shape !== "follow" ? zone.center : zone.device_id ? zone.position : position;
    if ( !center ) return null;
    return L.circle( [ center.lat , center.lon ] , Object.assign( { radius: zone.radius_m } , style ) );
  },

  // While this device is followed it knows better where it is than the server,
  // which is told less often.
  showHere( known ) {
    const point = Follow.last ? { lat: Follow.last.latitude , lon: Follow.last.longitude } : known;
    if ( point && this.hereMarker ) {
      this.hereMarker.setLatLng( [ point.lat , point.lon ] );
      return;
    }
    if ( this.hereMarker ) this.hereMarker.remove();
    this.hereMarker = null;
    if ( !point ) return;
    this.hereMarker = L.marker( [ point.lat , point.lon ] , {
      icon: L.divIcon( { className: "here-dot" , iconSize: [ 18 , 18 ] } ),
      interactive: false,
      keyboard: false,
    } ).addTo( this.map );
  },

  // Asks now, and again every few seconds for as long as anyone is looking.
  async poll() {
    window.clearTimeout( this.timer );
    if ( !this.showing() || !this.fitted ) return;
    if ( this.asking ) {
      this.moved = true;
      return;
    }
    this.asking = true;
    this.moved = false;
    this.askedAt = Date.now();
    let wait = this.everyMs;
    try {
      const payload = await this.ask();
      this.looked = payload.looking ? this.looked + 1 : 0;
      if ( payload.looking && this.looked <= this.lookingMost ) wait = this.lookingMs;
      this.draw( payload );
    } catch ( error ) {
      // It is no longer shared: nothing more is asked.
      if ( this.visiting && error.status === 404 ) {
        this.fitted = false;
        SharedMap.gone( error );
      }
      Dom.text( Dom.get( "map-status" ) , error.message );
    } finally {
      this.asking = false;
    }
    if ( this.moved ) wait = this.leastMs;
    this.timer = window.setTimeout( () => this.poll() , wait );
  },

  draw( payload ) {
    const seen = {};
    this.payload = payload;
    // Clearing closes the open tooltip, which would forget which it was.
    const open = this.openMark;
    this.pathLayer.clearLayers();
    this.openMark = open;
    // The ones that matter most go last, so they lie over the others.
    const order = [ "none" , "reach" , "alert" ];
    const rank = ( aircraft ) => order.indexOf( this.reachOf( aircraft ) );
    payload.aircraft.slice().sort( ( a , b ) => rank( a ) - rank( b ) ).forEach( ( aircraft ) => {
      seen[ aircraft.hex ] = true;
      this.drawAircraft( aircraft );
    } );
    const bounds = this.map.getBounds();
    Object.keys( this.markers ).forEach( ( hex ) => {
      if ( seen[ hex ] ) return;
      // The opened one stays while the map is scrolled back along its trail.
      const marker = this.markers[ hex ];
      if ( marker.isPopupOpen() && !bounds.contains( marker.getLatLng() ) ) return;
      this.markers[ hex ].remove();
      delete this.markers[ hex ];
    } );
    this.drawComing( payload.aircraft );
    this.drawStatus( payload );
    this.openLinked();
    this.drawHearable();
  },

  drawStatus( payload ) {
    // One on its way to a zone is in the answer wherever it is.
    const count = payload.aircraft.filter( ( aircraft ) => MapTurn.sees( this.at( aircraft ) ) ).length;
    let key = "map.status_count";
    if ( !payload.working ) key = "map.status_down";
    else if ( payload.looking ) key = count > 0 ? "map.status_more" : "map.status_looking";
    else if ( !payload.complete ) key = "map.status_wide";
    Dom.text( Dom.get( "map-status" ) , I18n.get( key ).replace( "{count}" , String( count ) ) );

    const credits = Dom.get( "map-credits" );
    const nodes = [];
    payload.credits.forEach( ( credit , index ) => {
      nodes.push( document.createTextNode( index === 0 ? I18n.get( "map.credits" ) + " " : ", " ) );
      nodes.push( Dom.el( "a" , { text: credit.name , attrs: { href: credit.website , target: "_blank" , rel: "noopener" } } ) );
      if ( credit.license ) nodes.push( document.createTextNode( " (" + credit.license + ")" ) );
    } );
    Dom.swap( credits , ...nodes );
  },

  // "alert" when it is on its way to a zone and alerts, "reach" when its path
  // only crosses a zone or comes near the person, else "none".
  reachOf( aircraft ) {
    if ( aircraft.passes.length > 0 ) return "alert";
    return aircraft.crossings.length > 0 || aircraft.nearest ? "reach" : "none";
  },

  drawAircraft( aircraft ) {
    const coming = aircraft.passes.length > 0;
    const at = this.at( aircraft );
    let marker = this.markers[ aircraft.hex ];
    if ( !marker ) {
      marker = L.marker( at , { icon: this.icon( aircraft.icon ) , alt: aircraft.name , title: aircraft.name } );
      this.addPopup( marker );
      marker.addTo( this.map );
      this.markers[ aircraft.hex ] = marker;
    }
    // Another source can know a type the first one did not.
    if ( marker.aircraft && marker.aircraft.icon !== aircraft.icon ) marker.setIcon( this.icon( aircraft.icon ) );
    marker.aircraft = aircraft;
    this.keepSkips( aircraft );
    marker.setLatLng( at );
    marker.setZIndexOffset( coming ? 1000 : 0 );
    const element = marker.getElement();
    element.classList.toggle( "is-coming" , coming );
    // One that a plane alert on this map is for.
    element.classList.toggle( "is-chosen" , aircraft.plane_alert_ids.length > 0 );
    const presidential = aircraft.icon === "air_force_one";
    element.classList.toggle( "is-presidential" , presidential && !coming );
    element.classList.toggle( "is-military" , aircraft.military && !presidential && !coming );
    if ( !AircraftIcons.of( aircraft.icon ).fixed ) element.querySelector( "svg" ).style.transform = "rotate(" + aircraft.track_deg + "deg)";
    if ( marker.isPopupOpen() ) {
      this.fillPopup( marker );
      this.follow( marker );
      this.drawTrail( marker );
      this.askFlight( marker );
    }
    const reach = this.reachOf( aircraft );
    if ( reach !== "none" || this.allPaths ) this.drawPath( aircraft , this.pathStyles[ reach ] );
  },

  drawPath( aircraft , { edge , ...style } ) {
    if ( aircraft.path.length === 0 ) return;
    const line = aircraft.path.map( ( point ) => this.at( point ) );
    if ( edge ) L.polyline( line , { interactive: false , color: "#ffffff" , weight: edge , opacity: 0.85 } ).addTo( this.pathLayer );
    L.polyline( line , Object.assign( { interactive: false } , style ) ).addTo( this.pathLayer );
    const color = style.color;
    aircraft.crossings.forEach( ( crossing , index ) => {
      const why = aircraft.skips.filter( ( skip ) => skip.zone_id === crossing.zone_id ).map( ( skip ) => I18n.get( "map.no_alert_line" ).replace( "{why}" , () => this.skipText( skip ) ) );
      this.drawMark( aircraft.hex + "-" + index , crossing , [ aircraft.name , this.crossingLine( crossing ) , ...why ] , { radius: 5 , color , weight: 2 , fillColor: crossing.entering ? color : "#ffffff" , fillOpacity: 1 } );
    } );
    if ( aircraft.nearest ) this.drawMark( aircraft.hex + "-nearest" , aircraft.nearest , [ aircraft.name , this.nearestLine( aircraft.nearest ) ] , { radius: 7 , color: "#1f5fd6" , weight: 2 , fillOpacity: 0 } );
  },

  // Notes where an opened aircraft is now, to lengthen its trail until the
  // server is asked for it again.
  follow( marker ) {
    const entry = this.flights[ this.flightKey( marker.aircraft ) ];
    if ( entry ) entry.since.push( { lat: marker.aircraft.lat , lon: marker.aircraft.lon } );
  },

  drawTrail( marker ) {
    this.trailLayer.clearLayers();
    const entry = this.flights[ this.flightKey( marker.aircraft ) ];
    if ( !entry || !entry.flight || entry.flight.trail.length === 0 ) return;
    // From the aircraft backward, each place on the side of the 180th meridian
    // that is nearer the one after it.
    const here = marker.getLatLng();
    const line = [ [ here.lat , here.lng ] ];
    entry.flight.trail.concat( entry.since ).reverse().forEach( ( point ) => {
      const after = line[ line.length - 1 ][ 1 ];
      line.push( [ point.lat , point.lon + 360 * Math.round( ( after - point.lon ) / 360 ) ] );
    } );
    const { edge , ...style } = this.trailStyle;
    L.polyline( line , { interactive: false , color: "#ffffff" , weight: edge , opacity: 0.85 } ).addTo( this.trailLayer );
    L.polyline( line , Object.assign( { interactive: false } , style ) ).addTo( this.trailLayer );
  },

  drawMark( key , point , lines , style ) {
    const mark = L.circleMarker( this.at( point ) , style );
    mark.bindTooltip( Dom.el( "div" , { children: lines.map( ( line , index ) => Dom.el( "div" , { class: index === 0 ? "fw-semibold" : "" , text: line } ) ) } ) , { direction: "top" , offset: [ 0 , -8 ] } );
    mark.addTo( this.pathLayer );
    if ( this.openMark === key ) mark.openTooltip();
    mark.on( "tooltipopen" , () => { this.openMark = key; } );
    mark.on( "tooltipclose" , () => { if ( this.openMark === key ) this.openMark = ""; } );
  },

  // Why each zone an aircraft crossed did not alert, kept for a while after it
  // has left the zone: by hex, then zone.
  skipped: {},
  skippedMs: 15 * 60000,

  keepSkips( aircraft ) {
    const now = Date.now();
    const kept = this.skipped[ aircraft.hex ] || {};
    aircraft.passes.forEach( ( pass ) => { delete kept[ pass.zone_id ]; } );
    // One that is turning or still far off may alert yet.
    aircraft.skips.forEach( ( skip ) => {
      if ( skip.reason === "turning" || skip.reason === "later" ) delete kept[ skip.zone_id ];
      else kept[ skip.zone_id ] = { skip , at: now };
    } );
    Object.keys( kept ).forEach( ( id ) => { if ( now - kept[ id ].at > this.skippedMs ) delete kept[ id ]; } );
    if ( Object.keys( kept ).length > 0 ) this.skipped[ aircraft.hex ] = kept;
    else delete this.skipped[ aircraft.hex ];
  },

  // Those it crosses now, then those it has crossed.
  skipsOf( aircraft ) {
    const current = aircraft.skips.map( ( skip ) => skip.zone_id );
    const before = Object.values( this.skipped[ aircraft.hex ] || {} ).map( ( each ) => each.skip );
    return aircraft.skips.concat( before.filter( ( skip ) => !current.includes( skip.zone_id ) ) );
  },

  skipText( skip ) {
    return I18n.get( "map.skip_" + skip.reason )
      .replace( "{db}" , String( skip.loudest_db ) )
      .replace( "{least}" , String( Math.round( skip.heard_above_db * 10 ) / 10 ) )
      .replace( "{altitude}" , Units.height( skip.altitude_ft ) )
      .replace( "{limit}" , Units.height( skip.max_altitude_ft ) )
      .replace( "{minutes}" , String( skip.lead_minutes ) );
  },

  crossingLine( crossing ) {
    return I18n.get( crossing.entering ? "map.crossing_in" : "map.crossing_out" )
      .replace( "{zone}" , () => crossing.zone_name )
      .replace( "{when}" , this.when( crossing.in_seconds ) )
      .replace( "{altitude}" , Units.height( crossing.altitude_ft ) );
  },

  nearestLine( nearest ) {
    return I18n.get( "map.nearest" )
      .replace( "{when}" , this.when( nearest.in_seconds ) )
      .replace( "{distance}" , Units.distance( nearest.distance_m ) )
      .replace( "{altitude}" , Units.height( nearest.altitude_ft ) );
  },

  icon( name ) {
    const holder = document.createElement( "div" );
    holder.appendChild( AircraftIcons.svg( name ) );
    const size = Math.round( AircraftIcons.pixels * AircraftIcons.of( name ).scale );
    return L.divIcon( { className: "aircraft-icon" + ( AircraftIcons.of( name ).fixed ? " is-fixed" : "" ) , iconSize: [ size , size ] , html: holder } );
  },

  // The card changes every few seconds and the links never do, so the links
  // are made once: one being clicked must not be replaced under the pointer.
  addPopup( marker ) {
    const card = Dom.el( "div" , { class: "flight-card" } );
    const links = Dom.el( "div" , { class: "flight-links" } );
    const alert = Dom.el( "details" , { class: "flight-alert" , attrs: { "data-write": "" } } );
    marker.popupCard = card;
    const content = Dom.el( "div" , { children: [ card , alert , links ] } );
    marker.bindPopup( content , {
      className: "flight-popup",
      minWidth: 272,
      maxWidth: 272,
      // Clear of the zoom buttons.
      autoPanPaddingTopLeft: [ 48 , 8 ],
      autoPanPaddingBottomRight: [ 2 , 8 ],
    } );
    // Unfolded it is taller, so it is moved into sight. That puts it in the page
    // again, which loses the focus.
    alert.addEventListener( "toggle" , () => {
      if ( !alert.open || !marker.isPopupOpen() || this.sheetMarker === marker ) return;
      const popup = marker.getPopup();
      popup.options.autoPan = true;
      popup.update();
      popup.options.autoPan = false;
      alert.querySelector( "summary" ).focus( { preventScroll: true } );
    } );
    marker.on( "popupopen" , () => {
      if ( this.small.matches ) this.openSheet( marker , content );
      else if ( marker.getPopup().getContent() !== content ) marker.setPopupContent( content );
      links.replaceChildren( ...this.links( marker.aircraft ) );
      alert.open = false;
      alert.replaceChildren( ...this.alertChoices( marker.aircraft ) );
      marker.popupHeight = 0;
      // On a map too short for all of it, it scrolls.
      marker.getPopup().options.maxHeight = Math.max( 160 , Dom.get( "map-sight" ).clientHeight - 80 );
      this.fillPopup( marker );
      this.drawTrail( marker );
      this.askFlight( marker );
      this.drawHearable();
      if ( this.sheetMarker === marker ) this.clearOfSheet( marker );
      // Moved into sight as it opens, and then not again: the map would jump
      // back each time someone scrolled away from it.
      marker.getPopup().options.autoPan = false;
    } );
    marker.on( "popupclose" , () => {
      if ( this.sheetMarker === marker ) this.closeSheet();
      marker.getPopup().options.autoPan = true;
      this.trailLayer.clearLayers();
      // Once it counts as closed, or another has opened in its place.
      window.setTimeout( () => this.drawHearable() );
    } );
  },

  // ---- the card on a phone

  // A popup there would cover the map, and its close button could leave the
  // screen with it. So what it holds goes in a card along the bottom of the
  // map, short until someone asks for more. Leaflet's popup still opens, empty
  // and out of sight (style.css): it says which aircraft is open, and a tap on
  // the map closes it.
  small: window.matchMedia( "(max-width: 575.98px), (max-height: 499.98px)" ),
  sheetMarker: null,

  initSheet() {
    Dom.get( "flight-sheet-close" ).addEventListener( "click" , () => this.map.closePopup() );
    Dom.get( "flight-sheet-more" ).addEventListener( "click" , () => this.unfoldSheet( !Dom.get( "flight-sheet" ).classList.contains( "is-open" ) ) );
    // Turning a phone on its side can change which of the two it needs.
    this.small.addEventListener( "change" , () => this.map.closePopup() );
  },

  unfoldSheet( open ) {
    const button = Dom.get( "flight-sheet-more" );
    const label = I18n.get( open ? "map.sheet_less" : "map.sheet_more" );
    Dom.get( "flight-sheet" ).classList.toggle( "is-open" , open );
    button.setAttribute( "aria-expanded" , String( open ) );
    button.setAttribute( "aria-label" , label );
    button.title = label;
    button.querySelector( ".bi" ).className = "bi " + ( open ? "bi-chevron-down" : "bi-chevron-up" );
    Dom.get( "flight-sheet-body" ).scrollTop = 0;
  },

  openSheet( marker , content ) {
    this.sheetMarker = marker;
    marker.getPopup().options.autoPan = false;
    marker.setPopupContent( Dom.el( "div" ) );
    Dom.get( "flight-sheet-body" ).replaceChildren( content );
    this.unfoldSheet( false );
    Dom.show( Dom.get( "flight-sheet" ) , true );
  },

  closeSheet() {
    this.sheetMarker = null;
    Dom.show( Dom.get( "flight-sheet" ) , false );
    Dom.get( "flight-sheet-body" ).replaceChildren();
  },

  // Moves the map when the aircraft is out of sight or under the card.
  clearOfSheet( marker ) {
    // Measured where the map is, not where it was going.
    if ( this.map._panAnim ) this.map._panAnim.stop();
    const sight = Dom.get( "map-sight" );
    const [ side , bottom ] = [ sight.clientWidth / 2 , sight.clientHeight / 2 ];
    const away = this.map.latLngToContainerPoint( marker.getLatLng() ).subtract( this.map.getSize().divideBy( 2 ) );
    const spot = MapTurn.toScreen( away.x , away.y );
    const edge = 40;
    const within = ( value , least , most ) => Math.max( least , Math.min( most , value ) );
    const x = spot.x - within( spot.x , edge - side , side - edge );
    const y = spot.y - within( spot.y , edge - bottom , Math.max( edge - bottom , bottom - Dom.get( "flight-sheet" ).offsetHeight - edge ) );
    if ( x || y ) this.map.panBy( MapTurn.toMap( x , y ) );
  },

  fillPopup( marker ) {
    marker.popupCard.replaceChildren( ...this.popupParts( marker.aircraft ) );
    if ( this.sheetMarker === marker ) return;
    // Only a popup that grew or shrank has to be placed again.
    const height = marker.popupCard.offsetHeight;
    if ( marker.popupHeight !== height ) marker.getPopup().update();
    marker.popupHeight = height;
  },

  flightKey( aircraft ) { return aircraft.hex + " " + aircraft.name; },

  // Asked for only while an aircraft is open, and again every minute.
  async askFlight( marker ) {
    if ( this.visiting ) return;
    const key = this.flightKey( marker.aircraft );
    const known = this.flights[ key ];
    if ( known && Date.now() - known.askedAt < this.flightEveryMs ) return;
    // Only those asked about lately are kept.
    Object.keys( this.flights ).forEach( ( each ) => {
      if ( Date.now() - this.flights[ each ].askedAt > 10 * this.flightEveryMs ) delete this.flights[ each ];
    } );
    const entry = { askedAt: Date.now() , flight: known ? known.flight : null , asking: true , since: known ? known.since : [] };
    this.flights[ key ] = entry;
    try {
      entry.flight = await Api.request( "/api/aircraft/" + encodeURIComponent( marker.aircraft.hex ) + "/flight" );
      entry.since = [];
    } catch ( error ) {
      // What was known before stays. The next minute asks again.
    }
    entry.asking = false;
    if ( !marker.isPopupOpen() || this.flightKey( marker.aircraft ) !== key ) return;
    this.drawTrail( marker );
    if ( this.sheetMarker === marker ) {
      this.fillPopup( marker );
      if ( !known ) this.clearOfSheet( marker );
      return;
    }
    // The first answer makes the popup taller, so it is moved into sight once
    // more.
    const popup = marker.getPopup();
    popup.options.autoPan = !known;
    this.fillPopup( marker );
    popup.options.autoPan = false;
  },

  // Where it is from and going to, and the times, each only when known.
  flightPart( aircraft ) {
    const entry = this.flights[ this.flightKey( aircraft ) ];
    const note = ( text ) => Dom.el( "div" , { class: "flight-note" , text } );
    if ( !entry || !entry.flight ) return note( I18n.get( entry && !entry.asking ? "map.flight_unknown" : "map.flight_looking" ) );
    const flight = entry.flight;
    const departed = flight.departed_at ? Date.parse( flight.departed_at ) : null;
    const lands = flight.lands_at ? Date.parse( flight.lands_at ) : null;
    const times = ( key , at , lengthKey , length ) => at === null ? [] : [
      I18n.get( key ).replace( "{time}" , this.clock( at ) ),
      I18n.get( lengthKey ).replace( "{length}" , this.length( length ) ),
    ];
    const left = times( flight.departed_estimated ? "map.departed_about" : "map.departed" , departed , "map.length_ago" , Date.now() - departed );
    const due = times( "map.lands" , lands , "map.length_ahead" , lands - Date.now() );
    // Not seen taking off: when and about where it was first heard.
    if ( flight.first_heard_at ) {
      const near = flight.first_heard_near;
      left.push( [
        I18n.get( "map.first_heard" ).replace( "{time}" , this.clock( Date.parse( flight.first_heard_at ) ) ),
        near ? I18n.get( "map.first_heard_near" ).replace( "{place}" , () => near.city || near.name ) : "",
      ].filter( Boolean ).join( " " ) );
    }
    if ( !flight.origin && !flight.destination ) {
      return note( [ I18n.get( "map.flight_unknown" ) , left.join( ", " ) , due.join( ", " ) ].filter( Boolean ).join( " · " ) );
    }
    // Often only one end is known, such as where a private plane took off.
    const end = ( airport , unknownKey , lines ) => Dom.el( "div" , { class: "flight-end" , children: [
      Dom.el( "div" , { class: "flight-code" , text: airport ? airport.code : "?" , attrs: airport ? {} : { "aria-hidden": "true" } } ),
      Dom.el( "div" , { class: "flight-city" , text: airport ? airport.city || airport.name : I18n.get( unknownKey ) } ),
    ].concat( lines.map( ( line ) => Dom.el( "div" , { class: "flight-time" , text: line } ) ) ) } );
    // How far along it is, by the clock. Without both times, only a line.
    const line = Dom.el( "div" , { class: "flight-line" , attrs: { "aria-hidden": "true" } } );
    if ( departed !== null && lands !== null && lands > departed ) {
      const done = Math.min( 1 , Math.max( 0 , ( Date.now() - departed ) / ( lands - departed ) ) );
      line.classList.add( "has-progress" );
      line.style.setProperty( "--flight-done" , ( done * 100 ).toFixed( 1 ) + "%" );
      line.appendChild( Dom.el( "span" ) );
    }
    return Dom.el( "div" , { class: "flight-route" , children: [ end( flight.origin , "map.origin_unknown" , left ) , line , end( flight.destination , "map.destination_unknown" , due ) ] } );
  },

  // A time of day where the person is, with the day when it is not today.
  clock( at ) {
    const when = new Date( at );
    const options = { hour: "numeric" , minute: "2-digit" };
    if ( when.toDateString() !== new Date().toDateString() ) options.weekday = "short";
    return when.toLocaleTimeString( [] , options );
  },

  length( milliseconds ) {
    const minutes = Math.max( 0 , Math.round( milliseconds / 60000 ) );
    if ( minutes < 60 ) return I18n.get( "map.length_minutes" ).replace( "{minutes}" , String( minutes ) );
    return I18n.get( "map.length_hours" ).replace( "{hours}" , String( Math.floor( minutes / 60 ) ) ).replace( "{minutes}" , String( minutes % 60 ) );
  },

  // Sets up an alert for this aircraft, or for others like it.
  alertChoices( aircraft ) {
    if ( this.visiting ) return [];
    return [ Dom.el( "summary" , { text: I18n.get( "plane_alerts.choose" ) } ) ].concat( PlaneAlerts.choicesFor( aircraft ).map( ( choice ) => Dom.el( "button" , {
      class: "btn btn-sm btn-outline-secondary",
      text: choice.text,
      attrs: { type: "button" },
      on: { click: () => PlaneAlerts.start( choice.filled ) },
    } ) ) );
  },

  // Where to read more about an aircraft.
  links( aircraft ) {
    const hex = encodeURIComponent( aircraft.hex );
    const places = [ [ "map.link_track" , "https://globe.adsb.fi/?icao=" + hex ] , [ "map.link_exchange" , "https://globe.adsbexchange.com/?icao=" + hex ] ];
    if ( aircraft.name.toLowerCase() !== aircraft.hex ) places.push( [ "map.link_flight" , "https://www.flightaware.com/live/flight/" + encodeURIComponent( aircraft.name ) ] );
    // A ~ marks an address that is not the aircraft's own.
    if ( !aircraft.hex.startsWith( "~" ) ) places.push( [ "map.link_photos" , "https://www.planespotters.net/hex/" + hex.toUpperCase() ] );
    // Browsers let nobody but the person open a tab behind this one, so the
    // link says how. There is no such key on a phone.
    const attrs = { target: "_blank" , rel: "noopener noreferrer" };
    if ( window.matchMedia( "(pointer: fine)" ).matches ) {
      const behind = I18n.get( /Mac/.test( navigator.platform ) ? "map.link_key_mac" : "map.link_key" );
      attrs.title = I18n.get( "map.link_behind" ).replace( "{key}" , behind );
    }
    return places.map( ( [ key , href ] ) => Dom.el( "a" , { text: I18n.get( key ) , attrs: Object.assign( { href } , attrs ) } ) );
  },

  // What an open aircraft's popup shows: what it is, the zones it is on its
  // way to, its flight, how high and fast, and where its path leads.
  popupParts( aircraft ) {
    const div = ( name , children ) => Dom.el( "div" , { class: name , children } );
    const text = ( name , value ) => Dom.el( "div" , { class: name , text: value } );
    const row = ( name , label , values ) => div( name , [ text( "flight-label" , label ) , text( "flight-value" , values.join( " · " ) ) ] );

    const kinds = [
      aircraft.icon === "unknown" ? "" : AircraftIcons.label( aircraft.icon ),
      aircraft.military ? I18n.get( "map.military" ) : "",
    ].filter( Boolean ).join( " · " );
    const model = [ aircraft.description || aircraft.type , aircraft.registration ].filter( Boolean ).join( " · " );
    const badge = div( "flight-badge" , [ AircraftIcons.svg( aircraft.icon ) ] );
    badge.classList.toggle( "is-coming" , aircraft.passes.length > 0 );
    const title = [ text( "flight-name" , aircraft.name ) ];
    if ( model ) title.push( text( "flight-model" , model ) );
    if ( kinds ) title.push( text( "flight-model flight-kinds" , kinds ) );
    const altitude = aircraft.on_ground ? I18n.get( "map.on_ground" ) : aircraft.altitude_ft === null ? I18n.get( "map.altitude_unknown" ) : Units.height( aircraft.altitude_ft );
    const speed = I18n.get( "map.popup_knots" ).replace( "{knots}" , String( Math.round( aircraft.speed_kt ) ) );
    // In place of the stats while the card on a phone is folded.
    title.push( text( "flight-brief" , altitude + " · " + speed ) );
    const parts = [ div( "flight-head" , [ badge , div( "flight-title" , title ) ] ) ];

    aircraft.passes.forEach( ( pass ) => parts.push( row( "flight-impact" ,
      I18n.get( "map.impact" ).replace( "{zone}" , () => pass.zone_name ) , [ this.when( pass.pass_in_seconds ) ] ) ) );
    this.skipsOf( aircraft ).forEach( ( skip ) => parts.push( div( "flight-skip" , [
      text( "flight-label" , I18n.get( "map.no_alert" ).replace( "{zone}" , () => skip.zone_name ) ),
      text( "" , this.skipText( skip ) ),
    ] ) ) );
    if ( !this.visiting ) parts.push( this.flightPart( aircraft ) );

    parts.push( div( "flight-stats" , [
      row( "" , I18n.get( "map.popup_altitude" ) , [ altitude ] ),
      row( "" , I18n.get( "map.popup_speed" ) , [ speed ] ),
      row( "" , I18n.get( "map.popup_position" ) , [ I18n.get( "map.popup_age" ).replace( "{count}" , String( aircraft.age_seconds ) ) ] ),
    ] ) );

    const ahead = aircraft.crossings.map( ( crossing ) => row( "flight-step" ,
      I18n.get( crossing.entering ? "map.popup_enters" : "map.popup_leaves" ).replace( "{zone}" , () => crossing.zone_name ),
      [ this.when( crossing.in_seconds ) , Units.height( crossing.altitude_ft ) ] ) );
    if ( aircraft.nearest ) {
      ahead.push( row( "flight-step" , I18n.get( "map.popup_nearest" ) ,
        [ this.when( aircraft.nearest.in_seconds ) , Units.distance( aircraft.nearest.distance_m ) , Units.height( aircraft.nearest.altitude_ft ) ] ) );
    }
    if ( ahead.length > 0 ) parts.push( div( "flight-ahead" , ahead ) );
    return parts;
  },

  when( seconds ) {
    if ( seconds < 10 ) return I18n.get( "map.when_now" );
    if ( seconds < 90 ) return I18n.get( "map.when_seconds" ).replace( "{count}" , String( Math.round( seconds / 10 ) * 10 ) );
    return I18n.get( "map.when_minutes" ).replace( "{count}" , String( Math.round( seconds / 60 ) ) );
  },

  drawComing( list ) {
    const passes = [];
    list.forEach( ( aircraft ) => aircraft.passes.forEach( ( pass ) => passes.push( { aircraft , pass } ) ) );
    passes.sort( ( a , b ) => a.pass.pass_in_seconds - b.pass.pass_in_seconds );
    Dom.show( Dom.get( "coming-empty" ) , passes.length === 0 );
    Dom.swap( Dom.get( "coming-list" ) , ...passes.map( ( { aircraft , pass } ) => {
      const where = pass.overhead ? I18n.get( "map.over" ) : I18n.get( "map.aside" ).replace( "{distance}" , Units.distance( pass.distance_m ) );
      const line = I18n.get( "map.coming_line" )
        .replace( "{zone}" , () => pass.zone_name )
        .replace( "{when}" , this.when( pass.pass_in_seconds ) )
        .replace( "{where}" , where )
        .replace( "{altitude}" , Units.height( pass.altitude_ft ) );
      const name = Dom.el( "button" , {
        class: "btn btn-link p-0 fw-semibold text-start text-wrap flex-shrink-1",
        text: [ aircraft.name , aircraft.description || aircraft.type ].filter( Boolean ).join( " · " ),
        attrs: { type: "button" },
        on: { click: () => this.focus( aircraft.hex ) },
      } );
      const head = Dom.el( "div" , { class: "d-flex flex-wrap align-items-center gap-2" , children: [ AircraftIcons.svg( aircraft.icon ) , name ] } );
      if ( aircraft.military ) head.appendChild( Dom.badge( I18n.get( "map.military" ) , "dark" ) );
      return Dom.el( "li" , { attrs: { "data-key": aircraft.hex + pass.zone_id } , children: [ head , Dom.el( "div" , { class: "small" , text: line } ) ] } );
    } ) );
  },

  focus( hex ) {
    const marker = this.markers[ hex ];
    if ( !marker ) return;
    Dom.reveal( Dom.get( "map-sight" ) );
    this.map.panTo( marker.getLatLng() );
    marker.openPopup();
  },
};
