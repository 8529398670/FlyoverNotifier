// Past alerts: every aircraft the person was warned about.
const Alerts = {
  init() {
    Dom.show( Dom.get( "alerts-panel" ) , true );
    Replay.init();
    Pager.search( "alerts-table" , "alerts-search" , () => this.refresh() );
    Pager.sortable( "alerts-table" , () => this.refresh() );
    Changes.watch( "flyover_alerts" , { screen: "alerts" , refresh: () => this.refresh() } );
    return this.refresh();
  },

  warning( alert ) {
    if ( alert.quiet ) return Dom.badge( I18n.get( "alerts.quiet" ) , "secondary" );
    const seconds = Math.max( 0 , Math.round( ( new Date( alert.pass_at ) - new Date( alert.created_at ) ) / 1000 ) );
    const text = seconds < 90
      ? I18n.get( "alerts.warning_seconds" ).replace( "{count}" , String( seconds ) )
      : I18n.get( "alerts.warning_minutes" ).replace( "{count}" , String( Math.round( seconds / 60 ) ) );
    return Dom.el( "span" , { text } );
  },

  // An alert from before flights were recorded has only its path to show.
  replayButton( alert ) {
    const text = I18n.get( alert.recorded ? "replay.button" : "replay.button_path" );
    return Dom.el( "button" , {
      class: "btn btn-sm btn-outline-secondary text-nowrap",
      attrs: { type: "button" , "aria-label": text + ": " + alert.name },
      text,
      on: { click: () => Replay.open( alert ) },
    } );
  },

  refresh() {
    return Pager.load( "alerts-table" , "alerts" ,
      ( offset ) => Api.request( "/api/alerts" + Api.query( Object.assign( { offset } , Pager.params( "alerts-table" ) ) ) ) ,
      ( alert ) => {
        const name = Dom.el( "div" , { class: "d-flex flex-wrap align-items-center gap-2" , children: [ AircraftIcons.svg( alert.icon ) , Dom.el( "span" , { class: "fw-semibold" , text: alert.name } ) ] } );
        if ( alert.military ) name.appendChild( Dom.badge( I18n.get( "map.military" ) , "dark" ) );
        Dom.get( "alerts-table" ).querySelector( "tbody" ).appendChild( Dom.el( "tr" , { attrs: { "data-key": "alert-" + alert.id } , children: [
          Dom.el( "td" , { children: [ name , Dom.el( "div" , { class: "small text-body-secondary" , text: alert.description || alert.type } ) ] } ),
          Dom.el( "td" , { class: "text-break alert-zone" , text: [ alert.zone_name , alert.map_name ].filter( Boolean ).join( " · " ) } ),
          Dom.el( "td" , { children: [ Dom.when( alert.created_at ) ] } ),
          Dom.el( "td" , { text: alert.overhead ? I18n.get( "alerts.over" ) : Units.distance( alert.distance_m ) } ),
          Dom.el( "td" , { text: Units.height( alert.altitude_ft ) } ),
          Dom.el( "td" , { children: [ this.warning( alert ) ] } ),
          Dom.el( "td" , { class: "text-md-end" , children: [ this.replayButton( alert ) ] } ),
        ] } ) );
      } );
  },
};
