// The person's zones: the Maps & zones screen with every map and zone, the
// chosen map's list beside the map, and the form with its drawing.
//
// A zone being made or changed is this.draft: the settings the API takes, plus
// id for one that exists. The map shows it in its own layer until it is saved.
const Zones = {
  rows: [],
  position: null,
  elevationLookup: false,
  draft: null,
  layer: null,
  // Set once the person types a ground height, so a lookup leaves it alone.
  elevationTyped: false,
  // The same for its name, which a place that was searched for fills in.
  nameTyped: false,
  // Which step of a new zone is showing: 1 where, 2 what, 3 who to tell. 0 is
  // a zone being changed, which has all three open.
  step: 0,
  steps: 3,

  async init() {
    this.layer = L.layerGroup().addTo( FlyoverMap.map );
    Dom.show( Dom.get( "zones-panel" ) , true );
    Dom.get( "zone-add" ).addEventListener( "click" , () => this.add() );
    Dom.get( "all-zones-add" ).addEventListener( "click" , () => {
      Nav.show( "map" );
      // One already being made is carried on with.
      if ( !this.draft ) this.add();
    } );
    Dom.get( "all-maps-new" ).addEventListener( "click" , () => {
      Nav.show( "map" );
      Maps.open( null );
    } );
    [ "circle" , "polygon" , "follow" ].forEach( ( shape ) => {
      Dom.get( "zone-shape-" + shape ).addEventListener( "click" , () => this.setShape( shape ) );
    } );
    Dom.onPress( Dom.get( "zone-use-location" ) , () => this.useLocation() );
    Dom.get( "zone-find-address" ).addEventListener( "click" , () => {
      Dom.reveal( Dom.get( "places" ) , "center" );
      Dom.get( "places-query" ).focus( { preventScroll: true } );
    } );
    Dom.get( "zone-back" ).addEventListener( "click" , () => this.showStep( this.step - 1 ) );
    Dom.get( "zone-next" ).addEventListener( "click" , () => this.next() );
    Dom.get( "zone-name" ).addEventListener( "input" , () => { this.nameTyped = true; } );
    Ways.init( "zone" );
    FlyoverMap.map.on( "click" , ( event ) => this.onMapClick( event.latlng ) );
    Dom.onSubmit( Dom.get( "zone-form" ) , ( event ) => this.onSave( event ) );
    Dom.get( "zone-cancel" ).addEventListener( "click" , () => this.close() );
    Dom.get( "zone-radius" ).addEventListener( "input" , () => this.resize( Units.farToMeters( Number( Dom.get( "zone-radius" ).value ) ) , "zone-size" ) );
    Dom.get( "zone-size" ).addEventListener( "input" , () => this.resize( this.sizeMeters( Number( Dom.get( "zone-size" ).value ) ) , "zone-radius" ) );
    [ "zone-size" , "zone-radius" ].forEach( ( id ) => Dom.get( id ).addEventListener( "change" , () => this.showDraft() ) );
    Dom.all( "[name=zone-mode]" ).forEach( ( input ) => input.addEventListener( "change" , () => this.paintForm() ) );
    Dom.get( "zone-sensitivity" ).addEventListener( "input" , () => this.paintForm() );
    Dom.get( "zone-lead" ).addEventListener( "input" , () => this.paintForm() );
    Dom.get( "zone-map" ).addEventListener( "change" , () => {
      // Any time is what a zone in no map has without choosing it.
      const when = Dom.get( "zone-when" );
      const chosen = when.options[ 0 ].value === "any" && when.value === "any" ? "" : when.value;
      this.fillWhen( chosen );
      this.paintForm();
    } );
    Dom.get( "zone-map-alerts" ).addEventListener( "change" , () => this.paintForm() );
    AlertTimes.init( "zone" );
    [ "zone-when" , "zone-watch-unit" ].forEach( ( id ) => Dom.get( id ).addEventListener( "change" , () => this.paintForm() ) );
    Dom.get( "zone-watch-length" ).addEventListener( "input" , () => this.paintForm() );
    Dom.get( "zone-quiet" ).addEventListener( "change" , () => this.paintForm() );
    Dom.get( "zone-elevation" ).addEventListener( "input" , () => { this.elevationTyped = true; } );
    // Back from setting up a way to notify: to the step that was left open.
    window.addEventListener( "nav" , ( event ) => {
      if ( event.detail.screen === "map" && this.draft ) this.showStep( this.step );
    } );
    [ "map" , "zones" ].forEach( ( screen ) => Changes.watch( "zones" , { screen , refresh: () => this.refresh() } ) );
    await this.refresh();
  },

  async refresh() {
    const listed = Follow.made();
    const [ payload , maps ] = await Promise.all( [ Api.request( "/api/zones" ) , Api.request( "/api/maps" ) ] );
    Maps.take( maps );
    this.rows = payload.zones;
    // The newest of the person's devices, unless this one knows where it is.
    this.position = Follow.sent || payload.position;
    this.elevationLookup = payload.elevation_lookup;
    Places.take( payload );
    this.paint();
    FlyoverMap.poll();
    if ( listed ) Follow.check();
  },

  paint() {
    Maps.paint();
    this.paintAll();
    this.paintLater();
    if ( SharedMap.map ) {
      FlyoverMap.drawZones( SharedMap.zones() , null );
      return;
    }
    const shown = this.rows.filter( ( zone ) => Maps.holds( zone ) );
    FlyoverMap.drawZones( shown.filter( ( zone ) => !this.draft || zone.id !== this.draft.id ) , this.position );
    FlyoverMap.showHere( this.position );
    // With no map chosen the list would be the Maps & zones screen again.
    const listed = Maps.current() ? shown : [];
    Dom.show( Dom.get( "zones-list" ) , listed.length > 0 );
    Dom.show( Dom.get( "zones-empty" ) , shown.length === 0 );
    Dom.swap( Dom.get( "zones-list" ) , ...listed.map( ( zone ) => this.row( zone ) ) );
    Dom.show( Dom.get( "zone-add" ) , !this.draft );
    Notifications.paintOffers();
  },

  watchTimer: 0,

  // A watch ends by itself, so the page says so then.
  paintLater() {
    window.clearTimeout( this.watchTimer );
    const ends = this.rows.concat( Maps.rows ).filter( ( row ) => Maps.watched( row ) ).map( ( row ) => new Date( row.watch_until ) - new Date() );
    if ( ends.length > 0 ) this.watchTimer = window.setTimeout( () => this.paint() , Math.min( ...ends ) + 500 );
  },

  // The Maps & zones screen: a card for each map, with or without zones, then
  // one for the zones in no map.
  paintAll() {
    const on = this.rows.filter( ( zone ) => zone.enabled ).length;
    const count = Maps.rows.length + this.rows.length === 0 ? I18n.get( "zones.empty" ) : I18n.get( "zones.count" );
    Dom.text( Dom.get( "all-zones-count" ) , count.replace( "{maps}" , String( Maps.rows.length ) ).replace( "{count}" , String( this.rows.length ) ).replace( "{on}" , String( on ) ) );
    const card = ( key , head , zones ) => Dom.el( "section" , { class: "card" , attrs: { "data-key": "zones-of-" + key } , children: [
      Dom.el( "div" , { class: "card-body" , children: [
        ...head,
        zones.length > 0 && Dom.el( "ul" , { class: "list-unstyled d-flex flex-column gap-3 mb-0" + ( key === "none" ? "" : " border-top mt-3 pt-3" ) , children: zones.map( ( zone ) => this.row( zone , true ) ) } ),
      ].filter( Boolean ) } ),
    ] } );
    const loose = this.rows.filter( ( zone ) => !Maps.find( zone.map_id ) );
    const heading = Maps.rows.length > 0 ? [ Dom.el( "h3" , { class: "card-title" , text: I18n.get( "zones.map_none" ) } ) ] : [];
    const cards = Maps.rows.map( ( map ) => {
      const zones = this.rows.filter( ( zone ) => zone.map_id === map.id );
      return card( map.id , Maps.cardHead( map , zones ) , zones );
    } );
    if ( loose.length > 0 ) cards.push( card( "none" , heading , loose ) );
    Dom.swap( Dom.get( "all-zones" ) , ...cards );
  },

  // Opens the Map screen with the zone on it: a chosen map hides the zones
  // that are not its own.
  goTo( zone ) {
    Nav.show( "map" );
    if ( !Maps.holds( zone ) ) Maps.choose( Maps.find( zone.map_id ) ? zone.map_id : "" );
  },

  // all is whether the row is on the Maps & zones screen, away from the map.
  row( zone , all = false ) {
    const name = Dom.el( "div" , { class: "d-flex flex-wrap align-items-center gap-2" , children: [ Dom.el( "span" , { class: "fw-semibold text-break" , text: zone.name } ) ] } );
    const map = Maps.find( zone.map_id );
    const watched = Maps.watched( zone );
    const started = watched || ( map !== null && Maps.watched( map ) );
    if ( !zone.enabled ) name.appendChild( Dom.badge( I18n.get( "zones.badge_off" ) , "secondary" ) );
    else if ( watched ) name.appendChild( Dom.badge( I18n.get( "zones.badge_watched" ).replace( "{time}" , () => Maps.untilText( zone.watch_until ) ) , "success" ) );
    else if ( !started && ( zone.alert_when === "started" || ( zone.alert_when === "" && map && !map.alerts ) ) ) name.appendChild( Dom.badge( I18n.get( "zones.badge_map_off" ) , "secondary" ) );
    if ( zone.enabled && zone.waiting ) name.appendChild( Dom.badge( I18n.get( "zones.badge_waiting" ) , "warning" ) );
    if ( zone.device_id && zone.device_id === Follow.device() ) name.appendChild( Dom.badge( I18n.get( "sessions.this_device" ) , "primary" ) );
    const details = [ I18n.get( "zones.summary" ).replace( "{mode}" , I18n.get( "zones.summary_" + zone.mode ) ).replace( "{count}" , String( zone.lead_minutes ) ) ];
    if ( zone.device_name && zone.device_name !== zone.name ) details.push( zone.device_name );
    if ( zone.alert_when === "times" ) details.push( AlertTimes.summary( zone.windows ) );
    details.push( Ways.summary( Maps.find( zone.map_id ) && zone.use_map_alerts ? Maps.find( zone.map_id ) : zone ) );
    const button = ( key , look , click ) => Dom.el( "button" , { class: "btn btn-sm " + look , text: I18n.get( key ) , attrs: { type: "button" } , on: { click } } );
    const goes = zone.enabled && !watched && ( zone.alert_when === "started" || zone.alert_when === "times" );
    const actions = Dom.rowActions( zone.name , [
      zone.enabled && watched && button( "zones.watch_stop" , "btn-outline-danger" , () => this.watch( zone.id , 0 ) ),
      goes && Dom.el( "button" , { class: "btn btn-sm btn-success" , text: I18n.get( "zones.watch_go" ).replace( "{length}" , () => Maps.lengthText( zone.watch_minutes ) ) , attrs: { type: "button" } , on: { click: () => this.watch( zone.id , zone.watch_minutes ) } } ),
      button( "zones.edit_button" , "btn-outline-secondary" , () => {
        if ( all ) this.goTo( zone );
        this.edit( zone );
      } ),
      button( zone.enabled ? "zones.turn_off" : "zones.turn_on" , "btn-outline-secondary" , () => this.toggle( zone ) ),
      button( "zones.delete_button" , "btn-outline-danger" , () => this.remove( zone ) ),
    ] , 3 );
    actions.setAttribute( "data-write" , "" );
    // Apart from the others, which someone who may only look does not get.
    const show = all && FlyoverMap.shapeOf( zone , this.position ) && button( "zones.show_button" , "btn-outline-secondary" , () => {
      this.goTo( zone );
      this.lookAt( zone );
      this.revealMap();
    } );
    return Dom.el( "li" , { attrs: { "data-key": "zone-" + zone.id } , children: [
      name,
      Dom.el( "div" , { class: "small text-body-secondary mb-1" , text: details.join( " · " ) } ),
      show ? Dom.el( "div" , { class: "d-flex flex-wrap gap-2" , children: [ show , actions ] } ) : actions,
    ] } );
  },

  // What the API takes, from a row or a draft.
  settingsOf( zone ) {
    const settings = {};
    [ "name" , "shape" , "radius_m" , "mode" , "sensitivity" , "lead_minutes" , "max_altitude_ft" , "elevation_ft" ,
      "quiet_from" , "quiet_to" , "time_zone" , "enabled" , "push" , "pushover" , "ipb" , "urgency" , "sound" , "map_id" , "use_map_alerts" ,
      "alert_when" , "windows" , "watch_minutes" ].forEach( ( field ) => { settings[ field ] = zone[ field ]; } );
    if ( zone.shape === "circle" ) settings.center = zone.center;
    if ( zone.shape === "polygon" ) settings.points = zone.points;
    return settings;
  },

  // until is when a watch that was running then ends, to carry it on.
  async send( id , settings , until = null ) {
    await Api.post( "/api/zones/" + id , settings );
    const left = until ? Math.ceil( ( new Date( until ) - new Date() ) / 60000 ) : 0;
    if ( left > 0 ) await Api.post( "/api/zones/" + id + "/watch" , { minutes: left } );
    await this.refresh();
  },

  // Watches a zone for that many minutes from now; 0 stops. Answers when that
  // ends.
  async watch( id , minutes ) {
    try {
      const zone = await Api.post( "/api/zones/" + id + "/watch" , { minutes } );
      await this.refresh();
      return zone.watch_until;
    } catch ( error ) {
      App.showError( error.message );
      return null;
    }
  },

  async toggle( zone ) {
    const before = this.settingsOf( zone );
    const after = Object.assign( {} , before , { enabled: !zone.enabled } );
    try {
      await Undo.run( { label: I18n.get( "undo.zone_change" ) , do: () => this.send( zone.id , after ) , undo: () => this.send( zone.id , before ) } );
    } catch ( error ) { App.showError( error.message ); }
  },

  async erase( id ) {
    await Api.post( "/api/zones/" + id + "/delete" );
    await this.refresh();
  },

  async restore( id ) {
    await Api.post( "/api/zones/" + id + "/restore" );
    await this.refresh();
  },

  async remove( zone ) {
    if ( this.draft && this.draft.id === zone.id ) this.close();
    try {
      await Undo.run( { label: I18n.get( "undo.zone_delete" ) , toast: true , do: () => this.erase( zone.id ) , undo: () => this.restore( zone.id ) } );
    } catch ( error ) { App.showError( error.message ); }
  },

  // ---- the form

  add() {
    this.open( Object.assign( this.fresh() , {
      name: this.rows.length === 0 ? I18n.get( "zones.default_name" ) : "",
      map_id: Maps.current() ? Maps.chosen : "" , use_map_alerts: Boolean( Maps.current() ),
    } ) );
  },

  // What a new zone starts as.
  fresh() {
    return {
      id: "" , name: "" , shape: "circle",
      center: null , radius_m: Units.farToMeters( Units.metric ? 1 : 0.5 ) , points: [],
      mode: "hearing" , sensitivity: 3 , lead_minutes: 3 , max_altitude_ft: 0 , elevation_ft: 0,
      quiet_from: "" , quiet_to: "" , time_zone: "" , enabled: true , ...Ways.defaults(),
      map_id: "" , use_map_alerts: false , alert_when: "" , windows: [] , watch_minutes: 60 , watch_until: null,
    };
  },

  edit( zone ) {
    this.open( Object.assign( { id: zone.id , center: zone.center , points: zone.points , device_id: zone.device_id , position: zone.position , watch_until: zone.watch_until } , this.settingsOf( zone ) ) );
    this.lookAt( zone );
  },

  lookAt( zone ) {
    const shape = FlyoverMap.shapeOf( zone , this.position );
    if ( shape ) {
      // A circle has no bounds until it is on a map.
      shape.addTo( FlyoverMap.map );
      FlyoverMap.map.fitBounds( shape.getBounds().pad( 0.5 ) , { maxZoom: 16 } );
      shape.remove();
    }
  },

  open( draft ) {
    Maps.close();
    // A copy: dragging a corner must not move the saved row under it.
    this.draft = JSON.parse( JSON.stringify( draft ) );
    this.elevationTyped = false;
    this.nameTyped = draft.id !== "";
    Dom.get( "zone-more" ).open = false;
    Dom.text( Dom.get( "zone-form-title" ) , I18n.get( draft.id ? "zones.edit_title" : "zones.new_title" ) );
    Dom.get( "zone-name" ).value = draft.name;
    Dom.text( Dom.get( "zone-radius-label" ) , I18n.get( "zones.radius_label" ).replace( "{unit}" , Units.far() ) );
    Dom.get( "zone-radius" ).value = Units.round( Units.metersToFar( draft.radius_m ) , 2 );
    Dom.get( "zone-size" ).value = this.sizeSlot( draft.radius_m );
    Dom.get( "zone-mode-" + draft.mode ).checked = true;
    Dom.get( "zone-sensitivity" ).value = draft.sensitivity;
    Dom.get( "zone-lead" ).value = draft.lead_minutes;
    const option = ( value , text ) => Dom.el( "option" , { text , attrs: { value } } );
    Dom.get( "zone-map" ).replaceChildren( option( "" , I18n.get( "zones.map_none" ) ) , ...Maps.rows.map( ( row ) => option( row.id , row.name ) ) );
    Dom.get( "zone-map" ).value = Maps.find( draft.map_id ) ? draft.map_id : "";
    Dom.show( Dom.get( "zone-map-field" ) , Maps.rows.length > 0 );
    Dom.get( "zone-map-alerts" ).checked = draft.use_map_alerts;
    this.fillWhen( draft.alert_when );
    AlertTimes.fill( "zone" , draft.windows );
    const hours = draft.watch_minutes >= 60 && draft.watch_minutes % 30 === 0;
    Dom.get( "zone-watch-length" ).value = hours ? draft.watch_minutes / 60 : draft.watch_minutes;
    Dom.get( "zone-watch-unit" ).value = hours ? "60" : "1";
    Ways.fill( "zone" , draft );
    Dom.text( Dom.get( "zone-ceiling-label" ) , I18n.get( "zones.ceiling_label" ).replace( "{unit}" , Units.near() ) );
    Dom.get( "zone-ceiling" ).value = draft.max_altitude_ft ? Units.round( Units.feetToNear( draft.max_altitude_ft ) , 0 ) : "";
    Dom.text( Dom.get( "zone-elevation-label" ) , I18n.get( "zones.elevation_label" ).replace( "{unit}" , Units.near() ) );
    Dom.get( "zone-elevation" ).value = Units.round( Units.feetToNear( draft.elevation_ft ) , 0 );
    Dom.get( "zone-quiet" ).checked = draft.quiet_from !== "";
    Dom.get( "zone-quiet-from" ).value = draft.quiet_from || "22:00";
    Dom.get( "zone-quiet-to" ).value = draft.quiet_to || "07:00";
    Dom.show( Dom.get( "zone-form-card" ) , true );
    Dom.get( "map-panel" ).classList.add( "is-placing" );
    this.paintShape();
    this.paintForm();
    this.paint();
    FlyoverMap.map.invalidateSize();
    this.showStep( draft.id ? 0 : 1 );
  },

  close() {
    if ( !this.draft ) {
      this.paint();
      return;
    }
    this.draft = null;
    this.layer.clearLayers();
    Dom.show( Dom.get( "zone-form-card" ) , false );
    Dom.get( "map-panel" ).classList.remove( "is-placing" );
    Dom.get( "flyover-map" ).classList.remove( "is-drawing" );
    FlyoverMap.map.invalidateSize();
    this.paint();
    Maps.release();
  },

  // ---- the steps

  showStep( step ) {
    this.step = step;
    [ 1 , 2 , 3 ].forEach( ( each ) => Dom.show( Dom.get( "zone-step-" + each ) , step === 0 || each === step ) );
    Dom.text( Dom.get( "zone-step-count" ) , step === 0 ? "" : I18n.get( "zones.step_count" ).replace( "{step}" , String( step ) ).replace( "{steps}" , String( this.steps ) ) );
    Dom.show( Dom.get( "zone-back" ) , step > 1 );
    Dom.show( Dom.get( "zone-next" ) , step > 0 && step < this.steps );
    Dom.show( Dom.get( "zone-save" ) , step === 0 || step === this.steps );
    this.paintDrawing();
    this.drawDraft();
    // The map is under the hand only while placing; after that it is the
    // step that has to be in view.
    if ( step < 2 ) this.revealMap();
    else Dom.reveal( Dom.get( "zone-form-card" ) );
  },

  // Where the form is under the map, the map goes to the top to leave it
  // room. On a wide screen they are side by side, and it only has to show.
  revealMap() {
    Dom.reveal( Dom.get( "map-frame" ) , window.matchMedia( "(min-width: 992px)" ).matches ? "nearest" : "start" );
  },

  // Whether a tap on the map moves the zone: not once its place is settled,
  // when it is more likely a tap on an aircraft.
  placing() {
    return Boolean( this.draft ) && this.draft.shape !== "follow" && this.step < 2;
  },

  paintDrawing() {
    Dom.get( "flyover-map" ).classList.toggle( "is-drawing" , this.placing() );
  },

  next() {
    if ( this.step === 1 && !this.placeChosen() ) return;
    if ( this.valid( Dom.get( "zone-step-" + this.step ) ) ) this.showStep( this.step + 1 );
  },

  // Says what is missing, and answers whether the zone has a place.
  placeChosen() {
    const draft = this.draft;
    let missing = "";
    if ( draft.shape === "circle" && !draft.center ) missing = "zones.need_center";
    if ( draft.shape === "polygon" && draft.points.length < 3 ) missing = "zones.need_corners";
    if ( missing ) App.showError( I18n.get( missing ) );
    return missing === "";
  },

  // The form checks itself, a step at a time: the browser cannot point at a
  // field in a step or a fold that is not open.
  valid( part ) {
    const wrong = Dom.all( "input" , part ).find( ( input ) => !input.closest( "[hidden]" ) && !input.checkValidity() );
    if ( !wrong ) return true;
    const fold = wrong.closest( "details" );
    if ( fold ) fold.open = true;
    wrong.reportValidity();
    return false;
  },

  // ---- where it is

  setShape( shape ) {
    this.draft.shape = shape;
    if ( !this.nameTyped ) {
      const follow = I18n.get( "zones.default_name_follow" );
      const name = Dom.get( "zone-name" );
      if ( shape === "follow" ) name.value = follow;
      else if ( name.value === follow ) name.value = this.rows.length === 0 ? I18n.get( "zones.default_name" ) : "";
    }
    this.paintShape();
    this.paintDrawing();
    this.drawDraft();
  },

  paintShape() {
    const shape = this.draft.shape;
    Dom.text( Dom.get( "zone-draw-hint" ) , I18n.get( "zones.draw_" + shape ) );
    Dom.show( Dom.get( "zone-place-buttons" ) , shape === "circle" );
    Dom.show( Dom.get( "zone-find-address" ) , !Dom.get( "places" ).hidden );
    Dom.show( Dom.get( "zone-radius-field" ) , shape !== "polygon" );
    Dom.show( Dom.get( "zone-shapes" ) , this.draft.id === "" );
    [ "circle" , "polygon" , "follow" ].forEach( ( each ) => Dom.show( Dom.get( "zone-shape-" + each ) , each !== shape ) );
  },

  // The slider is finer for small zones: each step is the same share larger.
  sizeMeters( slot ) {
    return 50 * Math.pow( 1600 , slot / 100 );
  },

  sizeSlot( meters ) {
    return Math.round( 100 * Math.log( Math.max( meters , 50 ) / 50 ) / Math.log( 1600 ) );
  },

  // other is the control that did not change, brought into line.
  resize( meters , other ) {
    if ( !this.draft || !( meters > 0 ) ) return;
    this.draft.radius_m = meters;
    Dom.get( other ).value = other === "zone-size" ? this.sizeSlot( meters ) : Units.round( Units.metersToFar( meters ) , 2 );
    this.drawDraft();
  },

  // Once, and only for the zone: following is what keeps asking.
  async useLocation() {
    if ( !window.isSecureContext || !navigator.geolocation ) {
      App.showError( I18n.get( "map.follow_insecure" ) );
      return;
    }
    const draft = this.draft;
    try {
      // Known already while following, so the browser is not asked again.
      const fix = Follow.last ? { coords: Follow.last } : await new Promise( ( resolve , reject ) => navigator.geolocation.getCurrentPosition( resolve , reject , { enableHighAccuracy: true , maximumAge: 30000 , timeout: 20000 } ) );
      if ( this.draft !== draft || draft.shape !== "circle" ) return;
      const point = this.point( L.latLng( fix.coords.latitude , fix.coords.longitude ) );
      this.placed( point , "" );
      this.showDraft();
      Follow.list( false );
    } catch ( error ) {
      App.showError( I18n.get( error.code === 1 ? "map.follow_denied" : "zones.location_failed" ) );
    }
  },

  // A place someone picked, for the circle being made. Places.go calls it for
  // every pick, so it does nothing when no circle is waiting for one.
  placed( center , name ) {
    if ( !this.placing() || this.draft.shape !== "circle" ) return;
    this.draft.center = center;
    if ( name && !this.nameTyped ) Dom.get( "zone-name" ).value = name.slice( 0 , 80 );
    this.drawDraft();
    this.lookUpElevation();
    this.revealMap();
  },

  mode() {
    return document.querySelector( "[name=zone-mode]:checked" ).value;
  },

  // The choices of when to alert. Only a zone in a map can follow one.
  fillWhen( chosen ) {
    const map = Maps.find( Dom.get( "zone-map" ).value );
    const option = ( value , text ) => Dom.el( "option" , { text , attrs: { value } } );
    const options = [ "any" , "times" , "started" ].map( ( value ) => option( value , I18n.get( "zones.when_" + value ) ) );
    if ( map ) options.unshift( option( "" , I18n.get( "zones.when_map" ).replace( "{map}" , () => map.name ) ) );
    Dom.get( "zone-when" ).replaceChildren( ...options );
    Dom.get( "zone-when" ).value = map ? chosen : chosen || "any";
  },

  // How long the form says to watch for.
  watchMinutes() {
    return Math.round( Number( Dom.get( "zone-watch-length" ).value ) * Number( Dom.get( "zone-watch-unit" ).value ) );
  },

  // Whether saving the form starts a watch: not over one already running for
  // as long as it says.
  startsWatch() {
    return Dom.get( "zone-when" ).value === "started" && !( Maps.watched( this.draft ) && this.draft.alert_when === "started" && this.draft.watch_minutes === this.watchMinutes() );
  },

  paintWhen() {
    const when = Dom.get( "zone-when" ).value;
    const length = Dom.get( "zone-watch-length" );
    Dom.show( Dom.get( "zone-windows" ) , when === "times" );
    Dom.show( Dom.get( "zone-watch-field" ) , when === "started" );
    length.max = Dom.get( "zone-watch-unit" ).value === "60" ? "24" : "1440";
    length.min = Dom.get( "zone-watch-unit" ).value === "60" ? "0.25" : "1";
    Dom.text( Dom.get( "zone-when-help" ) , when === "started" && !this.startsWatch()
      ? I18n.get( "zones.when_running_help" ).replace( "{time}" , () => Maps.untilText( this.draft.watch_until ) )
      : I18n.get( "zones.when_" + ( when || "map" ) + "_help" ) );
  },

  paintForm() {
    this.paintWhen();
    Dom.show( Dom.get( "zone-sensitivity-field" ) , this.mode() !== "overhead" );
    Dom.text( Dom.get( "zone-sensitivity-text" ) , I18n.get( "zones.sensitivity_" + Dom.get( "zone-sensitivity" ).value ) );
    Dom.text( Dom.get( "zone-lead-text" ) , I18n.get( "zones.lead_text" ).replace( "{count}" , Dom.get( "zone-lead" ).value ) );
    const map = Maps.find( Dom.get( "zone-map" ).value );
    const inMap = map !== null;
    Dom.text( Dom.get( "zone-map-alerts-label" ) , inMap ? I18n.get( "zones.map_alerts_label" ).replace( "{map}" , () => map.name ) : "" );
    Dom.text( Dom.get( "zone-map-alerts-text" ) , inMap ? Maps.summary( map ) : "" );
    const own = !inMap || !Dom.get( "zone-map-alerts" ).checked;
    Dom.show( Dom.get( "zone-map-alerts-field" ) , inMap );
    Dom.show( Dom.get( "zone-ways" ) , own );
    Dom.show( Dom.get( "zone-quiet-field" ) , own );
    Dom.show( Dom.get( "zone-quiet-times" ) , Dom.get( "zone-quiet" ).checked );
  },

  // ---- drawing

  // Leaflet counts past 180 when the map is dragged round the world.
  point( latlng ) {
    const wrapped = latlng.wrap();
    return { lat: Number( wrapped.lat.toFixed( 6 ) ) , lon: Number( wrapped.lng.toFixed( 6 ) ) };
  },

  onMapClick( latlng ) {
    if ( !this.placing() ) return;
    const first = this.draft.shape === "circle" && !this.draft.center;
    if ( this.draft.shape === "circle" ) this.draft.center = this.point( latlng );
    else if ( this.draft.points.length < 100 ) this.draft.points.push( this.point( latlng ) );
    this.drawDraft();
    if ( first ) this.showDraft();
    this.lookUpElevation();
  },

  // Brings the circle being made into view when it is too small to see, or
  // larger than the map.
  showDraft() {
    const draft = this.draft;
    if ( !draft || draft.shape !== "circle" || !draft.center ) return;
    const map = FlyoverMap.map;
    const bounds = L.latLng( draft.center.lat , draft.center.lon ).toBounds( 2 * draft.radius_m );
    const wide = map.latLngToContainerPoint( bounds.getNorthEast() ).x - map.latLngToContainerPoint( bounds.getSouthWest() ).x;
    if ( wide < 60 || !map.getBounds().contains( bounds ) ) map.fitBounds( bounds.pad( 0.5 ) , { maxZoom: 16 } );
  },

  handle( point , onMove , onTap ) {
    if ( !this.placing() ) return;
    const marker = L.marker( [ point.lat , point.lon ] , {
      draggable: true,
      icon: L.divIcon( { className: "zone-corner" , iconSize: [ 20 , 20 ] } ),
    } );
    marker.on( "drag" , () => onMove( this.point( marker.getLatLng() ) ) );
    marker.on( "dragend" , () => {
      this.drawDraft();
      this.lookUpElevation();
    } );
    if ( onTap ) marker.on( "click" , onTap );
    marker.addTo( this.layer );
  },

  drawDraft() {
    this.layer.clearLayers();
    const draft = this.draft;
    const style = { color: "#1f5fd6" , weight: 3 , fillOpacity: 0.2 , interactive: false };
    if ( draft.shape === "circle" && draft.center ) {
      const circle = L.circle( [ draft.center.lat , draft.center.lon ] , Object.assign( { radius: draft.radius_m } , style ) ).addTo( this.layer );
      this.handle( draft.center , ( point ) => {
        draft.center = point;
        circle.setLatLng( [ point.lat , point.lon ] );
      } );
    }
    const around = draft.device_id ? draft.position : this.position;
    if ( draft.shape === "follow" && around ) {
      L.circle( [ around.lat , around.lon ] , Object.assign( { radius: draft.radius_m } , style ) ).addTo( this.layer );
    }
    if ( draft.shape !== "polygon" ) return;
    const corners = () => draft.points.map( ( point ) => [ point.lat , point.lon ] );
    const outline = L.polygon( corners() , style ).addTo( this.layer );
    draft.points.forEach( ( point , index ) => this.handle( point , ( moved ) => {
      draft.points[ index ] = moved;
      outline.setLatLngs( corners() );
    } , () => {
      draft.points.splice( index , 1 );
      this.drawDraft();
    } ) );
  },

  middle() {
    const draft = this.draft;
    if ( draft.shape === "circle" ) return draft.center;
    if ( draft.shape !== "polygon" || draft.points.length < 3 ) return null;
    const sum = draft.points.reduce( ( total , point ) => ( { lat: total.lat + point.lat , lon: total.lon + point.lon } ) , { lat: 0 , lon: 0 } );
    return { lat: sum.lat / draft.points.length , lon: sum.lon / draft.points.length };
  },

  // Fills in the ground height for where the zone now is. A failure is not
  // worth a message: the field is there to type in.
  async lookUpElevation() {
    const point = this.middle();
    const draft = this.draft;
    if ( !this.elevationLookup || this.elevationTyped || !point ) return;
    try {
      const answer = await Api.post( "/api/elevation" , point );
      if ( this.draft === draft && !this.elevationTyped ) Dom.get( "zone-elevation" ).value = Units.round( Units.feetToNear( answer.elevation_ft ) , 0 );
    } catch ( error ) { /* typed by hand instead */ }
  },

  async onSave( event ) {
    event.preventDefault();
    // Enter in an earlier step moves on.
    if ( this.step > 0 && this.step < this.steps ) {
      this.next();
      return;
    }
    const draft = this.draft;
    if ( !this.placeChosen() || !this.valid( event.target ) ) return;
    const quiet = Dom.get( "zone-quiet" ).checked;
    const when = Dom.get( "zone-when" ).value;
    const windows = when === "times" ? AlertTimes.read( "zone" ) : [];
    if ( !windows ) return;
    const starts = this.startsWatch();
    Object.assign( draft , {
      name: Dom.get( "zone-name" ).value.trim(),
      mode: this.mode(),
      sensitivity: Number( Dom.get( "zone-sensitivity" ).value ),
      lead_minutes: Number( Dom.get( "zone-lead" ).value ),
      max_altitude_ft: Units.nearToFeet( Number( Dom.get( "zone-ceiling" ).value ) ),
      elevation_ft: Units.nearToFeet( Number( Dom.get( "zone-elevation" ).value ) ),
      map_id: Dom.get( "zone-map" ).value,
      use_map_alerts: Dom.get( "zone-map" ).value !== "" && Dom.get( "zone-map-alerts" ).checked,
      ...Ways.read( "zone" ),
      quiet_from: quiet ? Dom.get( "zone-quiet-from" ).value : "",
      quiet_to: quiet ? Dom.get( "zone-quiet-to" ).value : "",
      alert_when: when === "any" && Dom.get( "zone-map" ).value === "" ? "" : when,
      windows,
      watch_minutes: when === "started" ? this.watchMinutes() : draft.watch_minutes,
      time_zone: quiet || windows.length > 0 ? Intl.DateTimeFormat().resolvedOptions().timeZone : "",
    } );
    const old = this.rows.find( ( zone ) => zone.id === draft.id );
    const settings = this.settingsOf( draft );
    // One that goes where this device goes. Not following yet, Follow.start
    // below ties it.
    if ( !draft.id && draft.shape === "follow" && Follow.zone() ) Object.assign( settings , { device_id: Follow.device() , device_name: Follow.zone().device_name } );
    try {
      const saved = await Api.post( "/api/zones" + ( draft.id ? "/" + draft.id : "" ) , settings );
      Undo.saved( event.target );
      this.close();
      let until = saved.watch_until;
      if ( starts ) until = await this.watch( saved.id , settings.watch_minutes );
      else await this.refresh();
      if ( old ) {
        const before = this.settingsOf( old );
        Undo.record( { label: I18n.get( "undo.zone_change" ) , toast: true , undo: () => this.send( saved.id , before , old.watch_until ) , redo: () => this.send( saved.id , settings , until ) } );
      } else {
        Undo.record( { label: I18n.get( "undo.zone_add" ) , toast: true , undo: () => this.erase( saved.id ) , redo: () => this.restore( saved.id ) } );
      }
      if ( settings.shape === "follow" && !Follow.on() ) Follow.start( false );
    } catch ( error ) {
      App.showError( error.message );
    }
  },
};
