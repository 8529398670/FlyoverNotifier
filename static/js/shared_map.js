// Someone else's saved map, opened at its address (/m/<ending>): the Map
// screen's map with nothing around it to change, for anyone its owner lets in,
// signed in or not. The server says only what a visitor may see
// (routes/shared_maps.go), and looks where the owner set the map to open,
// however far it is scrolled.
const SharedMap = {
  ending: "",
  map: null,

  path( rest = "" ) {
    return "/api/shared-maps/" + encodeURIComponent( this.ending ) + rest;
  },

  async open( ending , me ) {
    this.ending = ending;
    document.documentElement.classList.add( "is-visiting" );
    // Nobody has said which units, so those of the browser's country.
    const country = ( navigator.language || "" ).split( "-" )[ 1 ] || "US";
    Units.set( [ "US" , "GB" , "LR" , "MM" ].includes( country.toUpperCase() ) ? "imperial" : "metric" );
    try {
      this.map = await Api.request( this.path() );
    } catch ( error ) {
      this.gone( error );
      return;
    }
    Dom.show( Dom.get( "signed-in" ) , true );
    Dom.show( Dom.get( "visitor-bar" ) , true );
    // Someone looking through a view link, a viewer and the owner's own session
    // have no maps to copy it to.
    const copies = me.authenticated && !me.viewing && me.role !== "viewer" && me.scope !== "c";
    Dom.show( Dom.get( "visitor-copy" ) , copies );
    Dom.onPress( Dom.get( "visitor-copy" ) , () => this.copy() );
    Dom.text( Dom.get( "visitor-home" ) , I18n.get( me.authenticated ? "maps.visitor_home" : "maps.visitor_sign_in" ) );
    const panel = Dom.get( "map-panel" );
    Dom.show( panel , true );
    panel.classList.add( "view-active" );
    this.paint();
    FlyoverMap.visit();
  },

  paint() {
    Dom.text( Dom.get( "map-heading" ) , this.map.name );
    document.title = I18n.get( "nav.page_title" ).replace( "{screen}" , () => this.map.name ).replace( "{app}" , I18n.get( "app.title" ) );
  },

  // What FlyoverMap draws: the rows as it has its own.
  zones() {
    return this.map.zones.map( ( zone ) => Object.assign( { enabled: true , alert_when: "any" , mode: "hearing" } , zone ) );
  },

  async aircraft() {
    const payload = await Api.request( this.path( "/aircraft" ) );
    // The owner changed something on it.
    if ( payload.version !== this.map.version ) {
      this.map = await Api.request( this.path() );
      this.paint();
      FlyoverMap.drawVisited();
    }
    payload.aircraft.forEach( ( aircraft ) => Object.assign( aircraft , { skips: [] , nearest: null , plane_alert_ids: aircraft.chosen ? [ "chosen" ] : [] } ) );
    return payload;
  },

  // Not there, or not for whoever this is: the server does not say which.
  gone( error ) {
    Dom.show( Dom.get( "signed-in" ) , false );
    const missing = error.status === 404;
    Dom.show( Dom.get( "map-gone" ) , true );
    Dom.text( Dom.get( "map-gone-text" ) , missing ? I18n.get( "maps.gone_body" ) : error.message );
    Dom.text( Dom.get( "map-gone-home" ) , I18n.get( App.currentUser ? "maps.visitor_home" : "maps.visitor_sign_in" ) );
  },

  async copy() {
    try {
      const made = await Api.post( this.path( "/copy" ) );
      window.location.assign( made.path );
    } catch ( error ) { App.showError( error.message ); }
  },
};
