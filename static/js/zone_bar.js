// The toolbar over the map on a wide screen: which zone, whether it is on, and
// a menu for each group of its settings.
//
// The menus hold the same controls as the form, which is beside the map on a
// phone and in a zone's row on the Alerts screen: layOut moves them between the
// two, so there is one of each, and zones.js fills and reads them wherever they
// are. They are in the toolbar only while the map is showing.
//
// A zone is always chosen here (Zones.draft), and what is changed saves itself
// a moment later. A new zone waits for Save.
const ZoneBar = {
  wide: window.matchMedia( "(min-width: 992px)" ),
  // Laid out as a toolbar: see wanted, and past Zones.init.
  on: false,
  // Where each group of controls goes back to, in the order of the form.
  homes: [],
  storageKey: "map-zone",
  // A saved zone moves only while this is set, or a click meant for an
  // aircraft would move it.
  moving: false,

  // Changed since it was last sent.
  dirty: false,
  timer: 0,
  flushing: null,
  // Counts what was saved, so an answer asked for before it is not believed.
  saves: 0,
  // The chosen zone's settings as the server last gave them.
  base: "",
  // "" , "saving" , "saved" , "failed" or "check".
  state: "",
  afterMs: 600,
  // A number is typed a digit at a time.
  typedMs: 1200,

  init() {
    this.homes = Dom.all( "[data-zone-group]" ).map( ( group ) => ( { group , home: group.parentElement , name: group.getAttribute( "data-zone-group" ) } ) );
    const tools = Dom.get( "zone-tools" );
    [ "input" , "change" ].forEach( ( kind ) => tools.addEventListener( kind , ( event ) => {
      this.touched( event.target.matches( "[type=number], [type=text], [type=time]" ) ? this.typedMs : this.afterMs );
    } ) );
    [ "shown" , "hidden" ].forEach( ( kind ) => tools.addEventListener( kind + ".bs.dropdown" , () => Zones.hearLater() ) );
    Dom.onSubmit( tools , ( event ) => this.onSubmit( event ) );
    Dom.onPress( Dom.get( "zone-bar-add" ) , async () => { if ( await this.settled() ) Zones.add(); } );
    Dom.get( "zone-bar-cancel" ).addEventListener( "click" , () => Zones.close() );
    Dom.onPress( Dom.get( "zone-bar-undo" ) , async () => {
      await Undo.undo();
      this.paintState();
    } );
    Dom.onPress( Dom.get( "zone-bar-retry" ) , () => this.flush() );
    Dom.get( "zone-move" ).addEventListener( "click" , () => this.move( true ) );
    Dom.get( "zone-bar-placed" ).addEventListener( "click" , () => this.move( false ) );
    Dom.onPress( Dom.get( "zone-watch-start" ) , () => this.start() );
    Dom.onPress( Dom.get( "zone-watch-stop" ) , () => Zones.watch( Zones.draft.id , 0 ) );
    window.addEventListener( "nav" , ( event ) => {
      if ( this.on && this.moving && event.detail.screen !== "map" ) this.move( false );
      this.layOut();
    } );
    document.addEventListener( "visibilitychange" , () => { if ( document.hidden ) this.flush(); } );
    Fresh.holdWhile( () => this.on && ( this.dirty || this.flushing !== null ) );
    this.wide.addEventListener( "change" , () => this.layOut() );
    this.place();
  },

  // ---- where the controls are

  wanted() {
    return this.wide.matches && Nav.current() === "map";
  },

  place() {
    this.on = this.wanted();
    const inBar = [ ...this.homes ];
    // The name goes over the place, which comes first in the form.
    if ( this.on ) inBar.sort( ( a , b ) => ( b.name === "name" ) - ( a.name === "name" ) );
    inBar.forEach( ( { group , home , name } ) => {
      const menu = name === "name" ? "where" : name;
      ( this.on ? document.querySelector( '[data-zone-menu="' + menu + '"]' ) : home ).appendChild( group );
    } );
    Dom.show( Dom.get( "zone-bar" ) , this.on );
  },

  // The window crossed the width where the toolbar starts, or another screen
  // was opened. Going to the map it is done when this returns; leaving it, what
  // was changed is saved first.
  async layOut() {
    if ( this.on === this.wanted() ) return;
    // Nothing stays open but a new zone, or changes that could not be saved.
    const kept = this.on && ( !Zones.draft || !Zones.draft.id || !await this.flush() );
    if ( this.on === this.wanted() ) return;
    const draft = Zones.draft;
    const unsaved = !this.on && draft && draft.id;
    this.moving = false;
    if ( this.on && draft && !kept ) Zones.drop();
    this.place();
    if ( unsaved ) {
      const row = this.row();
      this.remember( draft.id );
      if ( row ) this.base = JSON.stringify( Zones.settingsOf( row ) );
      // What was changed in the form saves itself from here.
      this.touched( this.afterMs );
    }
    if ( this.on && !draft ) this.choose();
    Zones.relaid();
  },

  // ---- which zone

  row() {
    return Zones.draft && Zones.draft.id ? Zones.rows.find( ( zone ) => zone.id === Zones.draft.id ) : null;
  },

  remember( id ) {
    try {
      window.localStorage.setItem( this.storageKey , id );
    } catch ( error ) { /* storage blocked: the first one is chosen instead */ }
  },

  remembered() {
    try {
      return window.localStorage.getItem( this.storageKey );
    } catch ( error ) { return null; }
  },

  // Loads the zone chosen last, else the first.
  choose() {
    const id = this.remembered();
    const zone = Maps.zones().find( ( each ) => each.id === id ) || Maps.zones()[ 0 ];
    this.clean();
    if ( zone ) {
      this.base = JSON.stringify( Zones.settingsOf( zone ) );
      Zones.load( Zones.draftOf( zone ) );
    } else Zones.drop();
  },

  async pick( id ) {
    if ( !await this.settled() ) return;
    this.remember( id );
    this.moving = false;
    this.choose();
    Zones.paint();
    if ( Zones.draft ) Zones.lookAt( Zones.draft );
  },

  // The zones were read again. What someone is changing stays as they have it.
  sync() {
    if ( !this.on || ( Zones.draft && !Zones.draft.id ) ) return;
    const row = this.row();
    // Deleted, or not on the map that is open.
    if ( !row || !Maps.zones().includes( row ) ) {
      const gone = Zones.draft;
      this.moving = false;
      this.choose();
      // Another one took the place of one that was deleted.
      if ( gone && !row && Zones.draft && FlyoverMap.showing() ) Zones.lookAt( Zones.draft );
      return;
    }
    [ "position" , "device_id" , "watch_until" ].forEach( ( field ) => { Zones.draft[ field ] = row[ field ]; } );
    // A watch started or ended, which is not one of the settings.
    Zones.paintWhen();
    if ( this.dirty || this.flushing ) return;
    const now = JSON.stringify( Zones.settingsOf( row ) );
    if ( now === this.base ) return;
    this.base = now;
    Zones.load( Zones.draftOf( row ) );
  },

  // ---- saving

  clean() {
    window.clearTimeout( this.timer );
    this.dirty = false;
    this.state = "";
  },

  touched( wait = this.afterMs ) {
    if ( !this.on || !Zones.draft ) return;
    this.paintValues();
    if ( !Zones.draft.id ) return;
    this.dirty = true;
    window.clearTimeout( this.timer );
    this.timer = window.setTimeout( () => this.flush() , wait );
  },

  // Sends what has changed. One at a time, and again for what changed
  // meanwhile. Answers whether everything is saved.
  flush() {
    window.clearTimeout( this.timer );
    if ( this.flushing ) return this.flushing;
    if ( !this.dirty ) return Promise.resolve( true );
    this.flushing = this.save().finally( () => {
      this.flushing = null;
      this.paintState();
    } );
    return this.flushing;
  },

  async save() {
    while ( this.dirty ) {
      const id = Zones.draft.id;
      const old = this.row();
      if ( !old ) return true;
      const wrong = this.wrong();
      if ( wrong ) {
        this.setState( "check" );
        return false;
      }
      this.dirty = false;
      const before = Zones.settingsOf( old );
      const after = Zones.settingsOf( Object.assign( {} , Zones.draft , Zones.read() , { enabled: old.enabled } ) );
      if ( JSON.stringify( before ) === JSON.stringify( after ) ) {
        this.setState( "" );
        continue;
      }
      this.setState( "saving" );
      let saved;
      try {
        saved = await Api.post( "/api/zones/" + id , after );
      } catch ( error ) {
        this.dirty = true;
        this.setState( "failed" );
        App.showError( error.message );
        return false;
      }
      this.saves += 1;
      Zones.rows = Zones.rows.map( ( zone ) => zone.id === id ? saved : zone );
      if ( Zones.draft && Zones.draft.id === id ) {
        this.base = JSON.stringify( Zones.settingsOf( saved ) );
        Zones.draft.watch_until = saved.watch_until;
        Zones.paintWhen();
      }
      // Whether it is on is not one of these changes, so undoing one leaves it.
      const put = ( settings , until ) => {
        this.clean();
        const now = Zones.rows.find( ( zone ) => zone.id === id );
        return Zones.send( id , Object.assign( {} , settings , now ? { enabled: now.enabled } : {} ) , until );
      };
      Undo.record( { label: I18n.get( "undo.zone_change" ) , merge: "zone-" + id , undo: () => put( before , old.watch_until ) , redo: () => put( after ) } );
      this.setState( "saved" );
      Zones.paint();
    }
    return true;
  },

  // Before moving on to another zone. Says what is in the way when something is.
  async settled() {
    if ( await this.flush() ) return true;
    if ( this.state === "check" ) this.showWrong();
    return false;
  },

  // The name of the menu with something unfinished in it, or "".
  wrong() {
    const draft = Zones.draft;
    const input = Zones.wrongIn( Dom.get( "zone-tools" ) );
    if ( input ) return input.closest( "[data-zone-menu]" ).getAttribute( "data-zone-menu" );
    if ( Dom.get( "zone-name" ).value.trim() === "" || ( draft.shape === "polygon" && draft.points.length < 3 ) ) return "where";
    if ( Dom.get( "zone-when" ).value === "times" && !AlertTimes.complete() ) return "when";
    if ( Dom.get( "zone-quiet" ).checked && !( Dom.get( "zone-quiet-from" ).value && Dom.get( "zone-quiet-to" ).value ) ) return "quiet";
    return "";
  },

  openMenu( name ) {
    const menu = document.querySelector( '[data-zone-menu="' + name + '"]' );
    bootstrap.Dropdown.getOrCreateInstance( menu.parentElement.querySelector( "[data-bs-toggle]" ) ).show();
  },

  showWrong() {
    const name = this.wrong();
    if ( !name ) return;
    this.openMenu( name );
    const input = Zones.wrongIn( Dom.get( "zone-tools" ) );
    if ( input ) input.reportValidity();
  },

  async onSubmit( event ) {
    event.preventDefault();
    if ( !Zones.draft ) return;
    if ( Zones.draft.id ) {
      await this.settled();
      return;
    }
    if ( Zones.placeChosen() && this.wrong() ) this.showWrong();
    else await Zones.onSave( event );
  },

  // ---- moving it, and starting it for a while

  move( moving ) {
    this.moving = moving;
    const open = document.querySelector( "#zone-tools .dropdown-toggle.show" );
    if ( moving && open ) bootstrap.Dropdown.getOrCreateInstance( open ).hide();
    Zones.paintDrawing();
    Zones.drawDraft();
    this.paint();
  },

  // Whether someone is moving the chosen zone or has one of its menus open: then
  // the map shows where it would hear, even while it is off.
  changing() {
    return this.moving || document.querySelector( "#zone-tools .dropdown-toggle.show" ) !== null;
  },

  async start() {
    if ( !await this.settled() ) return;
    const zone = this.row();
    const minutes = Zones.watchMinutes();
    // One that is off has to be turned on for it.
    if ( zone.enabled ) await Zones.watch( zone.id , minutes );
    else await Zones.switchFor( zone.id , true , minutes );
  },

  // ---- showing it

  setState( state ) {
    this.state = state;
    this.paintState();
  },

  paintState() {
    if ( !this.on ) return;
    const draft = Zones.draft;
    const saved = Boolean( draft && draft.id );
    const last = Undo.done[ Undo.done.length - 1 ];
    const wrong = this.state === "check" && saved ? this.wrong() : "";
    let text = !saved || !this.state ? "" : this.state === "check" ? "" : I18n.get( "zones.state_" + this.state );
    if ( wrong ) text = I18n.get( "zones.state_check" ).replace( "{menu}" , I18n.get( "zones.tool_" + wrong ) );
    const line = Dom.get( "zone-bar-state" );
    Dom.text( line , text );
    line.classList.toggle( "text-danger" , this.state === "failed" || wrong !== "" );
    line.classList.toggle( "text-body-secondary" , this.state !== "failed" && wrong === "" );
    Dom.show( Dom.get( "zone-bar-undo" ) , saved && !this.dirty && !this.flushing && Boolean( last ) && last.merge === "zone-" + draft.id );
    Dom.show( Dom.get( "zone-bar-retry" ) , saved && this.state === "failed" );
    Dom.show( Dom.get( "zone-bar-save" ) , Boolean( draft ) && !saved );
    Dom.show( Dom.get( "zone-bar-cancel" ) , Boolean( draft ) && !saved );
  },

  paint() {
    if ( !this.on ) return;
    const draft = Zones.draft;
    const row = this.row();
    Dom.show( Dom.get( "zone-tools" ) , Boolean( draft ) );
    Dom.show( Dom.get( "zone-pick" ) , Boolean( draft ) );
    Dom.show( Dom.get( "zone-power" ) , Boolean( row ) );
    Dom.show( Dom.get( "zone-bar-add" ) , !draft || Boolean( draft.id ) );
    Dom.show( Dom.get( "zone-bar-empty" ) , !draft );
    Dom.text( Dom.get( "zone-bar-empty" ) , I18n.get( Maps.now() && Zones.rows.length > 0 ? "maps.no_zones" : "zones.empty" ) );
    const placing = Boolean( draft ) && ( this.moving || ( !draft.id && draft.shape !== "follow" ) );
    Dom.show( Dom.get( "zone-bar-placing" ) , placing );
    Dom.show( Dom.get( "zone-bar-placed" ) , this.moving );
    if ( placing ) Dom.text( Dom.get( "zone-bar-hint" ) , I18n.get( this.moving ? "zones.move_" + draft.shape : draft.shape === "circle" ? "zones.place_new" : "zones.draw_polygon" ) );
    this.paintState();
    if ( !draft ) return;
    Dom.text( Dom.get( "zone-pick-name" ) , row ? row.name : I18n.get( "zones.new_title" ) );
    Dom.swap( Dom.get( "zone-pick-list" ) , ...Maps.zones().map( ( zone ) => {
      const chosen = row === zone;
      const button = Dom.el( "button" , { class: "dropdown-item" + ( chosen ? " active" : "" ) , attrs: { type: "button" } , on: { click: () => this.pick( zone.id ) } , children: [
        Dom.el( "span" , { class: "me-auto text-truncate" , text: zone.name } ),
        Dom.el( "span" , { class: "small ms-3" , text: Zones.statusOf( zone ).text } ),
      ] } );
      if ( chosen ) button.setAttribute( "aria-current" , "true" );
      return Dom.el( "li" , { children: [ button ] } );
    } ) );
    if ( row ) this.paintPower( row );
    this.paintValues();
  },

  paintPower( zone ) {
    Dom.text( Dom.get( "zone-power-state" ) , Zones.statusOf( zone ).text );
    const button = ( text , look , click ) => Dom.el( "button" , { class: "btn btn-sm " + look , text , attrs: { type: "button" } , on: { click: async () => { if ( await this.settled() ) await click( this.row() ); } } } );
    const watched = zone.enabled && AlertTimes.watched( zone );
    Dom.swap( Dom.get( "zone-power-actions" ) ,
      zone.arrived_at && button( I18n.get( "zones.there_leave" ) , "btn-outline-secondary" , ( row ) => Zones.leave( row.id ) ),
      watched && button( I18n.get( "zones.watch_stop" ) , "btn-outline-danger" , ( row ) => Zones.watch( row.id , 0 ) ),
      zone.enabled && !watched && zone.alert_when === "times" && button( I18n.get( "zones.watch_go" ).replace( "{length}" , () => AlertTimes.lengthText( zone.watch_minutes ) ) , "btn-success" , ( row ) => Zones.watch( row.id , row.watch_minutes ) ),
      button( I18n.get( zone.enabled ? "zones.turn_off" : "zones.turn_on" ) , zone.enabled ? "btn-outline-secondary" : "btn-success" , ( row ) => Zones.toggle( row ) ),
      // Nothing has to be right about a zone that is going.
      Dom.el( "button" , { class: "btn btn-sm btn-outline-danger" , text: I18n.get( "zones.delete_button" ) , attrs: { type: "button" } , on: { click: () => {
        this.clean();
        return Zones.remove( this.row() );
      } } } ) );
    const holder = Dom.get( "zone-power-switch" );
    const made = Zones.switchRow( zone );
    // Taking it out and putting it back would lose the focus.
    if ( holder.firstElementChild !== made ) Dom.swap( holder , made );
  },

  // What each menu holds, on its button.
  paintValues() {
    if ( !this.on || !Zones.draft ) return;
    const draft = Zones.draft;
    const text = ( key , mark , value ) => I18n.get( "zones." + key ).replace( mark , () => value );
    const number = ( id ) => Units.round( Number( Dom.get( id ).value ) , 2 );
    const db = text( "value_db" , "{count}" , number( "zone-heard-db" ) );
    const mode = Zones.mode();
    const ceiling = Number( Dom.get( "zone-ceiling" ).value );
    const when = Dom.get( "zone-when" ).value;
    const values = {
      where: draft.shape === "polygon" ? I18n.get( "zones.value_shape" ) : Units.round( Units.metersToFar( draft.radius_m ) , 2 ) + " " + Units.far(),
      hearing: mode === "overhead" ? I18n.get( "zones.value_overhead" ) : mode === "military" ? text( "value_military" , "{value}" , db ) : db,
      aircraft: ZoneFilter.summary( ZoneFilter.read() ) || I18n.get( "zones.value_all" ),
      lead: text( "value_minutes" , "{count}" , number( "zone-lead-minutes" ) ),
      notify: Ways.summary( Ways.read() ),
      when: I18n.get( "zones.when_" + when ),
      quiet: Dom.get( "zone-quiet" ).checked ? Dom.get( "zone-quiet-from" ).value + "–" + Dom.get( "zone-quiet-to" ).value : I18n.get( "zones.value_off" ),
      limits: ceiling > 0 ? text( "value_below" , "{altitude}" , ceiling.toLocaleString() + " " + Units.near() ) : I18n.get( "zones.value_none" ),
    };
    Object.keys( values ).forEach( ( name ) => Dom.text( Dom.get( "zone-tool-" + name ) , values[ name ] ) );
  },
};
