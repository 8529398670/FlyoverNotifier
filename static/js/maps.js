// Saved maps: the picker over the map, the form that names one and says how
// its zones alert, and what each map's card on the Maps & zones screen says and
// does. The map itself is flyover_map.js, its zones and the cards zones.js.
//
// With no map chosen, every zone shows wherever the map is scrolled. With one
// chosen, only its own zones do, and new ones go in it.
//
// A chosen map has an address of its own in the address bar, /maps/<address>.
// Only its owner can open that until they share it; someone else's shared map
// opens in shared_map.js.
const Maps = {
  rows: [],
  // The chosen map's id, "" for none. The account keeps it, so all of a
  // person's devices show the same zones; synced is what the server last said
  // it was, null before it has. This browser only notes which map it showed
  // last, to tell when another device has chosen a new one.
  chosen: "",
  synced: null,
  storageKey: "map-chosen",
  // Choices on their way to the server, sent one after another.
  saving: 0,
  queue: Promise.resolve(),
  // Someone who may only look chooses for this page alone.
  readOnly: false,
  // Whether another device's choice waits for a form here to close.
  held: false,
  // The id of the map in the form, "" for a new one, null while it is closed.
  editing: null,

  init( me ) {
    this.readOnly = Boolean( me.viewing ) || me.role === "viewer";
    const asked = new URLSearchParams( window.location.search ).get( "map" );
    this.chosen = asked || "";
    // An alert's link opens its map where it was saved, once: a reload later
    // is back to where the map was left.
    this.linked = Boolean( asked );
    if ( asked ) window.history.replaceState( null , "" , window.location.pathname );
    Dom.get( "maps-select" ).addEventListener( "change" , ( event ) => this.choose( event.target.value ) );
    Dom.get( "maps-new" ).addEventListener( "click" , () => this.open( null ) );
    Dom.get( "maps-edit" ).addEventListener( "click" , () => this.open( this.current() ) );
    Dom.onPress( Dom.get( "maps-delete" ) , () => this.remove( this.current() ) );
    Dom.onSubmit( Dom.get( "maps-form" ) , ( event ) => this.onSave( event ) );
    Dom.get( "maps-cancel" ).addEventListener( "click" , () => this.close() );
    Dom.get( "maps-share" ).addEventListener( "click" , () => this.openShare( !this.sharing ) );
    Dom.onPress( Dom.get( "maps-share-start" ) , () => this.share( this.current() , true ) );
    Dom.onPress( Dom.get( "maps-share-stop" ) , () => this.share( this.current() , false ) );
    Dom.onPress( Dom.get( "maps-share-copy" ) , () => Dom.copy( Dom.get( "maps-share-link" ) ) );
    SharedMap.init();
    Dom.onPress( Dom.get( "maps-watch-go" ) , () => this.watch( this.current() , Number( Dom.get( "maps-watch-length" ).value ) ) );
    Dom.onPress( Dom.get( "maps-watch-stop" ) , () => this.watch( this.current() , 0 ) );
    Dom.get( "maps-watch-length" ).addEventListener( "change" , ( event ) => window.localStorage.setItem( this.lengthKey , event.target.value ) );
    AlertTimes.init( "maps" );
    Ways.init( "maps" );
    // Before the item's own click, for the reasons in Dom.rowMenu.
    const menu = Dom.get( "maps-new" ).closest( ".dropdown-menu" );
    const toggle = menu.parentElement.querySelector( "[data-bs-toggle]" );
    menu.addEventListener( "click" , () => {
      bootstrap.Dropdown.getOrCreateInstance( toggle ).hide();
      toggle.focus( { preventScroll: true } );
    } , true );
    [ "maps-when" , "maps-quiet" ].forEach( ( id ) => Dom.get( id ).addEventListener( "change" , () => this.paintForm() ) );
  },

  // Zones.refresh loads and paints both.
  take( payload ) {
    this.rows = payload.maps;
    const first = this.synced === null;
    if ( first ) {
      this.synced = payload.chosen_map_id;
      // The map an alert's link names is a choice like any other.
      if ( this.current() ) this.remember( this.chosen );
      else this.adopt( this.synced );
    } else if ( payload.chosen_map_id !== this.synced && this.saving === 0 ) {
      // Another device chose. A form that is open here is left alone first.
      this.held = Boolean( Zones.draft ) || this.editing !== null;
      if ( !this.held ) {
        this.synced = payload.chosen_map_id;
        this.adopt( this.synced );
      }
    }
    if ( this.chosen && !this.current() ) this.note( "" );
  },

  // A form closed: what another device chose meanwhile can show now.
  release() {
    if ( !this.held || Zones.draft || this.editing !== null ) return;
    this.held = false;
    Zones.refresh().catch( () => {} );
  },

  // Shows the map the account has chosen, and moves there when it is not the
  // one this browser showed last.
  adopt( id ) {
    const moved = id !== ( window.localStorage.getItem( this.storageKey ) || "" );
    this.note( id );
    this.sharing = false;
    if ( !moved || !this.current() ) return;
    if ( !FlyoverMap.fitted ) this.linked = true;
    else if ( SharedMap.address === "" ) this.show( this.current() );
  },

  find( id ) {
    return this.rows.find( ( row ) => row.id === id ) || null;
  },

  current() {
    return this.find( this.chosen );
  },

  note( id ) {
    this.chosen = id;
    window.localStorage.setItem( this.storageKey , id );
  },

  // Chooses it here and on the person's other devices.
  remember( id ) {
    this.note( id );
    if ( this.readOnly || ( this.saving === 0 && id === this.synced ) ) return;
    this.saving++;
    this.queue = this.queue.then( async () => {
      try {
        await Api.post( "/api/chosen-map" , { map_id: id } );
        this.synced = id;
      } catch ( error ) {
        App.showError( error.message );
      } finally { this.saving--; }
    } );
  },

  // ---- addresses

  prefix: "/maps/",

  // The address in the address bar, "" when it names no map.
  addressed() {
    const path = Nav.clean( window.location.pathname );
    if ( !path.startsWith( this.prefix ) ) return "";
    try {
      return decodeURIComponent( path.slice( this.prefix.length ) );
    } catch ( error ) { return ""; }
  },

  // Opens the map the address bar names: one of theirs, or a shared one.
  followAddress() {
    const address = this.addressed();
    const row = this.rows.find( ( each ) => each.address === address );
    if ( address !== "" && !row ) {
      SharedMap.open( address );
      return;
    }
    SharedMap.leave();
    if ( !row ) return;
    // A page the browser brought back still has the address of the map it
    // showed, which is no choice: another device may have chosen since.
    if ( !FlyoverMap.fitted && row.id !== this.chosen && this.restored() ) return;
    this.linked = true;
    if ( row.id !== this.chosen ) this.choose( row.id );
  },

  // Whether this page was reloaded or gone back to, not opened from a link.
  restored() {
    const entry = window.performance.getEntriesByType( "navigation" )[ 0 ];
    return Boolean( entry ) && entry.type !== "navigate";
  },

  // The address bar names the chosen map, so a reload or a bookmark opens it.
  // Not before the address it came with was followed.
  paintAddress() {
    if ( !FlyoverMap.fitted || SharedMap.address !== "" || !Dom.get( "map-panel" ).classList.contains( "view-active" ) ) return;
    const row = this.current();
    const path = row ? this.prefix + row.address : Nav.pathOf( "map" );
    if ( window.location.pathname !== path ) window.history.replaceState( null , "" , path );
  },

  // ---- sharing

  sharing: false,

  openShare( open ) {
    this.sharing = open;
    this.paintShare();
    if ( open ) Dom.reveal( Dom.get( "maps-share-box" ) );
  },

  paintShare() {
    const row = this.current();
    const open = this.sharing && Boolean( row );
    Dom.show( Dom.get( "maps-share" ) , Boolean( row ) );
    Dom.get( "maps-share" ).setAttribute( "aria-expanded" , String( open ) );
    Dom.show( Dom.get( "maps-share-box" ) , open );
    if ( !row ) return;
    Dom.text( Dom.get( "maps-share-label" ) , I18n.get( row.shared ? "maps.shared_button" : "maps.share_button" ) );
    Dom.text( Dom.get( "maps-share-text" ) , I18n.get( row.shared ? "maps.share_on" : "maps.share_off" ) );
    Dom.text( Dom.get( "maps-share-link" ) , window.location.origin + this.prefix + row.address );
    Dom.show( Dom.get( "maps-share-with-link" ) , row.shared );
    Dom.show( Dom.get( "maps-share-start" ) , !row.shared );
    Dom.show( Dom.get( "maps-share-stop" ) , row.shared );
  },

  async share( row , shared ) {
    const set = async ( value ) => {
      await Api.post( "/api/maps/" + row.id + "/share" , { shared: value } );
      await Zones.refresh();
    };
    try {
      await Undo.run( { label: I18n.get( shared ? "undo.map_share" : "undo.map_unshare" ) , do: () => set( shared ) , undo: () => set( !shared ) } );
    } catch ( error ) { App.showError( error.message ); }
  },

  // ---- watching for a while

  lengthKey: "map-watch-minutes",
  lengths: [ 15 , 30 , 45 , 60 , 90 , 120 , 180 , 240 , 360 , 480 , 720 , 1440 ],
  watchTimer: 0,

  // row is a map or a zone.
  watched( row ) {
    return Boolean( row.watch_until ) && new Date( row.watch_until ) > new Date();
  },

  lengthText( minutes ) {
    if ( minutes < 60 || minutes % 30 !== 0 ) return I18n.get( "maps.watch_minutes" ).replace( "{count}" , String( minutes ) );
    if ( minutes === 60 ) return I18n.get( "maps.watch_hour" );
    return I18n.get( "maps.watch_hours" ).replace( "{count}" , ( minutes / 60 ).toLocaleString() );
  },

  // 0 is Sunday. 2026-01-04 was one.
  dayName( day , length = "short" ) {
    return new Date( Date.UTC( 2026 , 0 , 4 + day ) ).toLocaleDateString( undefined , { weekday: length , timeZone: "UTC" } );
  },

  untilText( value ) {
    const until = new Date( value );
    const options = { hour: "numeric" , minute: "2-digit" };
    if ( until.toDateString() !== new Date().toDateString() ) options.weekday = "short";
    return until.toLocaleTimeString( [] , options );
  },

  watchText( row , zones ) {
    if ( zones.length === 0 ) return I18n.get( "maps.watch_no_zones" );
    if ( this.watched( row ) ) return I18n.get( "maps.watch_on" ).replace( "{time}" , () => this.untilText( row.watch_until ) );
    let line = I18n.get( "maps.watch_off" );
    if ( row.alerts ) line = row.windows.length === 0 ? I18n.get( "maps.watch_always" ) : I18n.get( "maps.watch_times" ).replace( "{times}" , () => AlertTimes.summary( row.windows ) );
    return zones.some( ( zone ) => zone.alert_when !== "" ) ? line + " " + I18n.get( "maps.watch_own" ) : line;
  },

  // A map that always alerts has nothing to start.
  starts( row ) {
    return !row.alerts || row.windows.length > 0;
  },

  // How long this browser last watched a map for.
  lastLength() {
    const last = Number( window.localStorage.getItem( this.lengthKey ) );
    return this.lengths.includes( last ) ? last : 60;
  },

  paintWatch() {
    window.clearTimeout( this.watchTimer );
    const row = this.current();
    const on = Boolean( row ) && this.watched( row );
    const starts = Boolean( row ) && this.starts( row );
    Dom.show( Dom.get( "maps-watch" ) , on || starts );
    if ( !on && !starts ) return;
    const zones = Zones.rows.filter( ( zone ) => zone.map_id === row.id && zone.enabled );
    Dom.get( "maps-watch" ).classList.toggle( "alert-success" , on && zones.length > 0 );
    Dom.get( "maps-watch" ).classList.toggle( "alert-secondary" , !on || zones.length === 0 );
    Dom.text( Dom.get( "maps-watch-text" ) , this.watchText( row , zones ) );
    Dom.show( Dom.get( "maps-watch-start" ) , !on && zones.length > 0 );
    Dom.show( Dom.get( "maps-watch-stop" ) , on );
    const select = Dom.get( "maps-watch-length" );
    if ( select.options.length === 0 ) {
      select.replaceChildren( ...this.lengths.map( ( minutes ) => Dom.el( "option" , { text: this.lengthText( minutes ) , attrs: { value: String( minutes ) } } ) ) );
      select.value = String( this.lastLength() );
    }
    // It ends by itself, so the page says so then.
    if ( on ) this.watchTimer = window.setTimeout( () => Zones.paint() , new Date( row.watch_until ) - new Date() + 500 );
  },

  // Watches a map for that many minutes from now; 0 stops.
  async watch( row , minutes ) {
    if ( !row ) return;
    try {
      await Api.post( "/api/maps/" + row.id + "/watch" , { minutes } );
      await Zones.refresh();
    } catch ( error ) { App.showError( error.message ); }
  },

  // Whether a zone belongs on the map as it is now.
  holds( zone ) {
    return !this.current() || zone.map_id === this.chosen;
  },

  choose( id ) {
    this.remember( id );
    this.sharing = false;
    Zones.close();
    this.close();
    if ( this.current() ) this.show( this.current() );
    FlyoverMap.poll();
  },

  // Whether a place is in the view the map was saved with, however far the map
  // has been scrolled since.
  covers( row , center ) {
    const map = FlyoverMap.map;
    const middle = map.project( [ row.center.lat , row.center.lon ] , row.zoom );
    const half = map.getSize().divideBy( 2 );
    return L.latLngBounds( map.unproject( middle.subtract( half ) , row.zoom ) , map.unproject( middle.add( half ) , row.zoom ) ).contains( [ center.lat , center.lon ] );
  },

  show( row ) {
    FlyoverMap.map.setView( [ row.center.lat , row.center.lon ] , row.zoom );
  },

  paint() {
    const option = ( value , text ) => Dom.el( "option" , { text , attrs: { value } } );
    const select = Dom.get( "maps-select" );
    select.replaceChildren( option( "" , I18n.get( "maps.none" ) ) , ...this.rows.map( ( row ) => option( row.id , row.name ) ) );
    select.value = this.chosen;
    const row = this.current();
    Dom.show( Dom.get( "maps-edit" ) , Boolean( row ) );
    Dom.show( Dom.get( "maps-delete" ) , Boolean( row ) );
    Dom.text( Dom.get( "zones-heading" ) , row ? I18n.get( "maps.zones_heading" ).replace( "{map}" , () => row.name ) : I18n.get( "zones.list_heading" ) );
    Dom.text( Dom.get( "maps-summary" ) , row ? this.summary( row ) : "" );
    Dom.show( Dom.get( "maps-summary" ) , Boolean( row ) );
    this.paintWatch();
    this.paintShare();
    this.paintAddress();
  },

  // How a map's zones alert, in a line.
  summary( row ) {
    const silent = !Ways.names.some( ( name ) => row[ name ] );
    const line = silent ? I18n.get( "maps.summary_silent" ) : I18n.get( "maps.summary_on" ).replace( "{ways}" , Ways.summary( row ) );
    if ( !row.quiet_from ) return line;
    return line + " " + I18n.get( "maps.summary_quiet" ).replace( "{from}" , row.quiet_from ).replace( "{to}" , row.quiet_to );
  },

  // ---- its card on the Maps & zones screen

  // Opens the Map screen with this map chosen.
  goTo( row ) {
    Nav.show( "map" );
    if ( row.id === this.chosen ) this.show( row );
    else this.choose( row.id );
  },

  // What a card says over its zones. zones is all the map has.
  cardHead( row , zones ) {
    const on = zones.filter( ( zone ) => zone.enabled );
    const button = ( text , look , click ) => Dom.el( "button" , { class: "btn btn-sm " + look , text , attrs: { type: "button" } , on: { click } } );
    const title = Dom.el( "div" , { class: "d-flex flex-wrap align-items-center gap-2 mb-1" , children: [
      Dom.el( "h3" , { class: "card-title text-break mb-0" , text: row.name } ),
      row.shared && Dom.badge( I18n.get( "maps.shared_button" ) , "info" ),
    ].filter( Boolean ) } );
    const status = zones.length === 0 ? I18n.get( "maps.card_empty" ) : this.watchText( row , on ) + " " + this.summary( row );
    const watched = this.watched( row );
    const length = this.lastLength();
    const actions = Dom.rowActions( row.name , [
      watched && button( I18n.get( "maps.watch_stop" ) , "btn-outline-danger" , () => this.watch( row , 0 ) ),
      !watched && this.starts( row ) && on.length > 0 && button( I18n.get( "zones.watch_go" ).replace( "{length}" , () => this.lengthText( length ) ) , "btn-success" , () => this.watch( row , length ) ),
      button( I18n.get( "zones.add_button" ) , "btn-outline-primary" , () => {
        this.goTo( row );
        // One already being made in this map is carried on with.
        if ( !Zones.draft ) Zones.add();
      } ),
      button( I18n.get( "maps.edit_button" ) , "btn-outline-secondary" , () => {
        this.goTo( row );
        this.open( row );
      } ),
      button( I18n.get( row.shared ? "maps.shared_button" : "maps.share_button" ) , "btn-outline-secondary" , () => {
        this.goTo( row );
        this.openShare( true );
      } ),
      button( I18n.get( "maps.delete_button" ) , "btn-outline-danger" , () => this.remove( row ) ),
    ] , 3 );
    actions.setAttribute( "data-write" , "" );
    return [
      title,
      Dom.el( "p" , { class: "small text-body-secondary mb-2" , text: status } ),
      // Apart from the others, which someone who may only look does not get.
      Dom.el( "div" , { class: "d-flex flex-wrap gap-2" , children: [ button( I18n.get( "maps.open_button" ) , "btn-outline-secondary" , () => this.goTo( row ) ) , actions ] } ),
    ];
  },

  // ---- the form

  // Zones in no map that are in sight, which a new map can take in.
  loose() {
    const bounds = FlyoverMap.map.getBounds();
    return Zones.rows.filter( ( zone ) => {
      if ( this.find( zone.map_id ) ) return false;
      const shape = FlyoverMap.shapeOf( zone , Zones.position );
      if ( !shape ) return false;
      // A circle has no bounds until it is on a map.
      shape.addTo( FlyoverMap.map );
      const seen = bounds.intersects( shape.getBounds() );
      shape.remove();
      return seen;
    } );
  },

  // row is a saved map, or null for a new one.
  open( row ) {
    Zones.close();
    this.editing = row ? row.id : "";
    const start = row || { name: Places.nameInSight() , alerts: true , windows: [] , ...Ways.defaults() , quiet_from: "" , quiet_to: "" };
    Dom.text( Dom.get( "maps-form-title" ) , I18n.get( row ? "maps.edit_title" : "maps.new_title" ) );
    Dom.get( "maps-name" ).value = start.name;
    Dom.get( "maps-when" ).value = !start.alerts ? "started" : start.windows.length > 0 ? "times" : "any";
    AlertTimes.fill( "maps" , start.alerts ? start.windows : [] );
    Ways.fill( "maps" , start );
    Dom.get( "maps-quiet" ).checked = start.quiet_from !== "";
    Dom.get( "maps-quiet-from" ).value = start.quiet_from || "22:00";
    Dom.get( "maps-quiet-to" ).value = start.quiet_to || "07:00";
    Dom.show( Dom.get( "maps-view-field" ) , Boolean( row ) );
    Dom.get( "maps-view" ).checked = false;
    this.adopting = row ? [] : this.loose();
    Dom.show( Dom.get( "maps-adopt-field" ) , this.adopting.length > 0 );
    Dom.get( "maps-adopt" ).checked = true;
    Dom.text( Dom.get( "maps-adopt-label" ) , I18n.get( "maps.adopt_label" ).replace( "{zones}" , () => this.adopting.map( ( zone ) => zone.name ).join( ", " ) ) );
    Dom.show( Dom.get( "maps-form-card" ) , true );
    this.paintForm();
    Dom.reveal( Dom.get( "maps-form-card" ) );
    Dom.get( "maps-name" ).focus( { preventScroll: true } );
  },

  close() {
    this.editing = null;
    Dom.show( Dom.get( "maps-form-card" ) , false );
    this.release();
  },

  paintForm() {
    const when = Dom.get( "maps-when" ).value;
    Dom.text( Dom.get( "maps-when-help" ) , I18n.get( "maps.when_" + when + "_help" ) );
    Dom.show( Dom.get( "maps-windows" ) , when === "times" );
    Dom.show( Dom.get( "maps-quiet-times" ) , Dom.get( "maps-quiet" ).checked );
  },

  settingsOf( row ) {
    const settings = {};
    [ "name" , "center" , "zoom" , "alerts" , "windows" , "push" , "pushover" , "ipb" , "urgency" , "sound" , "quiet_from" , "quiet_to" , "time_zone" ].forEach( ( field ) => { settings[ field ] = row[ field ]; } );
    return settings;
  },

  async send( id , settings ) {
    const saved = await Api.post( "/api/maps" + ( id ? "/" + id : "" ) , settings );
    if ( !id ) this.remember( saved.id );
    await Zones.refresh();
    return saved;
  },

  // Undoes erase. choose is whether to open the map too.
  async putBack( id , choose = true ) {
    await Api.post( "/api/maps/" + id + "/restore" );
    if ( choose ) this.remember( id );
    await Zones.refresh();
  },

  async erase( id , body ) {
    await Api.post( "/api/maps/" + id + "/delete" , body );
    await Zones.refresh();
  },

  async onSave( event ) {
    event.preventDefault();
    const old = this.find( this.editing );
    const quiet = Dom.get( "maps-quiet" ).checked;
    const when = Dom.get( "maps-when" ).value;
    const windows = when === "times" ? AlertTimes.read( "maps" ) : [];
    if ( !windows ) return;
    const settings = {
      name: Dom.get( "maps-name" ).value.trim(),
      alerts: when !== "started",
      windows,
      ...Ways.read( "maps" ),
      quiet_from: quiet ? Dom.get( "maps-quiet-from" ).value : "",
      quiet_to: quiet ? Dom.get( "maps-quiet-to" ).value : "",
      time_zone: quiet || windows.length > 0 ? Intl.DateTimeFormat().resolvedOptions().timeZone : "",
    };
    if ( old && !Dom.get( "maps-view" ).checked ) Object.assign( settings , { center: old.center , zoom: old.zoom } );
    else Object.assign( settings , { center: Zones.point( FlyoverMap.map.getCenter() ) , zoom: FlyoverMap.map.getZoom() } );
    try {
      if ( old ) {
        const before = this.settingsOf( old );
        await this.send( old.id , settings );
        Undo.record( { label: I18n.get( "undo.map_change" ) , toast: true , undo: () => this.send( old.id , before ) , redo: () => this.send( old.id , settings ) } );
      } else {
        const body = Object.assign( {} , settings );
        if ( Dom.get( "maps-adopt" ).checked && this.adopting.length > 0 ) body.zone_ids = this.adopting.map( ( zone ) => zone.id );
        let saved = await this.send( "" , body );
        // Undone, the zones it took in are put back where they were.
        Undo.record( {
          label: I18n.get( "undo.map_add" ) , toast: true,
          undo: () => this.erase( saved.id , { keep_zones: true } ),
          redo: async () => { saved = await this.send( "" , body ); },
        } );
      }
      Undo.saved( event.target );
      this.close();
    } catch ( error ) { App.showError( error.message ); }
  },

  async remove( row ) {
    if ( !row ) return;
    const chosen = row.id === this.chosen;
    this.close();
    Zones.close();
    try {
      await Undo.run( {
        label: I18n.get( Zones.rows.some( ( zone ) => zone.map_id === row.id ) ? "undo.map_delete_zones" : "undo.map_delete" ) , toast: true,
        do: () => this.erase( row.id ),
        undo: () => this.putBack( row.id , chosen ),
      } );
    } catch ( error ) { App.showError( error.message ); }
  },
};
