// The box in an alert's form that finds an airport as its code, name or city
// is typed. What is typed counts for nothing until one is chosen.
const AirportPicker = {
  // The chosen airport as the API gives it, null for none.
  chosen: null,
  options: [],
  active: -1,
  // Goes up with every letter, so a late answer to an old one is dropped.
  turn: 0,
  timer: 0,
  waitMs: 200,
  onChange: () => {},

  init( onChange ) {
    this.onChange = onChange;
    const input = Dom.get( "plane-airport" );
    input.addEventListener( "input" , () => this.onInput() );
    input.addEventListener( "keydown" , ( event ) => this.onKey( event ) );
    input.addEventListener( "blur" , () => this.close() );
    // Without this the box loses the focus, and the list is gone before the
    // click on it arrives.
    Dom.get( "plane-airport-found" ).addEventListener( "mousedown" , ( event ) => event.preventDefault() );
  },

  say( key , airport ) {
    return I18n.get( "plane_alerts." + key ).replace( "{name}" , () => airport.name ).replace( "{code}" , () => airport.code ).replace( "{city}" , () => airport.city );
  },

  set( airport ) {
    this.chosen = airport;
    Dom.get( "plane-airport" ).value = airport ? this.say( "airport_chosen" , airport ) : "";
    this.close();
  },

  pick( airport ) {
    this.set( airport );
    this.onChange();
  },

  open() {
    return !Dom.get( "plane-airport-found" ).hidden;
  },

  close() {
    this.turn++;
    window.clearTimeout( this.timer );
    this.options = [];
    this.active = -1;
    Dom.show( Dom.get( "plane-airport-found" ) , false );
    Dom.get( "plane-airport" ).setAttribute( "aria-expanded" , "false" );
    Dom.get( "plane-airport" ).removeAttribute( "aria-activedescendant" );
  },

  onInput() {
    this.close();
    this.chosen = null;
    this.onChange();
    const query = Dom.get( "plane-airport" ).value.trim();
    if ( query.length < 2 ) return;
    const turn = this.turn;
    this.timer = window.setTimeout( async () => {
      let found = [];
      let status = "";
      try {
        found = ( await Api.request( "/api/airports" + Api.query( { q: query } ) ) ).airports;
        if ( found.length === 0 ) status = I18n.get( "plane_alerts.airport_none" );
      } catch ( error ) { status = error.message; }
      if ( turn === this.turn ) this.paint( found , status );
    } , this.waitMs );
  },

  paint( airports , status ) {
    this.options = airports;
    Dom.text( Dom.get( "plane-airport-status" ) , status );
    Dom.show( Dom.get( "plane-airport-status" ) , status !== "" );
    Dom.get( "plane-airport-list" ).replaceChildren( ...airports.map( ( airport , index ) => Dom.el( "li" , {
      attrs: { id: "plane-airport-option-" + index , role: "option" , "aria-selected": "false" },
      text: this.say( airport.city ? "airport_option" : "airport_chosen" , airport ),
      on: { click: () => this.pick( airport ) },
    } ) ) );
    Dom.show( Dom.get( "plane-airport-found" ) , true );
    Dom.get( "plane-airport" ).setAttribute( "aria-expanded" , "true" );
    this.mark( airports.length > 0 ? 0 : -1 );
  },

  mark( index ) {
    this.active = index;
    Dom.all( "[role=option]" , Dom.get( "plane-airport-list" ) ).forEach( ( row , each ) => {
      row.setAttribute( "aria-selected" , String( each === index ) );
      if ( each === index ) row.scrollIntoView( { block: "nearest" } );
    } );
    const input = Dom.get( "plane-airport" );
    if ( index < 0 ) input.removeAttribute( "aria-activedescendant" );
    else input.setAttribute( "aria-activedescendant" , "plane-airport-option-" + index );
  },

  onKey( event ) {
    if ( event.isComposing || !this.open() ) return;
    const count = this.options.length;
    if ( event.key === "Escape" ) {
      event.preventDefault();
      this.close();
    } else if ( ( event.key === "ArrowDown" || event.key === "ArrowUp" ) && count > 0 ) {
      event.preventDefault();
      this.mark( ( this.active + ( event.key === "ArrowDown" ? 1 : -1 ) + count ) % count );
    } else if ( event.key === "Enter" && this.active >= 0 ) {
      event.preventDefault();
      this.pick( this.options[ this.active ] );
    }
  },
};
