// The place search over the map: type a country, city or address and go there.
//
// What someone searched for before shows at once, as they type or when they
// come to the empty box, and asks nobody. Below it come suggestions from the
// service they chose (place_providers.js), where that service allows asking
// while someone types. Enter asks for the full search.
const Places = {
  // Where the last pick went, for naming a map made there.
  last: null,
  provider: "",
  suggests: false,
  // Suggestions start at this many letters, once the typing pauses.
  fromLetters: 3,
  pauseMs: 300,
  pastMost: 5,
  // Zoomed out further than this, the map is nowhere in particular.
  nearZoom: 6,
  past: [],
  pastLoaded: false,
  options: [],
  active: -1,
  // Counts what was typed and picked, so an answer that comes late is dropped.
  turn: 0,
  timer: null,

  init() {
    const input = Dom.get( "places-query" );
    Dom.onSubmit( Dom.get( "places-form" ) , ( event ) => this.onSearch( event ) );
    input.addEventListener( "input" , () => this.onInput() );
    input.addEventListener( "focus" , () => this.onFocus() );
    input.addEventListener( "keydown" , ( event ) => this.onKey( event ) );
    // A press on a match must not take the focus from the box, which would
    // close the list before the click.
    Dom.get( "places-found" ).addEventListener( "mousedown" , ( event ) => event.preventDefault() );
    document.addEventListener( "click" , ( event ) => {
      // Its path, not its target: picking can replace the row that was clicked.
      if ( !event.composedPath().includes( Dom.get( "places" ) ) ) this.close();
    } );
    Dom.get( "places" ).addEventListener( "focusout" , ( event ) => {
      if ( event.relatedTarget && !Dom.get( "places" ).contains( event.relatedTarget ) ) this.close();
    } );
  },

  // Zones.refresh loads who searches, and whether anyone does.
  take( payload ) {
    Dom.show( Dom.get( "places" ) , payload.place_search );
    if ( this.provider !== payload.place_provider ) {
      this.close();
      this.past = [];
    }
    this.provider = payload.place_provider;
    this.suggests = payload.place_suggest;
    // Searches are per service, and can be cleared on another screen.
    this.pastLoaded = false;
    FlyoverMap.setBase( this.provider );
  },

  // What to ask: the words, and roughly where the map is, for places nearby
  // to come first.
  question( query ) {
    const asked = { query };
    const map = FlyoverMap.map;
    if ( map && map.getZoom() >= this.nearZoom ) {
      const center = map.getCenter().wrap();
      asked.near = { lat: Number( center.lat.toFixed( 1 ) ) , lon: Number( center.lng.toFixed( 1 ) ) };
    }
    return asked;
  },

  typed() {
    return Dom.get( "places-query" ).value.trim();
  },

  open() {
    return !Dom.get( "places-found" ).hidden;
  },

  close() {
    this.turn++;
    window.clearTimeout( this.timer );
    this.options = [];
    this.mark( -1 );
    Dom.show( Dom.get( "places-found" ) , false );
    Dom.get( "places-query" ).setAttribute( "aria-expanded" , "false" );
  },

  async onFocus() {
    Dom.get( "places-query" ).select();
    const turn = this.turn;
    await this.loadPast();
    if ( document.activeElement !== Dom.get( "places-query" ) || this.open() ) return;
    // Typed while they were loading: what was offered left them out.
    if ( turn === this.turn ) this.paintPast();
    else this.onInput();
  },

  async loadPast() {
    if ( this.pastLoaded ) return;
    this.pastLoaded = true;
    try {
      this.past = ( await Api.request( "/api/places/history" ) ).searches;
    } catch ( error ) {
      // A convenience: the search works without it.
      this.pastLoaded = false;
    }
  },

  // ---- what to offer

  plain( text ) {
    return text.toLowerCase().split( /\s+/ ).filter( Boolean ).join( " " );
  },

  // Past searches that fit what is typed so far, the last used first. With
  // nothing typed, the latest; one that found several places offers the list.
  pastOptions( query ) {
    const wanted = this.plain( query );
    const options = [];
    const add = ( option ) => {
      if ( options.length < this.pastMost && !options.some( ( each ) => each.label === option.label ) ) options.push( option );
    };
    this.past.forEach( ( search ) => {
      if ( wanted === "" && search.places.length > 1 ) {
        add( { past: true , label: search.query , search } );
        return;
      }
      const asked = this.plain( search.query ).startsWith( wanted );
      search.places.forEach( ( place ) => {
        if ( asked || this.plain( place.label ).includes( wanted ) ) add( { past: true , label: place.label , place , query: search.query } );
      } );
    } );
    return options;
  },

  paintPast() {
    const options = this.pastOptions( this.typed() );
    if ( options.length > 0 ) this.paint( options , "" );
    return options;
  },

  onInput() {
    this.close();
    const query = this.typed();
    const past = this.paintPast();
    if ( !this.suggests || query.length < this.fromLetters ) return;
    const turn = this.turn;
    this.timer = window.setTimeout( async () => {
      let found = [];
      let status = "";
      try {
        found = ( await Api.post( "/api/places/suggest" , this.question( query ) ) ).places;
      } catch ( error ) { status = error.message; }
      if ( turn !== this.turn ) return;
      const fresh = found.filter( ( place ) => !past.some( ( option ) => option.label === place.label ) );
      const options = past.concat( fresh.map( ( place ) => ( { label: place.label , suggestion: place , query } ) ) );
      // Suggestions miss many house numbers, which the full search finds.
      options.push( { full: true , label: I18n.get( "places.full" ).replace( "{query}" , () => query ) } );
      // The past ones stay where they are, and so does the marked one.
      const active = this.active;
      this.paint( options , status );
      this.mark( active );
    } , this.pauseMs );
  },

  onSearch( event ) {
    event.preventDefault();
    this.search();
  },

  async search() {
    const query = this.typed();
    if ( !query ) return;
    this.close();
    const turn = this.turn;
    try {
      const found = await Api.post( "/api/places/search" , this.question( query ) );
      this.pastLoaded = false;
      // Typed over while it was looking.
      if ( turn !== this.turn ) return;
      this.paint( found.places.map( ( place ) => ( { label: place.label , place , query , past: found.past } ) ) , I18n.get( found.places.length > 0 ? "places.choose" : "places.none" ) );
    } catch ( error ) { App.showError( error.message ); }
  },

  // ---- the list

  paint( options , status ) {
    this.options = options;
    Dom.text( Dom.get( "places-status" ) , status );
    Dom.show( Dom.get( "places-status" ) , status !== "" );
    Dom.swap( Dom.get( "places-list" ) , ...options.map( ( option , index ) => {
      const children = [ Dom.el( "span" , { class: "places-label" , text: option.label } ) ];
      if ( option.past ) children.unshift( Dom.el( "i" , { class: "bi bi-clock-history" , attrs: { role: "img" , "aria-label": I18n.get( "places.past" ) , title: I18n.get( "places.past" ) } } ) );
      if ( option.full ) children.unshift( Dom.el( "i" , { class: "bi bi-search" , attrs: { "aria-hidden": "true" } } ) );
      return Dom.el( "li" , { attrs: { id: "places-option-" + index , role: "option" , "aria-selected": "false" } , children , on: { click: () => this.pick( option ) } } );
    } ) );
    // Google wants its name beside what it found.
    Dom.show( Dom.get( "places-google" ) , this.provider === "google" && options.length > 0 );
    this.mark( -1 );
    Dom.show( Dom.get( "places-found" ) , true );
    Dom.get( "places-query" ).setAttribute( "aria-expanded" , "true" );
  },

  mark( index ) {
    this.active = index;
    Dom.all( "[role=option]" , Dom.get( "places-list" ) ).forEach( ( row , each ) => {
      row.setAttribute( "aria-selected" , String( each === index ) );
      if ( each === index ) row.scrollIntoView( { block: "nearest" } );
    } );
    const input = Dom.get( "places-query" );
    if ( index < 0 ) input.removeAttribute( "aria-activedescendant" );
    else input.setAttribute( "aria-activedescendant" , "places-option-" + index );
  },

  onKey( event ) {
    if ( event.isComposing ) return;
    if ( event.key === "Escape" && this.open() ) {
      event.preventDefault();
      this.close();
    }
    if ( event.key === "ArrowDown" || event.key === "ArrowUp" ) {
      event.preventDefault();
      if ( !this.open() ) this.paintPast();
      const count = this.options.length;
      if ( count === 0 ) return;
      // One step past either end is the box itself.
      const step = event.key === "ArrowDown" ? 1 : -1;
      this.mark( ( this.active + 1 + step + count + 1 ) % ( count + 1 ) - 1 );
    }
    if ( event.key === "Enter" && this.active >= 0 ) {
      event.preventDefault();
      this.pick( this.options[ this.active ] );
    }
  },

  async pick( option ) {
    this.close();
    if ( option.full ) {
      this.search();
      return;
    }
    if ( option.search ) {
      Dom.get( "places-query" ).value = option.search.query;
      this.paint( option.search.places.map( ( place ) => ( { past: true , label: place.label , place , query: option.search.query } ) ) , I18n.get( "places.choose" ) );
      return;
    }
    const turn = this.turn;
    const suggestion = option.suggestion;
    if ( !suggestion ) {
      this.go( option.place , option.query );
      return;
    }
    const body = { query: option.query };
    if ( suggestion.id ) body.id = suggestion.id;
    else {
      body.place = suggestion;
      this.go( suggestion , option.query );
    }
    // Picking is what puts a suggestion with the past searches.
    try {
      const place = await Api.post( "/api/places/resolve" , body );
      this.pastLoaded = false;
      if ( suggestion.id && turn === this.turn ) this.go( place , option.query );
    } catch ( error ) {
      if ( suggestion.id ) App.showError( error.message );
    }
  },

  go( place , query ) {
    this.close();
    // Google's own names may not go on another map, where a zone's name can end
    // up, so a zone is named after what was typed.
    const name = this.provider === "google" ? query : place.name;
    Dom.get( "places-query" ).value = place.label.slice( 0 , 200 );
    Zones.placed( place.center , name );
    const view = place.view;
    FlyoverMap.map.fitBounds( [ [ view.south , view.west ] , [ view.north , view.east ] ] , { maxZoom: 14 } );
  },
};
