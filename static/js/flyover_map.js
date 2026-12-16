// The Map screen: the map itself, the aircraft on it and the On the way list.
// The zones beside it are zones.js, and following a phone is follow.js.
//
// Aircraft are asked for every few seconds, only while this screen is showing
// and the tab is in front. Positions move all the time, so there is nothing
// for the server to nudge about (changes.js).
const FlyoverMap = {
  everyMs: 5000,
  map: null,
  zoneLayer: null,
  pathLayer: null,
  markers: {},
  timer: null,
  asking: false,
  hereMarker: null,
  // Paths for every aircraft, or only for those on their way to a zone.
  allPaths: true,
  pathsKey: "map-all-paths",
  // The last answer, to draw again when that changes.
  payload: null,
  // The mark whose tooltip is open: marks are made again with each answer.
  openMark: "",

  async init( me ) {
    Dom.show( Dom.get( "map-panel" ) , true );
    // The first screen for anyone who has it.
    Nav.fallback = "map";
    this.map = L.map( "flyover-map" , { worldCopyJump: true , maxZoom: 18 , minZoom: 3 } ).setView( [ 39.5 , -98.35 ] , 4 );
    this.map.attributionControl.setPrefix( false );
    // crossOrigin: this page only takes a picture from another site when it is
    // asked for that way (Cross-Origin-Embedder-Policy). referrerPolicy:
    // OpenStreetMap refuses tiles to a page that does not say where it is.
    L.tileLayer( "https://tile.openstreetmap.org/{z}/{x}/{y}.png" , {
      maxZoom: 19,
      crossOrigin: "anonymous",
      referrerPolicy: "strict-origin-when-cross-origin",
      attribution: "&copy; <a href=\"https://www.openstreetmap.org/copyright\" target=\"_blank\" rel=\"noopener\">OpenStreetMap</a>",
    } ).addTo( this.map );
    this.zoneLayer = L.layerGroup().addTo( this.map );
    this.pathLayer = L.layerGroup().addTo( this.map );
    Dom.get( "map-fit" ).addEventListener( "click" , () => this.fit() );
    this.allPaths = window.localStorage.getItem( this.pathsKey ) !== "off";
    this.paintPaths();
    Dom.get( "map-paths" ).addEventListener( "click" , () => {
      this.allPaths = !this.allPaths;
      window.localStorage.setItem( this.pathsKey , this.allPaths ? "on" : "off" );
      this.paintPaths();
      if ( this.payload ) this.draw( this.payload );
    } );

    // Leaflet measures its box once, and a hidden screen has no size.
    window.addEventListener( "nav" , ( event ) => {
      if ( event.detail.screen === "map" ) this.opened();
    } );
    document.addEventListener( "visibilitychange" , () => this.poll() );
    await Zones.init( me );
    Follow.init( me );
  },

  paintPaths() {
    const button = Dom.get( "map-paths" );
    button.setAttribute( "aria-pressed" , String( this.allPaths ) );
    button.classList.toggle( "active" , this.allPaths );
  },

  showing() {
    return Dom.get( "map-panel" ).classList.contains( "view-active" ) && !document.hidden;
  },

  opened() {
    this.map.invalidateSize();
    if ( !this.fitted ) {
      this.fitted = true;
      this.fit();
    }
    this.poll();
  },

  // Everything the person's zones cover, with the sky around them: closer in,
  // an aircraft three minutes away would be off the map.
  fit() {
    const bounds = L.latLngBounds( [] );
    this.zoneLayer.eachLayer( ( layer ) => bounds.extend( layer.getBounds() ) );
    if ( this.hereMarker ) bounds.extend( this.hereMarker.getLatLng() );
    if ( bounds.isValid() ) this.map.fitBounds( bounds.pad( 1.5 ) , { maxZoom: 11 } );
  },

  // zones are rows from GET /api/zones, position theirs or null.
  drawZones( zones , position ) {
    this.zoneLayer.clearLayers();
    zones.forEach( ( zone ) => {
      const layer = this.shapeOf( zone , position );
      if ( layer ) layer.bindTooltip( zone.name ).addTo( this.zoneLayer );
    } );
  },

  shapeOf( zone , position ) {
    const style = { color: zone.enabled ? "#1f5fd6" : "#6c7f80" , weight: 2 , fillOpacity: 0.12 , dashArray: zone.enabled ? null : "4 4" };
    if ( zone.shape === "polygon" ) return L.polygon( zone.points.map( ( point ) => [ point.lat , point.lon ] ) , style );
    const center = zone.shape === "follow" ? position : zone.center;
    if ( !center ) return null;
    return L.circle( [ center.lat , center.lon ] , Object.assign( { radius: zone.radius_m } , style ) );
  },

  showHere( point ) {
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
    if ( !this.showing() || this.asking ) return;
    this.asking = true;
    try {
      this.draw( await Api.request( "/api/aircraft" ) );
    } catch ( error ) {
      Dom.text( Dom.get( "map-status" ) , error.message );
    } finally {
      this.asking = false;
    }
    this.timer = window.setTimeout( () => this.poll() , this.everyMs );
  },

  draw( payload ) {
    const seen = {};
    this.payload = payload;
    // Clearing closes the open tooltip, which would forget which it was.
    const open = this.openMark;
    this.pathLayer.clearLayers();
    this.openMark = open;
    payload.aircraft.forEach( ( aircraft ) => {
      seen[ aircraft.hex ] = true;
      this.drawAircraft( aircraft );
    } );
    Object.keys( this.markers ).forEach( ( hex ) => {
      if ( seen[ hex ] ) return;
      this.markers[ hex ].remove();
      delete this.markers[ hex ];
    } );
    this.drawComing( payload.aircraft );
    this.drawStatus( payload );
  },

  drawStatus( payload ) {
    let key = "map.status_count";
    // Following a person shows what is around them, whatever their zones.
    if ( Zones.position ) key = payload.working ? key : "map.status_down";
    else if ( Zones.rows.length === 0 ) key = "map.status_none";
    else if ( !Zones.rows.some( ( zone ) => zone.enabled ) ) key = "map.status_paused";
    else if ( !payload.working ) key = "map.status_down";
    Dom.text( Dom.get( "map-status" ) , I18n.get( key ).replace( "{count}" , String( payload.aircraft.length ) ) );

    const credits = Dom.get( "map-credits" );
    const nodes = [];
    payload.credits.forEach( ( credit , index ) => {
      nodes.push( document.createTextNode( index === 0 ? I18n.get( "map.credits" ) + " " : ", " ) );
      nodes.push( Dom.el( "a" , { text: credit.name , attrs: { href: credit.website , target: "_blank" , rel: "noopener" } } ) );
      if ( credit.license ) nodes.push( document.createTextNode( " (" + credit.license + ")" ) );
    } );
    Dom.swap( credits , ...nodes );
  },

  drawAircraft( aircraft ) {
    const coming = aircraft.passes.length > 0;
    const at = [ aircraft.lat , aircraft.lon ];
    let marker = this.markers[ aircraft.hex ];
    if ( !marker ) {
      marker = L.marker( at , { icon: this.icon() , alt: aircraft.name , title: aircraft.name } );
      marker.bindPopup( () => this.popup( marker.aircraft ) );
      marker.addTo( this.map );
      this.markers[ aircraft.hex ] = marker;
    }
    marker.aircraft = aircraft;
    marker.setLatLng( at );
    marker.setZIndexOffset( coming ? 1000 : 0 );
    const element = marker.getElement();
    element.classList.toggle( "is-coming" , coming );
    element.classList.toggle( "is-military" , aircraft.military && !coming );
    element.querySelector( "svg" ).style.transform = "rotate(" + aircraft.track_deg + "deg)";
    if ( marker.isPopupOpen() ) marker.getPopup().update();
    if ( coming || this.allPaths ) this.drawPath( aircraft , coming );
  },

  drawPath( aircraft , coming ) {
    if ( aircraft.path.length === 0 ) return;
    const style = coming ? { color: "#c62828" , weight: 2 , dashArray: "6 6" } : { color: "#37474f" , weight: 2 , opacity: 0.6 };
    L.polyline( aircraft.path.map( ( point ) => [ point.lat , point.lon ] ) , Object.assign( { interactive: false } , style ) ).addTo( this.pathLayer );
    const color = coming ? "#c62828" : "#37474f";
    aircraft.crossings.forEach( ( crossing , index ) => {
      this.drawMark( aircraft.hex + "-" + index , crossing , [ aircraft.name , this.crossingLine( crossing ) ] , { radius: 5 , color , weight: 2 , fillColor: crossing.entering ? color : "#ffffff" , fillOpacity: 1 } );
    } );
    if ( aircraft.nearest ) this.drawMark( aircraft.hex + "-nearest" , aircraft.nearest , [ aircraft.name , this.nearestLine( aircraft.nearest ) ] , { radius: 7 , color: "#1f5fd6" , weight: 2 , fillOpacity: 0 } );
  },

  drawMark( key , point , lines , style ) {
    const mark = L.circleMarker( [ point.lat , point.lon ] , style );
    mark.bindTooltip( Dom.el( "div" , { children: lines.map( ( line ) => Dom.el( "div" , { text: line } ) ) } ) );
    mark.addTo( this.pathLayer );
    if ( this.openMark === key ) mark.openTooltip();
    mark.on( "tooltipopen" , () => { this.openMark = key; } );
    mark.on( "tooltipclose" , () => { if ( this.openMark === key ) this.openMark = ""; } );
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

  icon() {
    const space = "http://www.w3.org/2000/svg";
    const svg = document.createElementNS( space , "svg" );
    svg.setAttribute( "viewBox" , "0 0 24 24" );
    svg.setAttribute( "aria-hidden" , "true" );
    const path = document.createElementNS( space , "path" );
    path.setAttribute( "d" , "M12 2 L20 21 L12 16.5 L4 21 Z" );
    svg.appendChild( path );
    const holder = document.createElement( "div" );
    holder.appendChild( svg );
    return L.divIcon( { className: "aircraft-icon" , iconSize: [ 22 , 22 ] , html: holder } );
  },

  popup( aircraft ) {
    const lines = [
      [ aircraft.description || aircraft.type , aircraft.registration ].filter( Boolean ).join( " · " ),
      aircraft.military ? I18n.get( "map.military" ) : "",
      aircraft.on_ground ? I18n.get( "map.on_ground" ) : aircraft.altitude_ft === null ? I18n.get( "map.altitude_unknown" ) : Units.height( aircraft.altitude_ft ),
      I18n.get( "map.popup_speed" ).replace( "{knots}" , String( Math.round( aircraft.speed_kt ) ) ),
      I18n.get( "map.popup_age" ).replace( "{count}" , String( aircraft.age_seconds ) ),
    ].filter( Boolean ).concat( aircraft.crossings.map( ( crossing ) => this.crossingLine( crossing ) ) );
    if ( aircraft.nearest ) lines.push( this.nearestLine( aircraft.nearest ) );
    return Dom.el( "div" , { children: [ Dom.el( "strong" , { text: aircraft.name } ) ].concat( lines.map( ( line ) => Dom.el( "div" , { text: line } ) ) ) } );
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
      const head = Dom.el( "div" , { class: "d-flex flex-wrap align-items-center gap-2" , children: [ name ] } );
      if ( aircraft.military ) head.appendChild( Dom.badge( I18n.get( "map.military" ) , "dark" ) );
      return Dom.el( "li" , { attrs: { "data-key": aircraft.hex + pass.zone_id } , children: [ head , Dom.el( "div" , { class: "small" , text: line } ) ] } );
    } ) );
  },

  focus( hex ) {
    const marker = this.markers[ hex ];
    if ( !marker ) return;
    Dom.reveal( Dom.get( "flyover-map" ) );
    this.map.panTo( marker.getLatLng() );
    marker.openPopup();
  },
};
