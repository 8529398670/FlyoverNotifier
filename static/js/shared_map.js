// A map someone else shared, opened from its link (maps.js hands over an
// address that is not one of this person's own). It is shown as its owner has
// it now, and cannot be changed here. Importing makes a copy that can.
//
// Meanwhile the person's own zones and lists step aside: style.css hides
// [data-own] inside .is-shared.
const SharedMap = {
  // The address being shown, "" for none.
  address: "",
  map: null,

  init() {
    Dom.onPress( Dom.get( "shared-map-import" ) , () => this.bring() );
    Dom.get( "shared-map-close" ).addEventListener( "click" , () => this.leave() );
  },

  async open( address ) {
    if ( this.address === address ) return;
    Maps.close();
    this.address = address;
    this.map = null;
    Zones.close();
    try {
      const found = await Api.request( "/api/shared-maps/" + encodeURIComponent( address ) );
      if ( this.address !== address ) return;
      this.map = found;
    } catch ( error ) {
      if ( this.address !== address ) return;
      App.showError( error.message );
      this.leave();
      return;
    }
    this.paint();
    Zones.paint();
    Maps.show( this.map );
    FlyoverMap.poll();
  },

  // stay leaves the map where it is, in place of where the person left theirs.
  leave( stay = false ) {
    if ( this.address === "" ) return;
    this.address = "";
    this.map = null;
    this.paint();
    Zones.paint();
    if ( !stay ) FlyoverMap.start();
    FlyoverMap.poll();
  },

  // Its zones as the map draws them. One that goes around its owner has no
  // place here.
  zones() {
    return this.map.zones.map( ( zone ) => Object.assign( { enabled: true } , zone ) );
  },

  paint() {
    Dom.get( "map-panel" ).classList.toggle( "is-shared" , this.map !== null );
    Dom.show( Dom.get( "shared-map-bar" ) , this.map !== null );
    Dom.show( Dom.get( "shared-map-card" ) , this.map !== null );
    if ( !this.map ) return;
    Dom.text( Dom.get( "shared-map-name" ) , this.map.name );
    Dom.show( Dom.get( "shared-map-empty" ) , this.map.zones.length === 0 );
    Dom.swap( Dom.get( "shared-map-zones" ) , ...this.map.zones.map( ( zone ) => {
      const details = [ I18n.get( "zones.summary" ).replace( "{mode}" , I18n.get( "zones.summary_" + zone.mode ) ).replace( "{count}" , String( zone.lead_minutes ) ) ];
      if ( zone.shape === "follow" ) details.push( I18n.get( "shared_map.follow" ) );
      return Dom.el( "li" , { children: [
        Dom.el( "div" , { class: "fw-semibold text-break" , text: zone.name } ),
        Dom.el( "div" , { class: "small text-body-secondary" , text: details.join( " · " ) } ),
      ] } );
    } ) );
  },

  async bring() {
    try {
      const saved = await Api.post( "/api/shared-maps/" + encodeURIComponent( this.address ) + "/import" );
      Maps.remember( saved.id );
      await Zones.refresh();
      this.leave( true );
      Undo.record( {
        label: I18n.get( "undo.map_import" ) , toast: true,
        undo: () => Maps.erase( saved.id ),
        redo: () => Maps.putBack( saved.id ),
      } );
    } catch ( error ) { App.showError( error.message ); }
  },
};
