// Saved maps: named views of the Map screen, each with some of the person's
// zones and plane alerts on it. A map only picks what to show. The zones and
// alerts are the account's, can be on several maps, and alert the same whatever
// map they are on.
//
// /map is Everything, which is always there, and /m/<ending> one saved map: the
// path says which is open, as for any screen (nav.js). Someone else's map is
// shared_map.js.
const Maps = {
  rows: [],
  max: 0,
  // The panel beside the map is open.
  editing: false,
  // The map the controls were last painted for.
  shown: "",

  async init() {
    Dom.get( "maps-new" ).addEventListener( "click" , () => this.add() );
    Dom.get( "map-edit" ).addEventListener( "click" , () => this.edit( !this.editing ) );
    Dom.get( "map-edit-close" ).addEventListener( "click" , () => this.edit( false ) );
    Dom.get( "map-copy" ).addEventListener( "click" , () => Dom.copy( Dom.get( "map-link" ) ) );
    Dom.get( "map-link-copy" ).addEventListener( "click" , () => Dom.copy( Dom.get( "map-link" ) ) );
    Dom.onSubmit( Dom.get( "map-name-form" ) , async ( event ) => {
      event.preventDefault();
      const name = Dom.get( "map-name" ).value.trim();
      if ( name && name !== this.now().name ) await this.change( { name } );
      Undo.saved( event.target );
    } );
    Dom.onPress( Dom.get( "map-view" ) , async () => {
      if ( await this.change( { view: this.viewNow() } ) ) Dom.toast( I18n.get( "maps.view_saved" ) , "ok" );
    } );
    Dom.all( "[name=map-access]" ).forEach( ( input ) => input.addEventListener( "change" , () => this.share( { access: input.value } ) ) );
    Dom.onSubmit( Dom.get( "map-ending-form" ) , async ( event ) => {
      event.preventDefault();
      if ( await this.share( { ending: Dom.get( "map-ending" ).value.trim() || this.now().ending } ) ) Undo.saved( event.target );
    } );
    Dom.onPress( Dom.get( "map-ending-random" ) , async () => {
      if ( await Dom.confirm( I18n.get( "maps.ending_confirm" ) ) ) await this.share( { ending: "" } );
    } );
    Dom.onPress( Dom.get( "map-delete" ) , () => this.remove() );
    // Another map may have been opened, or the same one left.
    window.addEventListener( "nav" , ( event ) => { if ( event.detail.screen === "map" ) this.opened(); } );
    [ "map" , "alerts" ].forEach( ( screen ) => Changes.watch( "saved_maps" , { screen , refresh: () => this.refresh() } ) );
    await this.load();
  },

  async load() {
    const payload = await Api.request( "/api/saved-maps" );
    this.rows = payload.maps;
    this.max = payload.max;
  },

  async refresh() {
    await this.load();
    this.changed();
  },

  // ---- which one is open

  // The ending in a path like /m/abc, else "".
  endingIn( path ) {
    const match = /^\/m\/([^/]+)\/?$/.exec( path );
    return match ? match[ 1 ] : "";
  },

  at( path ) {
    const ending = this.endingIn( path );
    return ending ? this.rows.find( ( map ) => map.ending === ending ) || null : null;
  },

  // The map that is open, null for Everything.
  now() {
    return this.at( window.location.pathname );
  },

  id() {
    const map = this.now();
    return map ? map.id : "";
  },

  // The zones on the map that is open: all of them on Everything.
  zones() {
    const map = this.now();
    return map ? Zones.rows.filter( ( zone ) => map.zone_ids.includes( zone.id ) ) : Zones.rows;
  },

  async opened() {
    const moved = this.shown !== this.id();
    if ( moved ) this.editing = this.editing && this.id() !== "";
    this.shown = this.id();
    this.paint();
    if ( !moved ) return;
    // What was changed on the map before may still be on its way.
    await ZoneBar.flush();
    ZoneBar.sync();
    Zones.paint();
  },

  // Something about the maps is different: everything that shows them.
  changed() {
    // The one that was open is gone.
    if ( Nav.current() !== "map" && this.endingIn( window.location.pathname ) ) {
      Nav.go( "/map" );
      return;
    }
    this.paint();
    ZoneBar.sync();
    Zones.paint();
    AlertsPage.filter();
    FlyoverMap.drawAirports();
    FlyoverMap.poll();
  },

  // An answer with one map as it is now.
  take( saved ) {
    const old = this.rows.find( ( map ) => map.id === saved.id );
    const open = Boolean( old ) && this.id() === saved.id;
    this.rows = this.rows.filter( ( map ) => map.id !== saved.id ).concat( saved ).sort( ( a , b ) => a.name.localeCompare( b.name ) );
    // Its address changed under it.
    if ( open && old.ending !== saved.ending ) window.history.replaceState( null , "" , saved.path );
    this.changed();
  },

  // ---- making, changing and deleting

  // The part of the world in sight.
  viewNow() {
    return FlyoverMap.box();
  },

  settingsOf( map ) {
    return { name: map.name , view: map.view , zone_ids: map.zone_ids , plane_alert_ids: map.plane_alert_ids };
  },

  async add() {
    const view = this.viewNow();
    const made = await Dom.form( {
      title: I18n.get( "maps.new_title" ),
      submit: I18n.get( "maps.new_save" ),
      fields: [ { name: "name" , label: I18n.get( "maps.name_label" ) , maxLength: 80 , required: true } ],
      save: ( values ) => Api.post( "/api/saved-maps" , { name: values.name , view , zone_ids: [] , plane_alert_ids: [] } ),
    } );
    if ( !made ) return;
    this.take( made );
    this.editing = true;
    Nav.go( made.path );
    Dom.reveal( Dom.get( "map-edit-card" ) );
    Undo.record( { label: I18n.get( "undo.map_add" ) , toast: true , undo: () => this.erase( made.id ) , redo: () => this.restore( made.id ) } );
  },

  async send( id , settings ) {
    this.take( await Api.post( "/api/saved-maps/" + id , settings ) );
  },

  // Changes the open map. Answers whether it was saved.
  async change( changes ) {
    const map = this.now();
    const before = this.settingsOf( map );
    const after = Object.assign( {} , before , changes );
    try {
      await Undo.run( { label: I18n.get( "undo.map_change" ) , do: () => this.send( map.id , after ) , undo: () => this.send( map.id , before ) } );
      return true;
    } catch ( error ) {
      App.showError( error.message );
      this.paint();
      return false;
    }
  },

  // item is { zone_id } or { plane_alert_id }.
  async put( map_id , item , on ) {
    this.take( await Api.post( "/api/saved-maps/" + map_id + "/items" , Object.assign( { on } , item ) ) );
  },

  async tick( map_id , item , on ) {
    try {
      await Undo.run( { label: I18n.get( "undo.map_change" ) , do: () => this.put( map_id , item , on ) , undo: () => this.put( map_id , item , !on ) } );
    } catch ( error ) {
      App.showError( error.message );
      this.changed();
    }
  },

  // A zone just made goes on the map that is open.
  async adopt( zone_id ) {
    const map = this.now();
    if ( map ) this.take( await Api.post( "/api/saved-maps/" + map.id + "/items" , { zone_id , on: true } ) );
  },

  async sendLink( id , link ) {
    this.take( await Api.post( "/api/saved-maps/" + id + "/link" , link ) );
  },

  async share( changes ) {
    const map = this.now();
    const before = { access: map.access , ending: map.ending };
    try {
      await this.sendLink( map.id , Object.assign( {} , before , changes ) );
      // By name, so that doing it again brings back the same address.
      const now = this.rows.find( ( each ) => each.id === map.id );
      const after = { access: now.access , ending: now.ending };
      Undo.record( { label: I18n.get( "undo.map_share" ) , undo: () => this.sendLink( map.id , before ) , redo: () => this.sendLink( map.id , after ) } );
      return true;
    } catch ( error ) {
      App.showError( error.message );
      this.paint();
      return false;
    }
  },

  async erase( id ) {
    const open = this.id() === id;
    await Api.post( "/api/saved-maps/" + id + "/delete" );
    await this.load();
    if ( open ) Nav.go( "/map" );
    else this.changed();
  },

  async restore( id ) {
    await Api.post( "/api/saved-maps/" + id + "/restore" );
    await this.refresh();
  },

  async remove() {
    const map = this.now();
    try {
      await Undo.run( { label: I18n.get( "undo.map_delete" ) , toast: true , do: () => this.erase( map.id ) , undo: () => this.restore( map.id ) } );
    } catch ( error ) { App.showError( error.message ); }
  },

  // ---- showing it

  edit( open ) {
    this.editing = open;
    this.paint();
    if ( open ) Dom.reveal( Dom.get( "map-edit-card" ) );
    else Dom.get( "map-edit" ).focus( { preventScroll: true } );
  },

  paint() {
    const map = this.now();
    Dom.text( Dom.get( "maps-pick-name" ) , map ? map.name : I18n.get( "maps.everything" ) );
    const link = ( path , text , note , chosen ) => {
      const made = Dom.el( "a" , { class: "dropdown-item d-flex" + ( chosen ? " active" : "" ) , attrs: { href: path } , children: [
        Dom.el( "span" , { class: "me-auto text-truncate" , text } ),
        note && Dom.el( "span" , { class: "small ms-3" , text: note } ),
      ].filter( Boolean ) } );
      if ( chosen ) made.setAttribute( "aria-current" , "true" );
      return Dom.el( "li" , { children: [ made ] } );
    };
    Dom.swap( Dom.get( "maps-pick-list" ) ,
      link( "/map" , I18n.get( "maps.everything" ) , "" , !map ),
      ...this.rows.map( ( each ) => link( each.path , each.name , each.access === "private" ? "" : I18n.get( "maps.badge_" + each.access ) , each === map ) ) );
    Dom.show( Dom.get( "maps-new" ) , this.rows.length < this.max );
    Dom.show( Dom.get( "map-edit" ) , Boolean( map ) );
    Dom.get( "map-edit" ).setAttribute( "aria-expanded" , String( this.editing ) );
    Dom.show( Dom.get( "map-copy" ) , Boolean( map ) && map.access !== "private" );
    Dom.show( Dom.get( "map-access-badge" ) , Boolean( map ) );
    if ( map ) Dom.text( Dom.get( "map-access-badge" ) , I18n.get( "maps.badge_" + map.access ) );
    Dom.show( Dom.get( "map-edit-card" ) , Boolean( map ) && this.editing );
    if ( map ) this.paintEdit( map );
  },

  paintEdit( map ) {
    const typing = ( id , value ) => { if ( document.activeElement !== Dom.get( id ) ) Dom.get( id ).value = value; };
    typing( "map-name" , map.name );
    typing( "map-ending" , map.ending );
    Dom.get( "map-access-" + map.access ).checked = true;
    Dom.text( Dom.get( "map-link" ) , window.location.origin + map.path );
    Dom.show( Dom.get( "map-link-row" ) , map.access !== "private" );
    // A random one has capitals in it, which one that was typed never has.
    Dom.show( Dom.get( "map-ending-note" ) , map.access === "anyone" && /^[a-z0-9-]+$/.test( map.ending ) );
    const here = Zones.rows.filter( ( zone ) => map.zone_ids.includes( zone.id ) );
    const seen = here.filter( ( zone ) => zone.shape !== "follow" ).map( ( zone ) => zone.name );
    Dom.text( Dom.get( "map-share-note" ) , seen.length === 0 ? I18n.get( "maps.share_note_none" ) : I18n.get( "maps.share_note" ).replace( "{zones}" , () => seen.join( ", " ) ) );
    Dom.show( Dom.get( "map-share-note" ) , map.access !== "private" );
    this.paintTicks( map , "map-zones" , Zones.rows , map.zone_ids , "zone_id" , ( zone ) => zone.shape === "follow" ? I18n.get( "maps.follow_note" ) : "" );
    this.paintTicks( map , "map-planes" , PlaneAlerts.rows , map.plane_alert_ids , "plane_alert_id" , () => "" );
  },

  paintTicks( map , holder_id , rows , ids , field , note ) {
    const holder = Dom.get( holder_id );
    Dom.show( Dom.get( holder_id + "-empty" ) , rows.length === 0 );
    // Made again only when it is different, or the focus would be lost.
    const key = JSON.stringify( [ map.id , rows.map( ( row ) => [ row.id , row.name , note( row ) ] ) ] );
    if ( holder.made !== key ) {
      holder.made = key;
      holder.replaceChildren( ...rows.map( ( row ) => this.check( holder_id + "-" + row.id , row.name , note( row ) , ( on ) => this.tick( map.id , { [ field ]: row.id } , on ) ) ) );
    }
    rows.forEach( ( row ) => { Dom.get( holder_id + "-" + row.id ).checked = ids.includes( row.id ); } );
  },

  check( id , text , note , run ) {
    const box = Dom.el( "input" , { class: "form-check-input" , attrs: { type: "checkbox" , id } , on: { change: () => run( box.checked ) } } );
    return Dom.el( "div" , { class: "form-check mb-0" , children: [ box ,
      Dom.el( "label" , { class: "form-check-label text-break" , attrs: { for: id } , children: [ Dom.el( "span" , { text } ) , note && Dom.el( "span" , { class: "form-text d-block mt-0" , text: note } ) ].filter( Boolean ) } ) ] } );
  },

  // ---- on the Alerts screen

  // The maps a zone or plane alert is on. field is the map's list, zone_ids or
  // plane_alert_ids.
  having( field , id ) {
    return this.rows.filter( ( map ) => map[ field ].includes( id ) );
  },

  // For its row: a link to each map it is on, and a menu to put it on others.
  // null while there are no maps.
  rowPart( field , row ) {
    if ( this.rows.length === 0 ) return null;
    const item = field === "zone_ids" ? { zone_id: row.id } : { plane_alert_id: row.id };
    const toggle = Dom.el( "button" , { class: "btn btn-sm btn-link p-0 dropdown-toggle maps-toggle" , text: I18n.get( "maps.on_maps" ) , attrs: { type: "button" , "data-bs-toggle": "dropdown" , "data-bs-auto-close": "outside" , "aria-expanded": "false" , "aria-label": I18n.get( "maps.on_maps_label" ).replace( "{name}" , () => row.name ) , "data-no-track": "" } } );
    const list = Dom.el( "div" , { class: "dropdown-menu px-3 maps-menu" } );
    const chips = Dom.el( "span" , { class: "maps-on" } );
    const paint = () => {
      const on = this.having( field , row.id );
      chips.replaceChildren( ...on.map( ( map ) => Dom.el( "a" , { class: "badge text-bg-light border text-decoration-none map-chip" , text: map.name , attrs: { href: map.path } } ) ) );
      Array.from( list.querySelectorAll( "input" ) ).forEach( ( box ) => { box.checked = on.some( ( map ) => box.id.endsWith( "-" + map.id ) ); } );
    };
    const holder = Dom.el( "div" , { class: "d-flex flex-wrap align-items-center gap-2 mb-1 small" , children: [ chips , Dom.el( "div" , { class: "dropdown" , attrs: { "data-write": "" } , children: [ toggle , list ] } ) ] } );
    holder.addEventListener( "show.bs.dropdown" , () => {
      this.menuOpen = true;
      list.replaceChildren( ...this.rows.map( ( map ) => this.check( "on-" + row.id + "-" + map.id , map.name , "" , async ( on ) => {
        await this.tick( map.id , item , on );
        paint();
      } ) ) );
      paint();
    } );
    holder.addEventListener( "hidden.bs.dropdown" , () => {
      this.menuOpen = false;
      if ( !this.menuMissed ) return;
      this.menuMissed = false;
      const key = holder.closest( "[data-key]" ).getAttribute( "data-key" );
      const focused = document.activeElement === toggle || list.contains( document.activeElement );
      Zones.paint();
      PlaneAlerts.paint();
      const again = document.querySelector( '[data-key="' + CSS.escape( key ) + '"] .maps-toggle' );
      if ( focused && again ) again.focus( { preventScroll: true } );
    } );
    new bootstrap.Dropdown( toggle , { autoClose: "outside" , popperConfig: { strategy: "fixed" } } );
    paint();
    return holder;
  },

  // A row's menu is open. Painting the rows again would close it, so that waits
  // until it is closed: menuMissed is set if there was something to paint.
  menuOpen: false,
  menuMissed: false,

  held() {
    if ( this.menuOpen ) this.menuMissed = true;
    return this.menuOpen;
  },
};
