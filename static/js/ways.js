// The ways an alert can reach someone, as a zone's form and a map's form both
// offer them: a switch for each, a link to set up one that is not ready, and
// how hard Pushover and iPB try, and what Pushover plays. Both forms have the same parts under their
// own prefix: zone-push, zone-pushover-setup, maps-urgency and so on.
//
// Whether a way is ready comes from notifications.js.
const Ways = {
  names: [ "push" , "pushover" , "ipb" ],
  // What Pushover can play, from the last time a form was opened. complete is
  // false while any uploaded ones may be missing.
  sounds: { sounds: [] , complete: true },

  init( prefix ) {
    this.names.forEach( ( name ) => {
      Dom.get( prefix + "-" + name ).addEventListener( "change" , () => this.paint( prefix ) );
      // Going to set one up is choosing it. The form is still open on return.
      Dom.get( prefix + "-" + name + "-setup" ).addEventListener( "click" , () => { Dom.get( prefix + "-" + name ).checked = true; } );
    } );
    Dom.get( prefix + "-urgency" ).addEventListener( "change" , () => this.paint( prefix ) );
    Dom.onPress( Dom.get( prefix + "-sound-test" ) , () => this.playSound( prefix ) );
  },

  // What a new zone or map starts with: everything that works. With nothing
  // set up yet, the device, which is the quickest to turn on.
  defaults() {
    const ready = Notifications.ready;
    return { push: ready.push || !( ready.pushover || ready.ipb ) , pushover: ready.pushover , ipb: ready.ipb , urgency: "high" , sound: "" };
  },

  fill( prefix , settings ) {
    this.names.forEach( ( name ) => { Dom.get( prefix + "-" + name ).checked = settings[ name ]; } );
    Dom.get( prefix + "-urgency" ).value = settings.urgency;
    this.paintSounds( prefix , settings.sound );
    this.paint( prefix );
    this.loadSounds();
  },

  // Asked for each time a form opens, so one just uploaded is there.
  async loadSounds() {
    if ( !Notifications.ready.pushover ) return;
    try {
      this.sounds = await Api.request( "/api/notifications/pushover/sounds" );
    } catch ( error ) { return; /* the ones already listed still work */ }
    // Either form may be open by now, with a choice already made in it.
    [ "zone" , "maps" ].forEach( ( prefix ) => {
      this.paintSounds( prefix , Dom.get( prefix + "-sound" ).value );
      this.paint( prefix );
    } );
  },

  paintSounds( prefix , chosen ) {
    const option = ( id , name ) => Dom.el( "option" , { text: name , attrs: { value: id } } );
    const group = ( label , sounds ) => {
      const made = Dom.el( "optgroup" , { children: sounds.map( ( sound ) => option( sound.id , sound.name ) ) } );
      made.label = I18n.get( label );
      return made;
    };
    const select = Dom.get( prefix + "-sound" );
    const custom = this.sounds.sounds.filter( ( sound ) => sound.custom );
    const own = this.sounds.sounds.filter( ( sound ) => !sound.custom );
    const options = [ option( "" , I18n.get( "ways.sound_default" ) ) ];
    // One that is no longer listed is kept, not quietly changed by a save.
    if ( chosen && !this.sounds.sounds.some( ( sound ) => sound.id === chosen ) ) options.push( option( chosen , chosen ) );
    if ( custom.length > 0 ) options.push( group( "ways.sound_custom" , custom ) );
    if ( own.length > 0 ) options.push( group( "ways.sound_builtin" , own ) );
    select.replaceChildren( ...options );
    select.value = chosen || "";
  },

  // Sends a test with the chosen sound, which is the only way to hear it.
  async playSound( prefix ) {
    try {
      const answer = await Api.post( "/api/notifications/test" , { channel: "pushover" , sound: Dom.get( prefix + "-sound" ).value } );
      const failed = answer.outcomes.find( ( outcome ) => !outcome.ok );
      if ( failed ) {
        App.showError( I18n.get( "notifications.test_failed" ).replace( "{channel}" , I18n.get( "ways.pushover" ) ).replace( "{reason}" , () => failed.reason || "" ) );
        return;
      }
      Dom.toast( I18n.get( answer.outcomes.length > 0 ? "ways.sound_sent" : "notifications.test_none_pushover" ) , "ok" );
    } catch ( error ) { App.showError( error.message ); }
  },

  read( prefix ) {
    const settings = { urgency: Dom.get( prefix + "-urgency" ).value , sound: Dom.get( prefix + "-sound" ).value };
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
    // A quiet one has no sound to choose.
    Dom.show( Dom.get( prefix + "-sound-field" ) , settings.pushover && settings.urgency !== "quiet" );
    Dom.show( Dom.get( prefix + "-sound-test" ) , Notifications.ready.pushover );
    Dom.text( Dom.get( prefix + "-sound-help" ) , I18n.get( this.sounds.complete ? "ways.sound_help" : "ways.sound_incomplete" ) );
    Dom.show( Dom.get( prefix + "-silent" ) , !this.names.some( ( name ) => settings[ name ] && Notifications.ready[ name ] ) );
  },

  // Where a zone's or a map's alerts go, in a few words.
  summary( settings ) {
    const on = this.names.filter( ( name ) => settings[ name ] );
    return on.length === 0 ? I18n.get( "ways.summary_none" ) : on.map( ( name ) => I18n.get( "ways." + name ) ).join( ", " );
  },
};
