// Plane alerts: the aircraft the person chose to hear about, by callsign, type,
// class or registration, when one comes near their zones or uses an airport
// they chose (airport_picker.js). The Alerts
// screen lists them, with the form over the lists. An aircraft's popup on the map
// opens the same form filled in (FlyoverMap.alertChoices).
const PlaneAlerts = {
  rows: [],
  classes: [],
  // The one in the form: the settings the API takes, plus id for one that
  // exists. Null when the form is closed.
  draft: null,
  ways: null,
  // The fields that take several entries, as typed with commas.
  lists: [ "callsigns" , "types" , "registrations" ],
  countMs: 30000,

  async init() {
    this.ways = Ways.forForm( "plane" );
    this.ways.init();
    Dom.get( "plane-add" ).addEventListener( "click" , () => this.open( this.fresh() ) );
    Dom.get( "plane-cancel" ).addEventListener( "click" , () => this.close() );
    Dom.onSubmit( Dom.get( "plane-form" ) , ( event ) => this.onSave( event ) );
    Dom.get( "plane-quiet" ).addEventListener( "change" , () => this.paintQuiet() );
    AirportPicker.init( () => this.paintPlace() );
    [ "input" , "change" ].forEach( ( kind ) => Dom.get( "plane-form" ).addEventListener( kind , () => this.paintPlace() ) );
    Changes.watch( "plane_alerts" , { screen: "alerts" , refresh: () => this.refresh() } );
    // How many are in reach changes by itself.
    window.setInterval( () => {
      if ( Nav.current() === "alerts" && Nav.tab === "active" && !document.hidden ) this.refresh().catch( () => {} );
    } , this.countMs );
    window.addEventListener( "nav" , ( event ) => {
      if ( event.detail.screen === "alerts" && Nav.tab === "active" ) this.refresh().catch( () => {} );
    } );
    await this.refresh();
  },

  async refresh() {
    const payload = await Api.request( "/api/plane-alerts" );
    this.rows = payload.plane_alerts;
    this.classes = payload.classes;
    ClassGroups.groups = payload.class_groups;
    this.paint();
  },

  paint() {
    Maps.paint();
    if ( Maps.held() ) return;
    Dom.show( Dom.get( "plane-alerts-empty" ) , this.rows.length === 0 );
    Dom.show( Dom.get( "plane-add" ) , !this.draft );
    Dom.swap( Dom.get( "plane-alerts-list" ) , ...this.rows.map( ( alert ) => this.row( alert ) ) );
    AlertsPage.filter();
  },

  zoneName( id ) {
    if ( !id ) return I18n.get( "plane_alerts.zone_any_short" );
    const zone = Zones.rows.find( ( each ) => each.id === id );
    return zone ? zone.name : I18n.get( "plane_alerts.zone_gone" );
  },

  // What it matches, in a line.
  matches( alert ) {
    const parts = this.lists.map( ( field ) => alert[ field ].join( ", " ) );
    parts.push( alert.classes.map( ( each ) => AircraftIcons.label( each ) ).join( ", " ) );
    if ( alert.military_only ) parts.push( I18n.get( "plane_alerts.military_short" ) );
    return parts.filter( Boolean ).join( " · " ) || I18n.get( "plane_alerts.every_aircraft" );
  },

  // Where it is about, and for an airport what it tells about there.
  where( alert ) {
    const distance = Units.round( Units.metersToFar( alert.distance_m ) , 1 ) + " " + Units.far();
    if ( !alert.airport ) return I18n.get( "plane_alerts.where" ).replace( "{distance}" , distance ).replace( "{zone}" , () => this.zoneName( alert.zone_id ) );
    const events = alert.events.map( ( event ) => I18n.get( "plane_alerts.short_" + event ).replace( "{distance}" , distance ) );
    return AirportPicker.say( "airport_chosen" , alert.airport ) + ": " + events.join( ", " );
  },

  inReach( alert ) {
    if ( !alert.enabled ) return "";
    if ( alert.no_place ) return I18n.get( "plane_alerts.no_place" );
    if ( alert.in_reach === 0 ) return I18n.get( "plane_alerts.reach_none" );
    const names = alert.names.join( ", " ) + ( alert.in_reach > alert.names.length ? ", ..." : "" );
    return I18n.get( "plane_alerts.reach_some" ).replace( "{count}" , String( alert.in_reach ) ).replace( "{names}" , () => names );
  },

  row( alert ) {
    const name = Dom.el( "div" , { class: "d-flex flex-wrap align-items-center gap-2" , children: [ Dom.el( "span" , { class: "fw-semibold text-break" , text: alert.name } ) ] } );
    if ( !alert.enabled ) name.appendChild( Dom.badge( I18n.get( "zones.badge_off" ) , "secondary" ) );
    const where = this.where( alert );
    const matches = this.matches( alert );
    const button = ( key , look , click ) => Dom.el( "button" , { class: "btn btn-sm " + look , text: I18n.get( key ) , attrs: { type: "button" } , on: { click } } );
    const actions = Dom.rowActions( alert.name , [
      button( "plane_alerts.edit_button" , "btn-outline-secondary" , () => this.open( JSON.parse( JSON.stringify( alert ) ) ) ),
      button( alert.enabled ? "zones.turn_off" : "zones.turn_on" , "btn-outline-secondary" , () => this.toggle( alert ) ),
      button( "plane_alerts.delete_button" , "btn-outline-danger" , () => this.remove( alert ) ),
    ] );
    actions.setAttribute( "data-write" , "" );
    const reach = this.inReach( alert );
    return Dom.el( "li" , { attrs: { "data-key": "plane-alert-" + alert.id } , children: [
      name,
      Dom.el( "div" , { class: "small text-body-secondary text-break" , text: [ matches === alert.name ? "" : matches , where , Ways.summary( alert ) ].filter( Boolean ).join( " · " ) } ),
      Maps.rowPart( "plane_alert_ids" , alert ),
      reach ? Dom.el( "div" , { class: "small mb-1 text-break" , text: reach } ) : null,
      actions,
    ].filter( Boolean ) } );
  },

  // What the API takes, from a row or a draft.
  settingsOf( alert ) {
    const settings = { airport_id: alert.airport ? alert.airport.id : "" };
    [ "name" , "callsigns" , "types" , "classes" , "registrations" , "military_only" , "zone_id" , "events" , "distance_m" ,
      "quiet_from" , "quiet_to" , "time_zone" , "enabled" , "push" , "pushover" , "ipb" , "urgency" , "sound" ].forEach( ( field ) => { settings[ field ] = alert[ field ]; } );
    return settings;
  },

  async send( id , settings ) {
    await Api.post( "/api/plane-alerts/" + id , settings );
    await this.refresh();
  },

  async erase( id ) {
    await Api.post( "/api/plane-alerts/" + id + "/delete" );
    await this.refresh();
  },

  async restore( id ) {
    await Api.post( "/api/plane-alerts/" + id + "/restore" );
    await this.refresh();
  },

  async toggle( alert ) {
    const before = this.settingsOf( alert );
    const after = Object.assign( {} , before , { enabled: !alert.enabled } );
    try {
      await Undo.run( { label: I18n.get( "undo.plane_alert_change" ) , do: () => this.send( alert.id , after ) , undo: () => this.send( alert.id , before ) } );
    } catch ( error ) { App.showError( error.message ); }
  },

  async remove( alert ) {
    if ( this.draft && this.draft.id === alert.id ) this.close();
    try {
      await Undo.run( { label: I18n.get( "undo.plane_alert_delete" ) , toast: true , do: () => this.erase( alert.id ) , undo: () => this.restore( alert.id ) } );
    } catch ( error ) { App.showError( error.message ); }
  },

  // ---- the form

  // What a new one starts as. 25 miles, or 40 km.
  fresh() {
    return {
      id: "" , name: "" , callsigns: [] , types: [] , classes: [] , registrations: [] , military_only: false,
      zone_id: "" , airport: null , events: [] , distance_m: Units.farToMeters( Units.metric ? 40 : 25 ),
      quiet_from: "" , quiet_to: "" , time_zone: "" , enabled: true , ...Ways.defaults(),
    };
  },

  // Opens the form for a new one that already says which aircraft.
  start( filled ) {
    Nav.show( "alerts" );
    this.open( Object.assign( this.fresh() , filled ) );
  },

  open( draft ) {
    this.draft = draft;
    Dom.text( Dom.get( "plane-form-title" ) , I18n.get( draft.id ? "plane_alerts.edit_title" : "plane_alerts.new_title" ) );
    this.lists.forEach( ( field ) => { Dom.get( "plane-" + field ).value = draft[ field ].join( ", " ); } );
    this.paintClasses( draft.classes );
    Dom.get( "plane-military" ).checked = draft.military_only;
    this.paintZones( draft.zone_id );
    Dom.get( draft.airport ? "plane-place-airport" : "plane-place-zones" ).checked = true;
    AirportPicker.set( draft.airport );
    const events = draft.airport ? draft.events : [ "landing" , "takeoff" ];
    this.eventBoxes().forEach( ( input ) => { input.checked = events.includes( input.value ); } );
    Dom.text( Dom.get( "plane-distance-label" ) , I18n.get( "plane_alerts.distance_label" ).replace( "{unit}" , Units.far() ) );
    const distance = Dom.get( "plane-distance" );
    distance.max = Units.metric ? 402 : 250;
    distance.value = Units.round( Units.metersToFar( draft.distance_m ) , 1 );
    Dom.get( "plane-name" ).value = draft.name;
    Dom.get( "plane-quiet" ).checked = draft.quiet_from !== "";
    Dom.get( "plane-quiet-from" ).value = draft.quiet_from || "22:00";
    Dom.get( "plane-quiet-to" ).value = draft.quiet_to || "07:00";
    this.paintQuiet();
    this.paintPlace();
    this.ways.fill( draft );
    Dom.show( Dom.get( "plane-form-card" ) , true );
    this.paint();
    Dom.reveal( Dom.get( "plane-form-card" ) , "start" );
    Dom.get( draft.airport ? "plane-airport" : "plane-callsigns" ).focus( { preventScroll: true } );
  },

  close() {
    this.draft = null;
    Dom.show( Dom.get( "plane-form-card" ) , false );
    this.paint();
  },

  paintQuiet() {
    Dom.show( Dom.get( "plane-quiet-times" ) , Dom.get( "plane-quiet" ).checked );
  },

  eventBoxes() {
    return Dom.all( "input" , Dom.get( "plane-events" ) );
  },

  atAirport() {
    return Dom.get( "plane-place-airport" ).checked;
  },

  anyPlane() {
    return !Dom.get( "plane-military" ).checked && ClassGroups.read( Dom.get( "plane-classes" ) ).length === 0 && this.lists.every( ( field ) => this.entries( field ).length === 0 );
  },

  entries( field ) {
    return Dom.get( "plane-" + field ).value.split( /[,;\s]+/ ).filter( Boolean );
  },

  // Shows what goes with zones or with an airport.
  paintPlace() {
    const airport = this.atAirport();
    const near = Dom.get( "plane-event-near" ).checked;
    Dom.show( Dom.get( "plane-airport-fields" ) , airport );
    Dom.show( Dom.get( "plane-distance-fields" ) , !airport || near );
    Dom.show( Dom.get( "plane-zone-field" ) , !airport );
    Dom.show( Dom.get( "plane-busy" ) , airport && this.anyPlane() );
    Dom.text( Dom.get( "plane-match-help" ) , I18n.get( airport ? "plane_alerts.airport_match_help" : "plane_alerts.match_help" ) );
    Dom.text( Dom.get( "plane-distance-help" ) , I18n.get( airport ? "plane_alerts.distance_airport_help" : "plane_alerts.distance_help" ) );
  },

  paintClasses( chosen ) {
    Dom.get( "plane-classes-fold" ).open = chosen.length > 0;
    ClassGroups.fill( Dom.get( "plane-classes" ) , "plane" , chosen );
  },

  paintZones( chosen ) {
    const option = ( id , name ) => Dom.el( "option" , { text: name , attrs: { value: id } } );
    const options = [ option( "" , I18n.get( "plane_alerts.zone_any" ) ) ].concat( Zones.rows.map( ( zone ) => option( zone.id , zone.name ) ) );
    // One that was deleted is kept, not quietly changed by a save.
    if ( chosen && !Zones.rows.some( ( zone ) => zone.id === chosen ) ) options.push( option( chosen , this.zoneName( chosen ) ) );
    const select = Dom.get( "plane-zone" );
    select.replaceChildren( ...options );
    select.value = chosen;
  },

  read() {
    const quiet = Dom.get( "plane-quiet" ).checked;
    const airport = this.atAirport();
    // One that is not shown is left as it was, and cannot hold up a save.
    const shown = !airport || Dom.get( "plane-event-near" ).checked;
    const settings = {
      name: Dom.get( "plane-name" ).value.trim(),
      classes: ClassGroups.read( Dom.get( "plane-classes" ) ),
      military_only: Dom.get( "plane-military" ).checked,
      zone_id: airport ? "" : Dom.get( "plane-zone" ).value,
      airport_id: airport && AirportPicker.chosen ? AirportPicker.chosen.id : "",
      events: airport ? this.eventBoxes().filter( ( input ) => input.checked ).map( ( input ) => input.value ) : [],
      // Rounding must not take the largest over the limit.
      distance_m: shown ? Math.min( Units.farToMeters( Number( Dom.get( "plane-distance" ).value ) ) , 402336 ) : this.draft.distance_m,
      quiet_from: quiet ? Dom.get( "plane-quiet-from" ).value : "",
      quiet_to: quiet ? Dom.get( "plane-quiet-to" ).value : "",
      time_zone: quiet ? Intl.DateTimeFormat().resolvedOptions().timeZone : "",
      enabled: this.draft.enabled,
      ...this.ways.read(),
    };
    this.lists.forEach( ( field ) => { settings[ field ] = this.entries( field ); } );
    return settings;
  },

  async onSave( event ) {
    event.preventDefault();
    const airport = this.atAirport();
    if ( ( !airport || Dom.get( "plane-event-near" ).checked ) && !event.target.reportValidity() ) return;
    const settings = this.read();
    let missing = "";
    if ( !airport && this.anyPlane() ) missing = "need_plane";
    if ( airport && settings.events.length === 0 ) missing = "need_event";
    if ( airport && !settings.airport_id ) missing = "need_airport";
    if ( missing ) {
      App.showError( I18n.get( "plane_alerts." + missing ) );
      return;
    }
    const id = this.draft.id;
    const old = this.rows.find( ( alert ) => alert.id === id );
    // A name that only repeated what it matched follows what it matches now.
    if ( old && settings.name === old.name && old.name === this.autoName( old ) ) settings.name = "";
    try {
      const saved = await Api.post( "/api/plane-alerts" + ( id ? "/" + id : "" ) , settings );
      Undo.saved( event.target );
      this.close();
      await this.refresh();
      if ( old ) {
        const before = this.settingsOf( old );
        const after = this.settingsOf( saved );
        Undo.record( { label: I18n.get( "undo.plane_alert_change" ) , toast: true , undo: () => this.send( saved.id , before ) , redo: () => this.send( saved.id , after ) } );
      } else {
        Undo.record( { label: I18n.get( "undo.plane_alert_add" ) , toast: true , undo: () => this.erase( saved.id ) , redo: () => this.restore( saved.id ) } );
      }
    } catch ( error ) { App.showError( error.message ); }
  },

  // What the server names one that was given no name.
  autoName( alert ) {
    const plane = [].concat( alert.callsigns , alert.types , alert.registrations , alert.classes ).join( ", " ) || ( alert.military_only ? "military" : "" );
    const name = alert.airport ? [ alert.airport.code , plane ].filter( Boolean ).join( ": " ) : plane;
    // Cut like the server cuts it.
    return Array.from( name ).slice( 0 , 80 ).join( "" );
  },

  // ---- from an aircraft on the map

  // What an aircraft can be chosen by: the words for it, and what to fill in.
  choicesFor( aircraft ) {
    const choices = [];
    const add = ( key , value , filled ) => choices.push( { text: I18n.get( "plane_alerts.choose_" + key ).replace( "{value}" , () => value ) , filled } );
    const callsign = aircraft.name.toUpperCase();
    // Without a callsign it goes by its registration or its address.
    const plain = ( text ) => text.toUpperCase().replace( /-/g , "" );
    const named = callsign !== aircraft.hex.toUpperCase() && plain( callsign ) !== plain( aircraft.registration );
    if ( named ) add( "callsign" , callsign , { callsigns: [ callsign ] } );
    if ( named && /^[A-Z]{3}\d/.test( callsign ) ) add( "airline" , callsign.slice( 0 , 3 ) + "*" , { callsigns: [ callsign.slice( 0 , 3 ) + "*" ] } );
    // A ~ marks an address that is not the aircraft's own.
    const own = aircraft.registration || ( aircraft.hex.startsWith( "~" ) ? "" : aircraft.hex.toUpperCase() );
    if ( own ) add( "aircraft" , own , { registrations: [ own ] } );
    if ( aircraft.type ) add( "type" , aircraft.type , { types: [ aircraft.type.toUpperCase() ] } );
    if ( this.classes.includes( aircraft.icon ) ) add( "class" , AircraftIcons.label( aircraft.icon ) , { classes: [ aircraft.icon ] } );
    if ( aircraft.military ) add( "military" , "" , { military_only: true } );
    return choices;
  },
};
