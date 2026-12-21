// Which aircraft a zone alerts about (its filter): the controls for it in the
// zone's form, or in the toolbar's Aircraft menu on a wide screen. Any one
// entry is enough, and with none the zone is for every aircraft.
const ZoneFilter = {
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
    ClassGroups.fill( Dom.get( "zone-filter-classes" ) , "zone-filter" , filter.classes );
  },

  // What the controls say, with the entries as the server keeps them.
  read() {
    const filter = this.of( {
      military: Dom.get( "zone-filter-military" ).checked,
      classes: ClassGroups.read( Dom.get( "zone-filter-classes" ) ),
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
