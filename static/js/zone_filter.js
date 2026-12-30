// Which aircraft a zone alerts about (its filter): the controls for it in the
// zone's form, or in the toolbar's Aircraft menu on a wide screen. Any one
// entry is enough, and with none the zone is for every aircraft. Leaving out
// medical aircraft is apart from the entries.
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
    const copy = { military: Boolean( filter.military ) , skip_medical: Boolean( filter.skip_medical ) , skip_hidden_owner: Boolean( filter.skip_hidden_owner ) };
    [ "classes" ].concat( this.lists ).forEach( ( field ) => { copy[ field ] = Array.from( filter[ field ] || [] ); } );
    return copy;
  },

  // Whether it has no entries.
  empty( filter ) {
    return !filter.military && filter.classes.length === 0 && this.lists.every( ( field ) => filter[ field ].length === 0 );
  },

  // The entries, in a line. "" for every aircraft.
  entries( filter ) {
    return [ filter.military ? I18n.get( "zones.filter_military_short" ) : "" ]
      .concat( filter.classes.map( ( each ) => AircraftIcons.label( each ) ) , filter.types , filter.callsigns , filter.registrations )
      .filter( Boolean ).join( ", " );
  },

  // Which medical aircraft it leaves out. "" for none.
  medical( filter ) {
    if ( !filter.skip_medical ) return "";
    return I18n.get( filter.skip_hidden_owner ? "zones.summary_skip_hidden" : "zones.summary_skip_medical" );
  },

  // What it does, for the toolbar's button. "" for nothing.
  summary( filter ) {
    return [ this.entries( filter ) , this.medical( filter ) ].filter( Boolean ).join( ", " );
  },

  fill( filter ) {
    Dom.get( "zone-filter-military" ).checked = filter.military;
    Dom.get( "zone-filter-medical" ).checked = !filter.skip_medical;
    Dom.get( "zone-filter-hidden" ).checked = filter.skip_hidden_owner;
    this.lists.forEach( ( field ) => { Dom.get( "zone-filter-" + field ).value = filter[ field ].join( ", " ); } );
    Dom.get( "zone-filter-classes-fold" ).open = filter.classes.length > 0;
    ClassGroups.fill( Dom.get( "zone-filter-classes" ) , "zone-filter" , filter.classes );
  },

  // What the controls say, with the entries as the server keeps them.
  read() {
    const filter = this.of( {
      military: Dom.get( "zone-filter-military" ).checked,
      skip_medical: !Dom.get( "zone-filter-medical" ).checked,
      skip_hidden_owner: Dom.get( "zone-filter-hidden" ).checked,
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

  // Offers to assume medical ones only while those are off. Says so when the zone is for military aircraft only, which the filter
  // cannot add others to.
  paint( mode ) {
    Dom.show( Dom.get( "zone-filter-hidden-row" ) , !Dom.get( "zone-filter-medical" ).checked );
    Dom.show( Dom.get( "zone-filter-mode" ) , mode === "military" && !this.empty( this.read() ) );
  },
};
