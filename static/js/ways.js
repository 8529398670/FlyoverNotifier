// The ways an alert can reach someone, as the form of a zone or a plane alert
// offers them: a switch
// for each, a link to set up one that is not ready, how hard Pushover and iPB
// try, and what Pushover plays.
//
// Whether a way is ready comes from notifications.js.
const Ways = {
  names: [ "push" , "pushover" , "ipb" ],
  // What Pushover can play, from the last time a form was opened. complete is
  // false while any uploaded ones may be missing.
  sounds: { sounds: [] , complete: true },

  // What the ids of the form's controls start with.
  prefix: "zone",
  // Every form with these controls.
  forms: [],

  part( name ) {
    return Dom.get( this.prefix + "-" + name );
  },

  // The same for the controls of another form.
  forForm( prefix ) {
    return Object.assign( Object.create( this ) , { prefix } );
  },

  init() {
    this.forms.push( this );
    this.names.forEach( ( name ) => {
      this.part( name ).addEventListener( "change" , () => this.paint() );
      // Going to set one up is choosing it. The form is still open on return.
      this.part( name + "-setup" ).addEventListener( "click" , () => {
        this.part( name ).checked = true;
        if ( this.prefix === "zone" ) ZoneBar.touched();
      } );
    } );
    this.part( "urgency" ).addEventListener( "change" , () => this.paint() );
    Dom.onPress( this.part( "sound-test" ) , () => this.playSound() );
  },

  // What a new zone starts with: everything that works. With nothing
  // set up yet, the device, which is the quickest to turn on.
  defaults() {
    const ready = Notifications.ready;
    return { push: ready.push || !( ready.pushover || ready.ipb ) , pushover: ready.pushover , ipb: ready.ipb , urgency: "high" , sound: "" };
  },

  fill( settings ) {
    this.names.forEach( ( name ) => { this.part( name ).checked = settings[ name ]; } );
    this.part( "urgency" ).value = settings.urgency;
    this.paintSounds( settings.sound );
    this.paint();
    this.loadSounds();
  },

  // Asked for each time a form opens, so one just uploaded is there.
  async loadSounds() {
    if ( !Notifications.ready.pushover ) return;
    try {
      this.sounds = await Api.request( "/api/notifications/pushover/sounds" );
    } catch ( error ) { return; /* the ones already listed still work */ }
    // The form is open by now, maybe with a choice already made in it.
    this.paintSounds( this.part( "sound" ).value );
    this.paint();
  },

  paintSounds( chosen ) {
    const option = ( id , name ) => Dom.el( "option" , { text: name , attrs: { value: id } } );
    const group = ( label , sounds ) => {
      const made = Dom.el( "optgroup" , { children: sounds.map( ( sound ) => option( sound.id , sound.name ) ) } );
      made.label = I18n.get( label );
      return made;
    };
    const select = this.part( "sound" );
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
  async playSound() {
    try {
      const answer = await Api.post( "/api/notifications/test" , { channel: "pushover" , sound: this.part( "sound" ).value } );
      const failed = answer.outcomes.find( ( outcome ) => !outcome.ok );
      if ( failed ) {
        App.showError( I18n.get( "notifications.test_failed" ).replace( "{channel}" , I18n.get( "ways.pushover" ) ).replace( "{reason}" , () => failed.reason || "" ) );
        return;
      }
      Dom.toast( I18n.get( answer.outcomes.length > 0 ? "ways.sound_sent" : "notifications.test_none_pushover" ) , "ok" );
    } catch ( error ) { App.showError( error.message ); }
  },

  read() {
    const settings = { urgency: this.part( "urgency" ).value , sound: this.part( "sound" ).value };
    this.names.forEach( ( name ) => { settings[ name ] = this.part( name ).checked; } );
    return settings;
  },

  // Whether a way is ready changed.
  paintForms() {
    this.forms.forEach( ( form ) => form.paint() );
  },

  paint() {
    const settings = this.read();
    this.names.forEach( ( name ) => {
      // One this server does not offer is left out, unless it is already on.
      Dom.show( this.part( name + "-row" ) , Notifications.offered[ name ] || settings[ name ] );
      Dom.show( this.part( name + "-setup" ) , !Notifications.ready[ name ] );
    } );
    Dom.show( this.part( "urgency-field" ) , settings.pushover || settings.ipb );
    Dom.text( this.part( "urgency-help" ) , I18n.get( "ways.urgency_" + settings.urgency + "_help" ) );
    // A quiet one has no sound to choose.
    Dom.show( this.part( "sound-field" ) , settings.pushover && settings.urgency !== "quiet" );
    Dom.show( this.part( "sound-test" ) , Notifications.ready.pushover );
    Dom.text( this.part( "sound-help" ) , I18n.get( this.sounds.complete ? "ways.sound_help" : "ways.sound_incomplete" ) );
    Dom.show( this.part( "silent" ) , !this.names.some( ( name ) => settings[ name ] && Notifications.ready[ name ] ) );
  },

  // Where a zone's alerts go, in a few words.
  summary( settings ) {
    const on = this.names.filter( ( name ) => settings[ name ] );
    return on.length === 0 ? I18n.get( "ways.summary_none" ) : on.map( ( name ) => I18n.get( "ways." + name ) ).join( ", " );
  },
};
