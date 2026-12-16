// The place search over the map: type a country, city or address and go there.
//
// It asks when the form is sent, never while someone types: the service behind
// it (POST /api/places/search) does not allow that.
const Places = {
  // Where the last pick went, for naming a map made there.
  last: null,

  init() {
    Dom.onSubmit( Dom.get( "places-form" ) , ( event ) => this.onSearch( event ) );
    Dom.get( "places-query" ).addEventListener( "input" , () => this.close() );
    Dom.get( "places" ).addEventListener( "keydown" , ( event ) => {
      if ( event.key !== "Escape" || Dom.get( "places-found" ).hidden ) return;
      event.preventDefault();
      this.close();
      Dom.get( "places-query" ).focus();
    } );
    document.addEventListener( "click" , ( event ) => {
      if ( !Dom.get( "places" ).contains( event.target ) ) this.close();
    } );
  },

  // Zones.refresh loads whether there is a search.
  take( payload ) {
    Dom.show( Dom.get( "places" ) , payload.place_search );
  },

  close() {
    Dom.show( Dom.get( "places-found" ) , false );
  },

  async onSearch( event ) {
    event.preventDefault();
    const query = Dom.get( "places-query" ).value.trim();
    if ( !query ) return;
    this.close();
    try {
      const found = await Api.post( "/api/places/search" , { query } );
      // Typed over while it was looking.
      if ( Dom.get( "places-query" ).value.trim() !== query ) return;
      this.paint( found.places );
    } catch ( error ) { App.showError( error.message ); }
  },

  paint( places ) {
    Dom.show( Dom.get( "places-found" ) , true );
    Dom.text( Dom.get( "places-status" ) , I18n.get( places.length > 0 ? "places.choose" : "places.none" ) );
    Dom.get( "places-list" ).replaceChildren( ...places.map( ( place ) => Dom.el( "li" , { children: [
      Dom.el( "button" , { text: place.label , attrs: { type: "button" } , on: { click: () => this.go( place ) } } ),
    ] } ) ) );
  },

  go( place ) {
    this.close();
    this.last = place;
    // A new zone goes in the chosen map, so one that is about somewhere else
    // is let go. Not under a form that is open: that is for the map it is on.
    const row = Maps.current();
    if ( row && Maps.editing === null && !Zones.draft && !Maps.covers( row , place.center ) ) Maps.choose( "" );
    const view = place.view;
    FlyoverMap.map.fitBounds( [ [ view.south , view.west ] , [ view.north , view.east ] ] , { maxZoom: 14 } );
  },

  // The last place gone to, while the map still shows it.
  nameInSight() {
    if ( !this.last || !FlyoverMap.map.getBounds().contains( FlyoverMap.at( this.last.center ) ) ) return "";
    return this.last.name.slice( 0 , 80 );
  },
};
