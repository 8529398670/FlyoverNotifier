// History, a tab of the Alerts screen: every aircraft the person was warned about.
const Alerts = {
  // The ids of those whose aircraft is in the air now, asked for again every
  // minute while the screen is open.
  flying: new Set(),
  flyingMs: 60000,

  init() {
    Dom.show( Dom.get( "alerts-panel" ) , true );
    Replay.init();
    Pager.search( "alerts-table" , "alerts-search" , () => this.refresh() );
    Pager.sortable( "alerts-table" , () => this.refresh() );
    Changes.watch( "flyover_alerts" , { screen: "alerts" , refresh: () => this.refresh() } );
    window.setInterval( () => {
      if ( Nav.current() === "alerts" && Nav.tab === "history" && !document.hidden ) this.askFlying();
    } , this.flyingMs );
    // Its aircraft may have landed since the tab was last open.
    window.addEventListener( "nav" , ( event ) => {
      if ( event.detail.screen === "alerts" && Nav.tab === "history" ) this.askFlying();
    } );
    return this.refresh();
  },

  async askFlying() {
    try {
      const reply = await Api.request( "/api/alerts/flying" );
      this.flying = new Set( reply.ids );
    } catch ( error ) { return; /* the replay can still be opened */ }
    Dom.get( "alerts-table" ).querySelectorAll( "[data-live]" ).forEach( ( button ) => Dom.show( button , this.flying.has( button.dataset.live ) ) );
  },

  liveButton( alert ) {
    const button = Dom.el( "button" , {
      class: "btn btn-sm btn-outline-danger live-button",
      attrs: { type: "button" , "data-live": alert.id , "aria-label": I18n.get( "replay.live_button" ) + ": " + alert.name },
      children: [ Dom.el( "span" , { class: "live-dot" , attrs: { "aria-hidden": "true" } } ) , Dom.el( "span" , { text: I18n.get( "replay.live_button" ) } ) ],
      on: { click: () => Replay.open( alert , true ) },
    } );
    Dom.show( button , this.flying.has( alert.id ) );
    return button;
  },

  // A chosen aircraft is told about as it comes near, not ahead of a pass.
  warning( alert ) {
    if ( alert.quiet ) return Dom.badge( I18n.get( "alerts.quiet" ) , "secondary" );
    if ( alert.plane_alert_id ) return Dom.el( "span" , { class: "text-body-secondary" , text: I18n.get( [ "landing" , "takeoff" , "inbound" ].includes( alert.event ) ? "alerts.event_" + alert.event : "alerts.plane_warning" ) } );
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

  async refresh() {
    await this.load();
    this.askFlying();
  },

  load() {
    return Pager.load( "alerts-table" , "alerts" ,
      ( offset ) => Api.request( "/api/alerts" + Api.query( Object.assign( { offset } , Pager.params( "alerts-table" ) ) ) ) ,
      ( alert ) => {
        const name = Dom.el( "div" , { class: "d-flex flex-wrap align-items-center gap-2" , children: [ AircraftIcons.svg( alert.icon ) , Dom.el( "span" , { class: "fw-semibold" , text: alert.name } ) ] } );
        if ( alert.military ) name.appendChild( Dom.badge( I18n.get( "map.military" ) , "dark" ) );
        Dom.get( "alerts-table" ).querySelector( "tbody" ).appendChild( Dom.el( "tr" , { attrs: { "data-key": "alert-" + alert.id } , children: [
          Dom.el( "td" , { children: [ name , Dom.el( "div" , { class: "small text-body-secondary" , text: alert.description || alert.type } ) ] } ),
          Dom.el( "td" , { class: "text-break alert-zone" , children: [
            Dom.el( "div" , { text: alert.zone_name } ),
            alert.plane_alert_id ? Dom.el( "div" , { class: "small text-body-secondary" , text: I18n.get( "alerts.plane_from" ).replace( "{alert}" , () => alert.plane_alert_name ) } ) : null,
          ].filter( Boolean ) } ),
          Dom.el( "td" , { children: [ Dom.when( alert.created_at ) ] } ),
          Dom.el( "td" , { text: alert.overhead ? I18n.get( "alerts.over" ) : Units.distance( alert.distance_m ) } ),
          Dom.el( "td" , { text: Units.height( alert.altitude_ft ) } ),
          Dom.el( "td" , { children: [ this.warning( alert ) ] } ),
          Dom.el( "td" , { class: "text-md-end" , children: [ Dom.el( "div" , { class: "d-flex flex-wrap justify-content-md-end gap-2" , children: [ this.liveButton( alert ) , this.replayButton( alert ) ] } ) ] } ),
        ] } ) );
      } );
  },
};
