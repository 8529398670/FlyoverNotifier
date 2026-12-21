// Which aircraft a zone alerts about (its filter): the controls for it in the
// zone's form, or in the toolbar's Aircraft menu on a wide screen. Any one
// entry is enough, and with none the zone is for every aircraft.
const ZoneFilter = {
  // Every class there is, from GET /api/zones.
  classes: [],
  // The fields that take several entries, as typed with commas.
  lists: [ "types" , "callsigns" , "registrations" ],

  init() {
    const group = document.querySelector( '[data-zone-group="aircraft"]' );
    [ "input" , "change" ].forEach( ( kind ) => group.addEventListener( kind , () => Zones.paintForm() ) );
  },

  // A copy with the fields always in one order, so that two can be compared as
  // text. Without a filter, the empty one.
  of( filter = {} ) {
    const copy = { military: Boolean( filter.military ) };
    [ "classes" ].concat( this.lists ).forEach( ( field ) => { copy[ field ] = Array.from( filter[ field ] || [] ); } );
    return copy;
  },

  empty( filter ) {
    return !filter.military && filter.classes.length === 0 && this.lists.every( ( field ) => filter[ field ].length === 0 );
  },

  // What it lets through, in a line. "" for everything.
  summary( filter ) {
    return [ filter.military ? I18n.get( "zones.filter_military_short" ) : "" ]
      .concat( filter.classes.map( ( each ) => AircraftIcons.label( each ) ) , filter.types , filter.callsigns , filter.registrations )
      .filter( Boolean ).join( ", " );
  },

  fill( filter ) {
    Dom.get( "zone-filter-military" ).checked = filter.military;
    this.lists.forEach( ( field ) => { Dom.get( "zone-filter-" + field ).value = filter[ field ].join( ", " ); } );
    Dom.get( "zone-filter-classes-fold" ).open = filter.classes.length > 0;
    Dom.get( "zone-filter-classes" ).replaceChildren( ...this.classes.map( ( each ) => {
      const id = "zone-filter-class-" + each;
      const input = Dom.el( "input" , { class: "form-check-input" , attrs: { id , type: "checkbox" , value: each } } );
      input.checked = filter.classes.includes( each );
      return Dom.el( "div" , { class: "form-check mb-0" , children: [ input , Dom.el( "label" , { class: "form-check-label" , text: AircraftIcons.label( each ) , attrs: { for: id } } ) ] } );
    } ) );
  },

  // What the controls say, with the entries as the server keeps them.
  read() {
    const filter = this.of( {
      military: Dom.get( "zone-filter-military" ).checked,
      classes: Dom.all( "input:checked" , Dom.get( "zone-filter-classes" ) ).map( ( input ) => input.value ),
    } );
    this.lists.forEach( ( field ) => {
      filter[ field ] = Array.from( new Set( Dom.get( "zone-filter-" + field ).value.toUpperCase().split( /[,;\s]+/ ).filter( Boolean ) ) );
    } );
    return filter;
  },

  // Whether every entry is one the server takes. One can be half typed.
  valid() {
    return this.lists.every( ( field ) => Dom.get( "zone-filter-" + field ).checkValidity() );
  },

  // Says so when the zone is for military aircraft only, which the filter
  // cannot add others to.
  paint( mode ) {
    Dom.show( Dom.get( "zone-filter-mode" ) , mode === "military" && !this.empty( this.read() ) );
  },
};
