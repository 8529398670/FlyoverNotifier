// The ways an alert can reach someone, as a zone's form and a map's form both
// offer them: a switch for each, a link to set up one that is not ready, and
// how hard Pushover and iPB try. Both forms have the same parts under their
// own prefix: zone-push, zone-pushover-setup, maps-urgency and so on.
//
// Whether a way is ready comes from notifications.js.
const Ways = {
  names: [ "push" , "pushover" , "ipb" ],

  init( prefix ) {
    this.names.forEach( ( name ) => {
      Dom.get( prefix + "-" + name ).addEventListener( "change" , () => this.paint( prefix ) );
      // Going to set one up is choosing it. The form is still open on return.
      Dom.get( prefix + "-" + name + "-setup" ).addEventListener( "click" , () => { Dom.get( prefix + "-" + name ).checked = true; } );
    } );
    Dom.get( prefix + "-urgency" ).addEventListener( "change" , () => this.paint( prefix ) );
  },

  // What a new zone or map starts with: everything that works. With nothing
  // set up yet, the device, which is the quickest to turn on.
  defaults() {
    const ready = Notifications.ready;
    return { push: ready.push || !( ready.pushover || ready.ipb ) , pushover: ready.pushover , ipb: ready.ipb , urgency: "high" };
  },

  fill( prefix , settings ) {
    this.names.forEach( ( name ) => { Dom.get( prefix + "-" + name ).checked = settings[ name ]; } );
    Dom.get( prefix + "-urgency" ).value = settings.urgency;
    this.paint( prefix );
  },

  read( prefix ) {
    const settings = { urgency: Dom.get( prefix + "-urgency" ).value };
    this.names.forEach( ( name ) => { settings[ name ] = Dom.get( prefix + "-" + name ).checked; } );
    return settings;
  },

  paint( prefix ) {
    const settings = this.read( prefix );
    this.names.forEach( ( name ) => {
      // One this server does not offer is left out, unless it is already on.
      Dom.show( Dom.get( prefix + "-" + name + "-row" ) , Notifications.offered[ name ] || settings[ name ] );
      Dom.show( Dom.get( prefix + "-" + name + "-setup" ) , !Notifications.ready[ name ] );
    } );
    Dom.show( Dom.get( prefix + "-urgency-field" ) , settings.pushover || settings.ipb );
    Dom.text( Dom.get( prefix + "-urgency-help" ) , I18n.get( "ways.urgency_" + settings.urgency + "_help" ) );
    Dom.show( Dom.get( prefix + "-silent" ) , !this.names.some( ( name ) => settings[ name ] && Notifications.ready[ name ] ) );
  },

  // Where a zone's or a map's alerts go, in a few words.
  summary( settings ) {
    const on = this.names.filter( ( name ) => settings[ name ] );
    return on.length === 0 ? I18n.get( "ways.summary_none" ) : on.map( ( name ) => I18n.get( "ways." + name ) ).join( ", " );
  },
};
