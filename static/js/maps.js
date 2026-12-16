// Saved maps: the picker over the map, and the form that names one and says
// how its zones alert. The map itself is flyover_map.js, its zones zones.js.
//
// With no map chosen, every zone shows wherever the map is scrolled. With one
// chosen, only its own zones do, and new ones go in it.
const Maps = {
  rows: [],
  // The chosen map's id, "" for none. Remembered in this browser.
  chosen: "",
  storageKey: "map-chosen",
  // The id of the map in the form, "" for a new one, null while it is closed.
  editing: null,

  init() {
    const asked = new URLSearchParams( window.location.search ).get( "map" );
    this.chosen = asked || window.localStorage.getItem( this.storageKey ) || "";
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
    [ "maps-alerts" , "maps-quiet" ].forEach( ( id ) => Dom.get( id ).addEventListener( "change" , () => this.paintForm() ) );
  },

  // Zones.refresh loads and paints both.
  take( payload ) {
    this.rows = payload.maps;
    if ( this.chosen && !this.current() ) this.remember( "" );
  },

  find( id ) {
    return this.rows.find( ( row ) => row.id === id ) || null;
  },

  current() {
    return this.find( this.chosen );
  },

  remember( id ) {
    this.chosen = id;
    window.localStorage.setItem( this.storageKey , id );
  },

  // Whether a zone belongs on the map as it is now.
  holds( zone ) {
    return !this.current() || zone.map_id === this.chosen;
  },

  choose( id ) {
    this.remember( id );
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
    Dom.text( Dom.get( "zones-heading" ) , row ? I18n.get( "maps.zones_heading" ).replace( "{map}" , () => row.name ) : I18n.get( "zones.heading" ) );
    Dom.text( Dom.get( "maps-summary" ) , row ? this.summary( row ) : "" );
    Dom.show( Dom.get( "maps-summary" ) , Boolean( row ) );
  },

  // How a map's zones alert, in a line.
  summary( row ) {
    if ( !row.alerts ) return I18n.get( "maps.summary_off" );
    const ways = [];
    if ( row.push ) ways.push( I18n.get( "maps.summary_push" ) );
    if ( row.ipb ) ways.push( I18n.get( "maps.summary_ipb" ) );
    const line = ways.length === 0 ? I18n.get( "maps.summary_silent" ) : I18n.get( "maps.summary_on" ).replace( "{ways}" , ways.join( ", " ) );
    if ( !row.quiet_from ) return line;
    return line + " " + I18n.get( "maps.summary_quiet" ).replace( "{from}" , row.quiet_from ).replace( "{to}" , row.quiet_to );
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
    const start = row || { name: Places.nameInSight() , alerts: true , push: true , ipb: Notifications.ipbKeySet , quiet_from: "" , quiet_to: "" };
    Dom.text( Dom.get( "maps-form-title" ) , I18n.get( row ? "maps.edit_title" : "maps.new_title" ) );
    Dom.get( "maps-name" ).value = start.name;
    Dom.get( "maps-alerts" ).checked = start.alerts;
    Dom.get( "maps-push" ).checked = start.push;
    Dom.get( "maps-ipb" ).checked = start.ipb;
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
  },

  paintForm() {
    Dom.show( Dom.get( "maps-ways" ) , Dom.get( "maps-alerts" ).checked );
    Dom.show( Dom.get( "maps-quiet-times" ) , Dom.get( "maps-quiet" ).checked );
  },

  settingsOf( row ) {
    const settings = {};
    [ "name" , "center" , "zoom" , "alerts" , "push" , "ipb" , "quiet_from" , "quiet_to" , "time_zone" ].forEach( ( field ) => { settings[ field ] = row[ field ]; } );
    return settings;
  },

  async send( id , settings ) {
    const saved = await Api.post( "/api/maps" + ( id ? "/" + id : "" ) , settings );
    if ( !id ) this.remember( saved.id );
    await Zones.refresh();
    return saved;
  },

  async erase( id , body ) {
    await Api.post( "/api/maps/" + id + "/delete" , body );
    await Zones.refresh();
  },

  async onSave( event ) {
    event.preventDefault();
    const old = this.find( this.editing );
    const quiet = Dom.get( "maps-quiet" ).checked;
    const settings = {
      name: Dom.get( "maps-name" ).value.trim(),
      alerts: Dom.get( "maps-alerts" ).checked,
      push: Dom.get( "maps-push" ).checked,
      ipb: Dom.get( "maps-ipb" ).checked,
      quiet_from: quiet ? Dom.get( "maps-quiet-from" ).value : "",
      quiet_to: quiet ? Dom.get( "maps-quiet-to" ).value : "",
      time_zone: quiet ? Intl.DateTimeFormat().resolvedOptions().timeZone : "",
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
    this.close();
    Zones.close();
    try {
      await Undo.run( {
        label: I18n.get( Zones.rows.some( ( zone ) => zone.map_id === row.id ) ? "undo.map_delete_zones" : "undo.map_delete" ) , toast: true,
        do: () => this.erase( row.id ),
        undo: async () => {
          await Api.post( "/api/maps/" + row.id + "/restore" );
          this.remember( row.id );
          await Zones.refresh();
        },
      } );
    } catch ( error ) { App.showError( error.message ); }
  },
};
