// The person's zones: the Alerts screen, which lists them, and the form beside
// the map, with its drawing. The same form opens in a zone's row on the Alerts
// screen, without the zone's place, to change how it alerts. On a wide screen
// its controls are in the toolbar over the map instead (zone_bar.js).
//
// A zone being made or changed is this.draft: the settings the API takes, plus
// id for one that exists. The map shows it in its own layer until it is saved.
const Zones = {
  rows: [],
  position: null,
  elevationLookup: false,
  draft: null,
  // The form is in a row of the Alerts screen, not beside the map.
  inList: false,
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
    Dom.get( "zone-add" ).addEventListener( "click" , () => this.add() );
    Dom.onPress( Dom.get( "all-zones-add" ) , async () => {
      Nav.show( "map" );
      if ( ZoneBar.on && !await ZoneBar.settled() ) return;
      // One already being made is carried on with.
      if ( !this.draft || this.inList || ( ZoneBar.on && this.draft.id ) ) this.add();
    } );
    [ "circle" , "polygon" , "follow" ].forEach( ( shape ) => {
      Dom.get( "zone-shape-" + shape ).addEventListener( "click" , () => this.setShape( shape ) );
    } );
    Dom.onPress( Dom.get( "zone-use-location" ) , () => this.useLocation() );
    Dom.get( "zone-find-address" ).addEventListener( "click" , () => {
      if ( ZoneBar.on ) ZoneBar.move( Boolean( this.draft.id ) );
      Dom.reveal( Dom.get( "places" ) , "center" );
      Dom.get( "places-query" ).focus( { preventScroll: true } );
    } );
    Dom.get( "zone-back" ).addEventListener( "click" , () => this.showStep( this.step - 1 ) );
    Dom.get( "zone-next" ).addEventListener( "click" , () => this.next() );
    Dom.get( "zone-name" ).addEventListener( "input" , () => { this.nameTyped = true; } );
    Ways.init();
    ZoneFilter.init();
    ZoneBar.init();
    FlyoverMap.map.on( "click" , ( event ) => this.onMapClick( event.latlng ) );
    Dom.onSubmit( Dom.get( "zone-form" ) , ( event ) => this.onSave( event ) );
    Dom.get( "zone-cancel" ).addEventListener( "click" , () => {
      const id = this.inList && this.draft.id;
      this.close();
      if ( id ) this.focusRow( id );
    } );
    Dom.get( "zone-radius" ).addEventListener( "input" , () => this.resize( Units.farToMeters( Number( Dom.get( "zone-radius" ).value ) ) , "zone-size" ) );
    Dom.get( "zone-size" ).addEventListener( "input" , () => this.resize( this.sizeMeters( Number( Dom.get( "zone-size" ).value ) ) , "zone-radius" ) );
    [ "zone-size" , "zone-radius" ].forEach( ( id ) => Dom.get( id ).addEventListener( "change" , () => this.showDraft() ) );
    Dom.all( "[name=zone-mode]" ).forEach( ( input ) => input.addEventListener( "change" , () => this.paintForm() ) );
    // Each slider has a box beside it for any number in between. To the right
    // on the first is more aircraft, which is a lower level.
    this.pair( "zone-heard" , "zone-heard-db" , ( value ) => 110 - value );
    this.pair( "zone-lead" , "zone-lead-minutes" , ( value ) => value );
    this.pair( "zone-steady-turn" , "zone-steady-turn-seconds" , ( value ) => value );
    this.pair( "zone-steady-anyway" , "zone-steady-anyway-seconds" , ( value ) => value );
    [ "zone-steady" , "zone-ignore-height" ].forEach( ( id ) => Dom.get( id ).addEventListener( "change" , () => this.paintForm() ) );
    // What changes where the zone hears is kept in view on the map.
    [ "where" , "hearing" , "limits" ].forEach( ( name ) => document.querySelector( '[data-zone-group="' + name + '"]' ).addEventListener( "input" , () => { FlyoverMap.keepHeard = true; } ) );
    AlertTimes.init();
    [ "zone-when" , "zone-watch-unit" , "zone-there-on" ].forEach( ( id ) => Dom.get( id ).addEventListener( "change" , () => this.paintForm() ) );
    Dom.get( "zone-watch-length" ).addEventListener( "input" , () => this.paintForm() );
    Dom.get( "zone-quiet" ).addEventListener( "change" , () => this.paintForm() );
    Dom.get( "zone-elevation" ).addEventListener( "input" , () => {
      this.elevationTyped = true;
      this.hearLater();
    } );
    Dom.get( "zone-ceiling" ).addEventListener( "input" , () => this.hearLater() );
    // Back from setting up a way to notify: to the step that was left open.
    window.addEventListener( "nav" , ( event ) => {
      if ( event.detail.screen === "map" && this.draft && !this.inList && !ZoneBar.on ) this.showStep( this.step );
    } );
    [ "map" , "alerts" ].forEach( ( screen ) => Changes.watch( "zones" , { screen , refresh: () => this.refresh() } ) );
    await this.refresh();
  },

  async refresh() {
    const listed = Follow.made();
    const saves = ZoneBar.saves;
    const payload = await Api.request( "/api/zones" );
    // Asked for before something was saved, so it may not have it.
    if ( saves !== ZoneBar.saves ) return this.refresh();
    this.rows = payload.zones;
    // Deleted on another device while its alerts were being changed here.
    if ( this.inList && !this.rows.some( ( zone ) => zone.id === this.draft.id ) ) this.close();
    // The newest of the person's devices, unless this one knows where it is.
    this.position = Follow.sent || payload.position;
    this.elevationLookup = payload.elevation_lookup;
    ClassGroups.groups = payload.class_groups;
    Places.take( payload );
    ZoneBar.sync();
    this.paint();
    FlyoverMap.poll();
    if ( listed ) Follow.check();
    There.look();
  },

  paint() {
    // The list is not shown beside the toolbar, which has the same controls.
    if ( ZoneBar.on ) ZoneBar.paint();
    else this.paintAll();
    this.paintLater();
    // Not while its dots are there to drag: one may be under the hand.
    if ( ZoneBar.on && this.draft && !this.placing() ) this.drawDraft();
    FlyoverMap.drawZones( Maps.zones().filter( ( zone ) => !this.draft || zone.id !== this.draft.id ) , this.position );
    FlyoverMap.showHere( this.position );
    Dom.show( Dom.get( "zones-empty" ) , this.rows.length === 0 );
    Dom.show( Dom.get( "zones-all" ) , this.rows.length > 0 );
    Dom.show( Dom.get( "zone-add" ) , !this.draft || this.inList );
    Maps.paint();
    Notifications.paintOffers();
  },

  watchTimer: 0,

  // A watch ends by itself and a zone switches itself over, so the page asks
  // again then.
  paintLater() {
    window.clearTimeout( this.watchTimer );
    const ends = this.rows.flatMap( ( row ) => [ AlertTimes.watched( row ) && row.watch_until , row.switch_at ] ).filter( Boolean )
      .map( ( at ) => new Date( at ) - new Date() )
      // Past already: this clock is ahead of the server's.
      .map( ( left ) => left > 0 ? left + 500 : 5000 );
    // A timer holds no more than 24 days.
    if ( ends.length > 0 ) this.watchTimer = window.setTimeout( () => this.refresh().catch( () => this.paint() ) , Math.min( 86400000 , ...ends ) );
  },

  // ---- turning one on or off for a while

  // The control in each zone's row, by the zone's id. It outlives the row,
  // which is made again whenever something changes, with what was typed in it.
  switches: new Map(),

  // Whether the zone is on, as its row says: not one waiting to be started, or for
  // them to get there.
  isOn( zone ) {
    return zone.enabled && ( AlertTimes.watched( zone ) || ( zone.alert_when === "there" ? Boolean( zone.arrived_at ) : zone.alert_when !== "started" ) );
  },

  // Whether it is on, in a few words, and the color that goes with them.
  statusOf( zone ) {
    const until = ( key , at , tone ) => ( { text: I18n.get( key ).replace( "{time}" , () => AlertTimes.untilText( at ) ) , tone , badge: true } );
    if ( !zone.enabled ) return zone.switch_at ? until( "zones.badge_off_until" , zone.switch_at , "secondary" ) : { text: I18n.get( "zones.badge_off" ) , tone: "secondary" , badge: true };
    if ( AlertTimes.watched( zone ) ) return until( "zones.badge_watched" , zone.watch_until , "success" );
    if ( zone.alert_when === "started" ) return { text: I18n.get( "zones.badge_not_started" ) , tone: "secondary" , badge: true };
    if ( zone.alert_when === "there" ) return { text: I18n.get( zone.arrived_at ? "zones.badge_there" : "zones.badge_not_there" ) , tone: zone.arrived_at ? "success" : "secondary" , badge: true };
    const instead = zone.paused_by && this.rows.find( ( each ) => each.id === zone.paused_by );
    if ( instead ) return { text: I18n.get( "zones.badge_paused" ).replace( "{zone}" , () => instead.name ) , tone: "secondary" , badge: true };
    if ( zone.switch_at ) return until( "zones.badge_on_until" , zone.switch_at , "success" );
    return { text: I18n.get( "zones.badge_on" ) , tone: "success" , badge: false };
  },

  switchRow( zone ) {
    let made = this.switches.get( zone.id );
    if ( !made ) {
      const button = Dom.el( "button" , { class: "btn btn-sm" , attrs: { type: "submit" } } );
      const field = ( unit , most ) => Dom.el( "input" , { class: "form-control" , attrs: { type: "number" , min: "0" , max: String( most ) , step: "1" , inputmode: "numeric" , "aria-label": I18n.get( "zones.switch_" + unit ) } } );
      const fields = { days: field( "days" , 365 ) , hours: field( "hours" , 8760 ) , minutes: field( "minutes" , 525600 ) };
      const form = Dom.el( "form" , { class: "zone-switch" , attrs: { "data-write": "" , novalidate: "" } , children: [
        button,
        Dom.el( "div" , { class: "zone-switch-time" , children: Object.keys( fields ).map( ( unit ) => Dom.el( "div" , { class: "input-group input-group-sm" , children: [ fields[ unit ] , Dom.el( "span" , { class: "input-group-text" , text: I18n.get( "zones.switch_" + unit ) } ) ] } ) ) } ),
      ] } );
      made = { form , button , fields , minutes: 0 , on: false };
      this.switches.set( zone.id , made );
      const current = made;
      Dom.onSubmit( form , async ( event ) => {
        event.preventDefault();
        const count = ( unit ) => Number( fields[ unit ].value );
        const minutes = count( "days" ) * 1440 + count( "hours" ) * 60 + count( "minutes" );
        if ( Object.values( fields ).some( ( input ) => !input.checkValidity() ) || !( minutes >= 1 && minutes <= 525600 ) ) App.showError( I18n.get( "zones.switch_wrong" ) );
        else await this.switchFor( zone.id , !current.on , minutes );
      } );
    }
    made.on = this.isOn( zone );
    Dom.text( made.button , I18n.get( made.on ? "zones.switch_off" : "zones.switch_on" ) );
    made.button.classList.toggle( "btn-success" , !made.on );
    made.button.classList.toggle( "btn-outline-secondary" , made.on );
    made.form.setAttribute( "aria-label" , zone.name );
    if ( made.minutes !== zone.switch_minutes ) {
      made.minutes = zone.switch_minutes;
      made.fields.days.value = Math.floor( made.minutes / 1440 );
      made.fields.hours.value = Math.floor( made.minutes % 1440 / 60 );
      made.fields.minutes.value = made.minutes % 60;
    }
    return made.form;
  },

  // Turns a zone on or off for that many minutes from now.
  async switchFor( id , enabled , minutes ) {
    try {
      await Api.post( "/api/zones/" + id + "/switch" , { enabled , minutes } );
      await this.refresh();
    } catch ( error ) { App.showError( error.message ); }
  },

  // The Alerts screen: all of them, in one list.
  paintAll() {
    if ( Maps.held() ) return;
    const on = this.rows.filter( ( zone ) => zone.enabled ).length;
    Dom.text( Dom.get( "all-zones-count" ) , this.rows.length === 0 ? I18n.get( "zones.empty" ) : I18n.get( "zones.count" ).replace( "{count}" , String( this.rows.length ) ).replace( "{on}" , String( on ) ) );
    const focused = document.activeElement;
    this.paintRows( this.rows.map( ( zone ) => this.row( zone ) ) );
    Array.from( this.switches.keys() ).forEach( ( id ) => { if ( !this.rows.some( ( zone ) => zone.id === id ) ) this.switches.delete( id ); } );
    // Its row was replaced around it.
    if ( focused && focused !== document.activeElement && focused.closest( ".zone-switch" ) ) focused.focus( { preventScroll: true } );
    AlertsPage.filter();
  },

  // A row with the form in it stays in the page while what is around the form
  // is replaced: taking it out would lose the focus and what is being typed.
  paintRows( made ) {
    const list = Dom.get( "all-zones" );
    const card = Dom.get( "zone-form-card" );
    const kept = card.closest( "#all-zones > li" );
    const at = kept ? made.findIndex( ( row ) => row.getAttribute( "data-key" ) === kept.getAttribute( "data-key" ) ) : -1;
    if ( at < 0 ) {
      Dom.swap( list , ...made );
      return;
    }
    Array.from( list.children ).forEach( ( row ) => { if ( row !== kept ) row.remove(); } );
    kept.before( ...made.slice( 0 , at ) );
    kept.after( ...made.slice( at + 1 ) );
    Array.from( kept.childNodes ).forEach( ( node ) => { if ( node !== card ) node.remove(); } );
    card.before( ...made[ at ].childNodes );
  },

  rowOf( id ) {
    return document.querySelector( '#all-zones > [data-key="zone-' + CSS.escape( id ) + '"]' );
  },

  // Back to the button that opened the form, once the form is gone.
  focusRow( id ) {
    const row = this.rowOf( id );
    const button = row && row.querySelector( "[data-alerts]" );
    if ( button ) button.focus( { preventScroll: true } );
  },

  row( zone ) {
    const name = Dom.el( "div" , { class: "d-flex flex-wrap align-items-center gap-2" , children: [ Dom.el( "span" , { class: "fw-semibold text-break" , text: zone.name } ) ] } );
    const watched = AlertTimes.watched( zone );
    const status = this.statusOf( zone );
    if ( status.badge ) name.appendChild( Dom.badge( status.text , status.tone ) );
    if ( zone.enabled && zone.waiting && !zone.paused_by ) name.appendChild( Dom.badge( I18n.get( "zones.badge_waiting" ) , "warning" ) );
    if ( zone.device_id && zone.device_id === Follow.device() ) name.appendChild( Dom.badge( I18n.get( "sessions.this_device" ) , "primary" ) );
    const details = [ I18n.get( "zones.summary" ).replace( "{mode}" , I18n.get( "zones.summary_" + zone.mode ) ).replace( "{count}" , String( zone.lead_minutes ) ) ];
    if ( zone.device_name && zone.device_name !== zone.name ) details.push( zone.device_name );
    const only = ZoneFilter.entries( ZoneFilter.of( zone.filter ) );
    if ( only ) details.push( I18n.get( "zones.summary_filter" ).replace( "{aircraft}" , () => only ) );
    const medical = ZoneFilter.medical( ZoneFilter.of( zone.filter ) );
    if ( medical ) details.push( medical );
    if ( zone.alert_when === "times" ) details.push( AlertTimes.summary( zone.windows ) );
    if ( zone.alert_when === "there" ) details.push( I18n.get( "zones.summary_there_" + zone.there_on ) );
    details.push( Ways.summary( zone ) );
    const button = ( key , look , click ) => Dom.el( "button" , { class: "btn btn-sm " + look , text: I18n.get( key ) , attrs: { type: "button" } , on: { click } } );
    // One that waits to be started has "Turn on for" instead.
    const goes = zone.enabled && !watched && zone.alert_when === "times";
    // None beside the open form: saving it would undo what they did.
    const editing = this.inList && this.draft.id === zone.id;
    const alerts = button( "zones.alerts_button" , "btn-outline-secondary" , () => this.editAlerts( zone ) );
    alerts.setAttribute( "data-alerts" , "" );
    const actions = Dom.rowActions( zone.name , editing ? [] : [
      zone.arrived_at && button( "zones.there_leave" , "btn-outline-secondary" , () => this.leave( zone.id ) ),
      zone.enabled && watched && button( "zones.watch_stop" , "btn-outline-danger" , () => this.watch( zone.id , 0 ) ),
      goes && Dom.el( "button" , { class: "btn btn-sm btn-success" , text: I18n.get( "zones.watch_go" ).replace( "{length}" , () => AlertTimes.lengthText( zone.watch_minutes ) ) , attrs: { type: "button" } , on: { click: () => this.watch( zone.id , zone.watch_minutes ) } } ),
      alerts,
      button( "zones.edit_button" , "btn-outline-secondary" , () => this.toMap( zone , true ) ),
      button( zone.enabled ? "zones.turn_off" : "zones.turn_on" , "btn-outline-secondary" , () => this.toggle( zone ) ),
      button( "zones.delete_button" , "btn-outline-danger" , () => this.remove( zone ) ),
    ] , 3 );
    actions.setAttribute( "data-write" , "" );
    // Apart from the others, which someone who may only look does not get.
    const show = !editing && FlyoverMap.shapeOf( zone , this.position ) && button( "zones.show_button" , "btn-outline-secondary" , () => this.toMap( zone , false ) );
    return Dom.el( "li" , { attrs: { "data-key": "zone-" + zone.id } , children: [
      name,
      Dom.el( "div" , { class: "small text-body-secondary mb-1" , text: details.join( " · " ) } ),
      !editing && Maps.rowPart( "zone_ids" , zone ),
      !editing && this.switchRow( zone ),
      show ? Dom.el( "div" , { class: "zone-actions" , children: [ show , actions ] } ) : actions,
    ].filter( Boolean ) } );
  },

  // What the API takes, from a row or a draft.
  settingsOf( zone ) {
    const settings = {};
    [ "name" , "shape" , "radius_m" , "mode" , "heard_above_db" , "lead_minutes" , "max_altitude_ft" , "elevation_ft" , "steady_only" , "steady_turn_seconds" , "steady_anyway_seconds" , "military_overhead" , "ignore_height" ,
      "quiet_from" , "quiet_to" , "time_zone" , "enabled" , "push" , "pushover" , "ipb" , "urgency" , "sound" ,
      "alert_when" , "windows" , "watch_minutes" , "there_on" , "there_distance_m" , "there_seconds" , "there_keep_gps" ].forEach( ( field ) => { settings[ field ] = zone[ field ]; } );
    settings.filter = ZoneFilter.of( zone.filter );
    if ( zone.shape === "circle" ) settings.center = zone.center;
    if ( zone.shape === "polygon" ) settings.points = zone.points;
    return settings;
  },

  // until is when a watch that was running then ends, to carry it on.
  async send( id , settings , until = null ) {
    await Api.post( "/api/zones/" + id , settings );
    ZoneBar.saves += 1;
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

  // They have left a zone that waits for them, and no position has shown it.
  async leave( id ) {
    try {
      await Api.post( "/api/zones/" + id + "/leave" );
      if ( There.at === id ) There.at = "";
      await this.refresh();
    } catch ( error ) { App.showError( error.message ); }
  },

  async toggle( zone ) {
    const before = this.settingsOf( zone );
    const after = Object.assign( {} , before , { enabled: !zone.enabled } );
    // One that was only on or off for a while goes back to what was left of it.
    const undo = async () => {
      if ( !zone.switch_at ) return this.send( zone.id , before );
      const left = Math.ceil( ( new Date( zone.switch_at ) - new Date() ) / 60000 );
      if ( left > 0 ) await Api.post( "/api/zones/" + zone.id + "/switch" , { enabled: zone.enabled , minutes: left } );
      return this.refresh();
    };
    try {
      await Undo.run( { label: I18n.get( "undo.zone_change" ) , do: () => this.send( zone.id , after ) , undo } );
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
    this.open( Object.assign( this.fresh() , { name: this.rows.length === 0 ? I18n.get( "zones.default_name" ) : "" } ) );
  },

  // What a new zone starts as.
  fresh() {
    return {
      id: "" , name: "" , shape: "circle",
      center: null , radius_m: Units.farToMeters( Units.metric ? 1 : 0.5 ) , points: [],
      mode: "hearing" , heard_above_db: 48 , lead_minutes: 3 , max_altitude_ft: 0 , elevation_ft: 0 , steady_only: true , steady_turn_seconds: 90 , steady_anyway_seconds: 0 , military_overhead: true , ignore_height: false , filter: ZoneFilter.of(),
      quiet_from: "" , quiet_to: "" , time_zone: "" , enabled: true , ...Ways.defaults(),
      alert_when: "any" , windows: [] , watch_minutes: 60 , watch_until: null,
      there_on: "enter" , there_distance_m: 61 , there_seconds: 10 , there_keep_gps: false,
    };
  },

  draftOf( zone ) {
    return Object.assign( { id: zone.id , center: zone.center , points: zone.points , device_id: zone.device_id , position: zone.position , watch_until: zone.watch_until } , this.settingsOf( zone ) );
  },

  edit( zone ) {
    this.open( this.draftOf( zone ) );
    this.lookAt( zone );
  },

  // Opens the map at a zone, to change where it is or only to look.
  async toMap( zone , change ) {
    Nav.show( "map" );
    if ( ZoneBar.on ) {
      await ZoneBar.pick( zone.id );
      const chosen = this.draft && this.draft.id === zone.id;
      if ( chosen && change && zone.shape !== "follow" ) ZoneBar.move( true );
      else if ( chosen && change ) ZoneBar.openMenu( "where" );
      return;
    }
    if ( change ) {
      this.edit( zone );
      return;
    }
    this.lookAt( zone );
    this.revealMap();
  },

  // How it alerts, in its row on the Alerts screen: all but where it is.
  async editAlerts( zone ) {
    // What was changed over the map may still be on its way.
    await ZoneBar.layOut();
    this.open( this.draftOf( zone ) , true );
    Dom.get( "zone-mode-" + zone.mode ).focus( { preventScroll: true } );
  },

  lookAt( zone ) {
    const shape = FlyoverMap.shapeOf( zone , this.position );
    if ( shape ) {
      // A circle has no bounds until it is on a map.
      shape.addTo( FlyoverMap.map );
      // Not animated: Leaflet ignores the fit to where it hears during that.
      FlyoverMap.map.fitBounds( shape.getBounds().pad( 0.5 ) , { maxZoom: 16 , animate: false } );
      shape.remove();
      FlyoverMap.fitHeard = true;
    }
  },

  open( draft , inList = false ) {
    this.inList = inList;
    this.cardHome();
    this.load( draft );
    if ( ZoneBar.on ) {
      ZoneBar.clean();
      this.drawDraft();
      this.paint();
      return;
    }
    this.showCard();
    this.paint();
    if ( inList ) this.rowOf( draft.id ).appendChild( Dom.get( "zone-form-card" ) );
    else FlyoverMap.map.invalidateSize();
    this.showStep( draft.id ? 0 : 1 );
  },

  showCard() {
    Dom.text( Dom.get( "zone-form-title" ) , I18n.get( this.inList ? "zones.alerts_button" : this.draft.id ? "zones.edit_title" : "zones.new_title" ) );
    Dom.show( Dom.get( "zone-form-card" ) , true );
    Dom.get( "map-panel" ).classList.toggle( "is-placing" , !this.inList );
  },

  // Puts a zone in the controls, wherever they are.
  load( draft ) {
    // A copy: dragging a corner must not move the saved row under it.
    this.draft = JSON.parse( JSON.stringify( draft ) );
    this.elevationTyped = false;
    this.nameTyped = draft.id !== "";
    Dom.get( "zone-name" ).value = draft.name;
    Dom.text( Dom.get( "zone-radius-label" ) , I18n.get( "zones.radius_label" ).replace( "{unit}" , Units.far() ) );
    Dom.get( "zone-radius" ).max = Units.round( Units.metersToFar( 80000 ) , 2 );
    Dom.get( "zone-radius" ).value = Units.round( Units.metersToFar( draft.radius_m ) , 2 );
    Dom.get( "zone-size" ).value = this.sizeSlot( draft.radius_m );
    Dom.get( "zone-mode-" + draft.mode ).checked = true;
    Dom.get( "zone-heard-db" ).value = draft.heard_above_db;
    Dom.get( "zone-heard" ).value = 110 - draft.heard_above_db;
    Dom.get( "zone-lead-minutes" ).value = draft.lead_minutes;
    Dom.get( "zone-lead" ).value = draft.lead_minutes;
    Dom.get( "zone-when" ).value = draft.alert_when;
    AlertTimes.fill( draft.windows );
    const hours = draft.watch_minutes >= 60 && draft.watch_minutes % 30 === 0;
    Dom.get( "zone-watch-length" ).value = hours ? draft.watch_minutes / 60 : draft.watch_minutes;
    Dom.get( "zone-watch-unit" ).value = hours ? "60" : "1";
    Dom.get( "zone-there-on" ).value = draft.there_on;
    Dom.text( Dom.get( "zone-there-distance-label" ) , I18n.get( "zones.there_distance_label" ).replace( "{unit}" , Units.near() ) );
    const distance = Dom.get( "zone-there-distance" );
    distance.min = Units.round( Math.ceil( Units.feetToNear( 10 / 0.3048 ) ) , 0 );
    distance.max = Units.round( Math.floor( Units.feetToNear( 5000 / 0.3048 ) ) , 0 );
    distance.value = Units.round( Units.feetToNear( draft.there_distance_m / 0.3048 ) , 0 );
    Dom.get( "zone-there-seconds" ).value = draft.there_seconds;
    Dom.get( "zone-there-gps" ).value = draft.there_keep_gps ? "keep" : "pause";
    Ways.fill( draft );
    Dom.text( Dom.get( "zone-ceiling-label" ) , I18n.get( "zones.ceiling_label" ).replace( "{unit}" , Units.near() ) );
    Dom.get( "zone-ceiling" ).value = draft.max_altitude_ft ? Units.round( Units.feetToNear( draft.max_altitude_ft ) , 0 ) : "";
    Dom.text( Dom.get( "zone-elevation-label" ) , I18n.get( "zones.elevation_label" ).replace( "{unit}" , Units.near() ) );
    Dom.get( "zone-elevation" ).value = Units.round( Units.feetToNear( draft.elevation_ft ) , 0 );
    Dom.get( "zone-steady" ).checked = draft.steady_only;
    Dom.get( "zone-military-overhead" ).checked = draft.military_overhead;
    Dom.get( "zone-ignore-height" ).checked = draft.ignore_height;
    ZoneFilter.fill( draft.filter );
    [ "turn" , "anyway" ].forEach( ( name ) => [ "" , "-seconds" ].forEach( ( end ) => { Dom.get( "zone-steady-" + name + end ).value = draft[ "steady_" + name + "_seconds" ]; } ) );
    Dom.get( "zone-quiet" ).checked = draft.quiet_from !== "";
    Dom.get( "zone-quiet-from" ).value = draft.quiet_from || "22:00";
    Dom.get( "zone-quiet-to" ).value = draft.quiet_to || "07:00";
    this.paintShape();
    this.paintForm();
    this.paintDrawing();
  },

  // Nothing is in the controls any more.
  drop() {
    this.draft = null;
    this.inList = false;
    FlyoverMap.fitHeard = false;
    this.layer.clearLayers();
    this.paintDrawing();
  },

  // The controls have moved between the toolbar and the form, wherever that is.
  relaid() {
    this.inList = false;
    this.cardHome();
    if ( this.draft ) {
      this.paintShape();
      this.paintForm();
    }
    if ( this.draft && !ZoneBar.on ) {
      this.showCard();
      this.showStep( this.draft.id ? 0 : 1 );
    } else {
      this.step = 0;
      Dom.show( Dom.get( "zone-form-card" ) , false );
      Dom.get( "map-panel" ).classList.remove( "is-placing" );
      this.paintDrawing();
      if ( this.draft ) this.drawDraft();
    }
    this.paint();
    // Hidden it has no size to measure; it is measured again when it opens.
    if ( FlyoverMap.showing() ) FlyoverMap.map.invalidateSize();
  },

  // The form's own place, beside the map.
  cardHome() {
    Dom.get( "zones-card" ).before( Dom.get( "zone-form-card" ) );
  },

  close() {
    if ( !this.draft ) {
      this.paint();
      return;
    }
    this.drop();
    if ( ZoneBar.on ) {
      ZoneBar.moving = false;
      ZoneBar.choose();
      this.paint();
      return;
    }
    this.cardHome();
    Dom.show( Dom.get( "zone-form-card" ) , false );
    Dom.get( "map-panel" ).classList.remove( "is-placing" );
    FlyoverMap.map.invalidateSize();
    this.paint();
  },

  // ---- the steps

  showStep( step ) {
    this.step = step;
    [ 1 , 2 , 3 ].forEach( ( each ) => Dom.show( Dom.get( "zone-step-" + each ) , step === 0 ? each > 1 || !this.inList : each === step ) );
    Dom.text( Dom.get( "zone-step-count" ) , step === 0 ? "" : I18n.get( "zones.step_count" ).replace( "{step}" , String( step ) ).replace( "{steps}" , String( this.steps ) ) );
    Dom.show( Dom.get( "zone-back" ) , step > 1 );
    Dom.show( Dom.get( "zone-next" ) , step > 0 && step < this.steps );
    Dom.show( Dom.get( "zone-save" ) , step === 0 || step === this.steps );
    this.paintDrawing();
    this.drawDraft();
    // Left open on the map while another screen is showing.
    if ( !this.inList && Nav.current() !== "map" ) return;
    // The map is under the hand only while placing; after that it is the
    // step that has to be in view.
    if ( step < 2 && !this.inList ) this.revealMap();
    // The row, so that the zone's name shows over its settings.
    else if ( this.inList ) Dom.reveal( this.rowOf( this.draft.id ) , "start" );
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
    if ( !this.draft || this.draft.shape === "follow" ) return false;
    return ZoneBar.on ? ZoneBar.moving || !this.draft.id : !this.inList && this.step < 2;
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

  // The first control with something wrong in it that applies.
  wrongIn( part ) {
    return Dom.all( "input" , part ).find( ( input ) => !input.closest( "[hidden]" ) && !input.checkValidity() );
  },

  // The form checks itself, a step at a time: the browser cannot point at a
  // field in a step that is not open.
  valid( part ) {
    const wrong = this.wrongIn( part );
    if ( !wrong ) return true;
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
    ZoneBar.paint();
  },

  paintShape() {
    const shape = this.draft.shape;
    // One that goes along with them is nowhere to get to.
    const there = Dom.get( "zone-when-there" );
    there.hidden = there.disabled = shape === "follow";
    if ( there.disabled && there.selected ) {
      Dom.get( "zone-when" ).value = "any";
      this.paintWhen();
    }
    // A zone in the toolbar moves only once that is asked for.
    const fixed = ZoneBar.on && this.draft.id !== "";
    Dom.show( Dom.get( "zone-draw-hint" ) , !ZoneBar.on || shape === "follow" );
    Dom.show( Dom.get( "zone-move" ) , fixed && shape !== "follow" );
    Dom.show( Dom.get( "zone-use-location" ) , shape === "circle" );
    Dom.text( Dom.get( "zone-draw-hint" ) , I18n.get( "zones.draw_" + shape ) );
    Dom.show( Dom.get( "zone-place-buttons" ) , shape === "circle" || ( fixed && shape === "polygon" ) );
    Dom.show( Dom.get( "zone-find-address" ) , shape === "circle" && !Dom.get( "places" ).hidden );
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

  // A slider and a number box for one setting. across turns one's value into
  // the other's.
  pair( slider_id , box_id , across ) {
    const [ slider , box ] = [ Dom.get( slider_id ) , Dom.get( box_id ) ];
    slider.addEventListener( "input" , () => {
      box.value = Units.round( across( Number( slider.value ) ) , 1 );
      this.paintForm();
    } );
    box.addEventListener( "input" , () => {
      if ( box.value !== "" ) slider.value = across( Number( box.value ) );
      this.paintForm();
    } );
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
      if ( ZoneBar.on && draft.id ) ZoneBar.move( true );
      const point = this.point( L.latLng( fix.coords.latitude , fix.coords.longitude ) );
      this.placed( point , "" );
      this.showDraft();
      FlyoverMap.fitHeard = true;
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
    ZoneBar.touched();
    this.lookUpElevation();
    this.revealMap();
  },

  mode() {
    return document.querySelector( "[name=zone-mode]:checked" ).value;
  },

  // How long the form says to watch for.
  watchMinutes() {
    return Math.round( Number( Dom.get( "zone-watch-length" ).value ) * Number( Dom.get( "zone-watch-unit" ).value ) );
  },

  // Whether saving the form starts a watch: not over one already running for
  // as long as it says.
  startsWatch() {
    return Dom.get( "zone-when" ).value === "started" && !( AlertTimes.watched( this.draft ) && this.draft.alert_when === "started" && this.draft.watch_minutes === this.watchMinutes() );
  },

  paintWhen() {
    const when = Dom.get( "zone-when" ).value;
    const length = Dom.get( "zone-watch-length" );
    Dom.show( Dom.get( "zone-windows" ) , when === "times" );
    Dom.show( Dom.get( "zone-watch-field" ) , when === "started" );
    Dom.show( Dom.get( "zone-there" ) , when === "there" );
    Dom.show( Dom.get( "zone-there-stay" ) , Dom.get( "zone-there-on" ).value === "arrive" );
    length.max = Dom.get( "zone-watch-unit" ).value === "60" ? "24" : "1440";
    length.min = Dom.get( "zone-watch-unit" ).value === "60" ? "0.25" : "1";
    // In the toolbar, choosing it starts nothing by itself.
    const saved = ZoneBar.on && this.draft.id !== "";
    const watched = AlertTimes.watched( this.draft );
    Dom.show( Dom.get( "zone-watch-buttons" ) , saved && when === "started" );
    Dom.show( Dom.get( "zone-watch-stop" ) , watched );
    if ( saved && when === "started" ) {
      Dom.text( Dom.get( "zone-when-help" ) , watched ? I18n.get( "zones.badge_watched" ).replace( "{time}" , () => AlertTimes.untilText( this.draft.watch_until ) ) : I18n.get( "zones.when_started_bar_help" ) );
      return;
    }
    Dom.text( Dom.get( "zone-when-help" ) , when === "started" && !this.startsWatch()
      ? I18n.get( "zones.when_running_help" ).replace( "{time}" , () => AlertTimes.untilText( this.draft.watch_until ) )
      : I18n.get( "zones.when_" + when + "_help" ) );
  },

  paintForm() {
    this.hearLater();
    this.paintWhen();
    Dom.show( Dom.get( "zone-heard-field" ) , this.mode() !== "overhead" );
    const db = Number( Dom.get( "zone-heard-db" ).value );
    const [ , word ] = [ [ 57 , "loud" ] , [ 51 , "clear" ] , [ 45 , "normal" ] , [ 39 , "faint" ] , [ -Infinity , "any" ] ].find( ( [ least ] ) => db >= least );
    Dom.text( Dom.get( "zone-heard-text" ) , I18n.get( "zones.heard_" + word ) );
    // The slider runs the other way from the level.
    Dom.get( "zone-heard" ).setAttribute( "aria-valuetext" , I18n.get( "zones.value_db" ).replace( "{count}" , String( db ) ) );
    Dom.show( Dom.get( "zone-quiet-times" ) , Dom.get( "zone-quiet" ).checked );
    Dom.all( "[data-zone-steady]" ).forEach( ( field ) => Dom.show( field , Dom.get( "zone-steady" ).checked ) );
    ZoneFilter.paint( this.mode() );
    ZoneBar.paintValues();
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
    ZoneBar.touched();
    if ( first ) {
      this.showDraft();
      FlyoverMap.fitHeard = true;
    }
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
    if ( wide < 60 || !map.getBounds().contains( bounds ) ) map.fitBounds( bounds.pad( 0.5 ) , { maxZoom: 16 , animate: false } );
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
      ZoneBar.touched();
      this.lookUpElevation();
    } );
    if ( onTap ) marker.on( "click" , onTap );
    marker.addTo( this.layer );
  },

  // ---- where it hears

  // Waiting for an answer, or just after one.
  hearing: false,
  hearAgain: false,
  hearEveryMs: 200,

  // The map draws where the zone in the form hears, while a slider or a corner
  // is still being dragged: one question at a time, and always one more for
  // how it was left.
  async hearLater() {
    this.hearAgain = true;
    if ( this.hearing ) return;
    this.hearing = true;
    try {
      while ( this.hearAgain ) {
        // After whatever else the same change does.
        await Promise.resolve();
        this.hearAgain = false;
        await FlyoverMap.drawHearable();
        await new Promise( ( resolve ) => window.setTimeout( resolve , this.hearEveryMs ) );
      }
    } finally {
      this.hearing = false;
    }
  },

  // What POST /api/zones/hearable/preview takes about the zone in the form, as
  // the form has it now. null when it has no place yet, hears nothing, or is off
  // and only looked at.
  hearingDraft() {
    const draft = this.draft;
    if ( !draft || this.mode() === "overhead" || App.viewOnly() ) return null;
    if ( ZoneBar.on && draft.id && !ZoneBar.changing() && !this.isOnNow( draft.id ) ) return null;
    if ( draft.shape === "circle" ? !draft.center : draft.shape === "polygon" && draft.points.length < 3 ) return null;
    const within = ( value , least , most ) => Math.min( most , Math.max( least , value ) );
    const asked = {
      shape: draft.shape , radius_m: within( draft.radius_m , 50 , 80000 ) , mode: this.mode(),
      heard_above_db: within( Number( Dom.get( "zone-heard-db" ).value ) , 20 , 90 ),
      ignore_height: Dom.get( "zone-ignore-height" ).checked,
      max_altitude_ft: within( Units.nearToFeet( Number( Dom.get( "zone-ceiling" ).value ) ) , 0 , 100000 ),
      elevation_ft: within( Units.nearToFeet( Number( Dom.get( "zone-elevation" ).value ) ) , -1500 , 30000 ),
    };
    if ( ZoneFilter.valid() ) asked.filter = ZoneFilter.read();
    if ( draft.shape === "circle" ) asked.center = draft.center;
    if ( draft.shape === "polygon" ) asked.points = draft.points;
    if ( draft.shape === "follow" && draft.device_id ) asked.device_id = draft.device_id;
    return asked;
  },

  drawDraft() {
    this.layer.clearLayers();
    this.hearLater();
    const draft = this.draft;
    // One that is only looked at is gray while it is off, as on the map.
    const off = ZoneBar.on && draft.id && !ZoneBar.moving && !this.isOnNow( draft.id );
    const style = { color: off ? "#6c7f80" : "#1f5fd6" , weight: 3 , fillOpacity: 0.2 , interactive: false };
    if ( draft.shape === "circle" && draft.center ) {
      const circle = L.circle( [ draft.center.lat , draft.center.lon ] , Object.assign( { radius: draft.radius_m } , style ) ).addTo( this.layer );
      this.handle( draft.center , ( point ) => {
        draft.center = point;
        circle.setLatLng( [ point.lat , point.lon ] );
        this.hearLater();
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
      this.hearLater();
    } , () => {
      draft.points.splice( index , 1 );
      this.drawDraft();
      ZoneBar.touched();
    } ) );
  },

  isOnNow( id ) {
    return this.rows.some( ( zone ) => zone.id === id && this.isOn( zone ) );
  },

  middle() {
    return this.middleOf( this.draft );
  },

  // The middle of a zone that stays in one place, null for none.
  middleOf( draft ) {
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
      if ( this.draft === draft && !this.elevationTyped ) {
        Dom.get( "zone-elevation" ).value = Units.round( Units.feetToNear( answer.elevation_ft ) , 0 );
        this.hearLater();
        ZoneBar.touched();
      }
    } catch ( error ) { /* typed by hand instead */ }
  },

  // The two numbers for turning aircraft. Switched off they are hidden and not
  // checked, so what is wrong with one leaves it as it was.
  readSteady() {
    const kept = ( name ) => {
      const box = Dom.get( "zone-steady-" + name + "-seconds" );
      return box.checkValidity() ? Number( box.value ) : this.draft[ "steady_" + name + "_seconds" ];
    };
    return { steady_turn_seconds: kept( "turn" ) , steady_anyway_seconds: kept( "anyway" ) };
  },

  // What counts as being there. What is hidden or wrong stays as it was.
  readThere() {
    const kept = ( id , field , across ) => {
      const box = Dom.get( id );
      return box.closest( "[hidden]" ) || !box.checkValidity() ? this.draft[ field ] : across( Number( box.value ) );
    };
    return {
      there_on: Dom.get( "zone-there-on" ).value,
      there_distance_m: kept( "zone-there-distance" , "there_distance_m" , ( value ) => Math.min( 5000 , Math.max( 10 , Units.nearToFeet( value ) * 0.3048 ) ) ),
      there_seconds: kept( "zone-there-seconds" , "there_seconds" , ( value ) => value ),
      there_keep_gps: Dom.get( "zone-there-gps" ).value === "keep",
    };
  },

  // What the controls say, apart from where the zone is.
  read() {
    const quiet = Dom.get( "zone-quiet" ).checked;
    const when = Dom.get( "zone-when" ).value;
    const windows = when === "times" ? AlertTimes.copy() : [];
    return {
      name: Dom.get( "zone-name" ).value.trim(),
      mode: this.mode(),
      heard_above_db: Number( Dom.get( "zone-heard-db" ).value ),
      lead_minutes: Number( Dom.get( "zone-lead-minutes" ).value ),
      max_altitude_ft: Units.nearToFeet( Number( Dom.get( "zone-ceiling" ).value ) ),
      elevation_ft: Units.nearToFeet( Number( Dom.get( "zone-elevation" ).value ) ),
      steady_only: Dom.get( "zone-steady" ).checked,
      military_overhead: Dom.get( "zone-military-overhead" ).checked,
      ignore_height: Dom.get( "zone-ignore-height" ).checked,
      filter: ZoneFilter.read(),
      ...this.readSteady(),
      ...Ways.read(),
      ...this.readThere(),
      quiet_from: quiet ? Dom.get( "zone-quiet-from" ).value : "",
      quiet_to: quiet ? Dom.get( "zone-quiet-to" ).value : "",
      alert_when: when,
      windows,
      watch_minutes: when === "started" ? this.watchMinutes() : this.draft.watch_minutes,
      time_zone: quiet || windows.length > 0 ? Intl.DateTimeFormat().resolvedOptions().timeZone : "",
    };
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
    if ( Dom.get( "zone-when" ).value === "times" && !AlertTimes.read() ) return;
    const starts = this.startsWatch();
    const inList = this.inList;
    const old = this.rows.find( ( zone ) => zone.id === draft.id );
    // The form has no place in it there, so one moved meanwhile stays moved.
    if ( inList ) [ "radius_m" , "center" , "points" ].forEach( ( field ) => { draft[ field ] = old[ field ]; } );
    // It may have switched itself over since the form was opened.
    if ( old ) draft.enabled = old.enabled;
    Object.assign( draft , this.read() );
    const settings = this.settingsOf( draft );
    // One that goes where this device goes. Not following yet, Follow.start
    // below ties it.
    if ( !draft.id && draft.shape === "follow" && Follow.zone() ) Object.assign( settings , { device_id: Follow.device() , device_name: Follow.zone().device_name } );
    try {
      const saved = await Api.post( "/api/zones" + ( draft.id ? "/" + draft.id : "" ) , settings );
      Undo.saved( event.target );
      ZoneBar.saves += 1;
      ZoneBar.remember( saved.id );
      // With the new one, for the toolbar to choose.
      if ( !old ) {
        this.rows = this.rows.concat( saved );
        // It is saved whether or not it gets on the map.
        await Maps.adopt( saved.id ).catch( ( error ) => App.showError( error.message ) );
      }
      this.close();
      let until = saved.watch_until;
      if ( starts ) until = await this.watch( saved.id , settings.watch_minutes );
      else await this.refresh();
      if ( inList ) this.focusRow( saved.id );
      if ( old ) {
        const before = this.settingsOf( old );
        Undo.record( { label: I18n.get( "undo.zone_change" ) , toast: true , undo: () => this.send( saved.id , before , old.watch_until ) , redo: () => this.send( saved.id , settings , until ) } );
      } else {
        Undo.record( { label: I18n.get( "undo.zone_add" ) , toast: true , undo: () => this.erase( saved.id ) , redo: () => this.restore( saved.id ) } );
      }
      // Changing how another device's zone alerts does not make this one follow.
      if ( !inList && settings.shape === "follow" && !Follow.on() ) Follow.start( false );
    } catch ( error ) {
      App.showError( error.message );
    }
  },
};
