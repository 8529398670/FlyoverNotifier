// The Analysis screen: what usually flies near one zone, learned by the server
// while the zone was watched (server/analysis). The hours and weekdays are by
// this browser's clock.
const Analysis = {
  // How many regular flights show before "Show all".
  regularsFirst: 12,
  // How many hours must be watched before they say anything about a day.
  dayLeast: 6,
  reply: null,
  zones: [],
  allRegulars: false,
  // Counts requests, so a slow answer cannot replace a later one.
  asked: 0,

  init() {
    Dom.swap( Dom.get( "analysis-near" ) , ...this.distances().map( ( meters ) => Dom.el( "option" , {
      text: meters === 0 ? I18n.get( "analysis.near_over" ) : I18n.get( "analysis.near_within" ).replace( "{distance}" , Units.round( Units.metersToFar( meters ) , 0 ) + " " + Units.far() ),
      attrs: { value: String( Math.round( meters ) ) },
    } ) ) );
    Dom.get( "analysis-near" ).selectedIndex = 2;
    [ "analysis-zone" , "analysis-near" , "analysis-days" ].forEach( ( id ) => Dom.get( id ).addEventListener( "change" , () => {
      this.allRegulars = false;
      this.load();
    } ) );
    Dom.onPress( Dom.get( "analysis-regulars-all" ) , () => {
      this.allRegulars = true;
      this.paintRegulars();
    } );
    this.tips();
    Changes.watch( "zone_traffic" , { screen: "analysis" , refresh: () => this.load() } );
    // Zones are added and renamed on other screens.
    window.addEventListener( "nav" , ( event ) => { if ( event.detail.screen === "analysis" ) this.refresh(); } );
    return this.refresh();
  },

  // The server keeps what came within 10 miles.
  distances() {
    return [ 0 ].concat( ( Units.metric ? [ 2 , 5 , 16 ] : [ 1 , 3 , 10 ] ).map( ( far ) => Units.farToMeters( far ) ) );
  },

  async refresh() {
    const payload = await Api.request( "/api/zones" );
    this.zones = payload.zones.filter( ( zone ) => zone.shape !== "follow" );
    const select = Dom.get( "analysis-zone" );
    const before = select.value;
    Dom.swap( select , ...this.zones.map( ( zone ) => Dom.el( "option" , { text: zone.name , attrs: { value: zone.id } } ) ) );
    if ( this.zones.some( ( zone ) => zone.id === before ) ) select.value = before;
    Dom.show( Dom.get( "analysis-controls" ) , this.zones.length > 0 );
    Dom.show( Dom.get( "analysis-no-zones" ) , this.zones.length === 0 );
    if ( this.zones.length === 0 ) Dom.show( Dom.get( "analysis-results" ) , false );
    else await this.load();
  },

  async load() {
    const zone = Dom.get( "analysis-zone" ).value;
    if ( !zone ) return;
    const asked = ++this.asked;
    const query = { within_m: Dom.get( "analysis-near" ).value , days: Dom.get( "analysis-days" ).value , time_zone: Intl.DateTimeFormat().resolvedOptions().timeZone };
    try {
      const reply = await Api.request( "/api/zones/" + zone + "/analysis" + Api.query( query ) );
      if ( asked !== this.asked ) return;
      this.reply = reply;
      this.paint();
    } catch ( error ) {
      if ( asked === this.asked ) App.showError( error.message );
    }
  },

  paint() {
    const reply = this.reply;
    const zone = this.zones.find( ( each ) => each.id === reply.zone_id );
    Dom.show( Dom.get( "analysis-results" ) , reply.visits > 0 );
    Dom.text( Dom.get( "analysis-status" ) , this.status( reply , zone ) );
    if ( reply.visits === 0 ) return;
    this.paintTiles();
    this.paintRegulars();
    this.paintHours();
    this.paintWeek();
    this.paintCounts( "analysis-types" , reply.types , ( row ) => row.description || row.name , ( row ) => row.description ? row.name : "" );
    this.paintCounts( "analysis-flights" , reply.flights , ( row ) => row.name , ( row ) => row.description || row.type );
    this.paintCounts( "analysis-registrations" , reply.registrations , ( row ) => row.name , ( row ) => row.description || row.type );
    this.paintCounts( "analysis-directions" , reply.directions , ( row ) => I18n.get( "analysis.toward_" + row.direction ) , () => "" );
  },

  // How much it has to go on, and why that may be nothing.
  status( reply , zone ) {
    const lines = [];
    if ( reply.since === null ) lines.push( I18n.get( "analysis.status_nothing" ) );
    else {
      if ( reply.watched_hours < 1 ) lines.push( I18n.get( "analysis.status_started" ) );
      else lines.push( I18n.get( reply.watched_days === 1 ? "analysis.status_watched_one" : "analysis.status_watched" )
        .replace( "{hours}" , Math.round( reply.watched_hours ).toLocaleString() ).replace( "{days}" , String( reply.watched_days ) ) );
      if ( reply.visits === 0 ) lines.push( I18n.get( "analysis.status_no_visits" ) );
    }
    if ( zone && !zone.enabled ) lines.push( I18n.get( "analysis.status_off" ) );
    return lines.join( " " );
  },

  // ---- the clock, as this browser writes it

  hour( hour ) {
    return new Date( 2026 , 0 , 1 , hour ).toLocaleTimeString( [] , { hour: "numeric" } );
  },

  minute( minute ) {
    return new Date( 2026 , 0 , 1 , 0 , minute ).toLocaleTimeString( [] , { hour: "numeric" , minute: "2-digit" } );
  },

  // January 4, 2026 is a Sunday.
  weekday( weekday , length ) {
    return new Date( 2026 , 0 , 4 + weekday ).toLocaleDateString( [] , { weekday: length } );
  },

  // "Today", "Tomorrow" or the weekday.
  day( when ) {
    const start = ( date ) => new Date( date.getFullYear() , date.getMonth() , date.getDate() );
    const days = Math.round( ( start( when ) - start( new Date() ) ) / 86400000 );
    if ( days === 0 ) return I18n.get( "analysis.today" );
    if ( days === 1 ) return I18n.get( "analysis.tomorrow" );
    return this.weekday( when.getDay() , "long" );
  },

  // ---- the parts

  paintTiles() {
    const reply = this.reply;
    const tiles = [
      [ "per_day" , reply.watched_hours < this.dayLeast ? "–" : reply.per_day < 10 ? reply.per_day.toLocaleString() : Math.round( reply.per_day ).toLocaleString() , I18n.get( "analysis.tile_per_day_more" ).replace( "{count}" , reply.visits.toLocaleString() ) ],
      [ "busiest" , reply.busiest_hour === null ? "–" : this.hour( reply.busiest_hour ) , reply.busiest_hour === null ? "" : this.rate( reply.hours[ reply.busiest_hour ] ) ],
      [ "type" , reply.types.length ? reply.types[ 0 ].name : "–" , reply.types.length ? reply.types[ 0 ].description : "" ],
      [ "flight" , reply.flights.length ? reply.flights[ 0 ].name : "–" , reply.flights.length ? this.times( reply.flights[ 0 ].count ) : "" ],
      [ "altitude" , Units.height( reply.median_altitude_ft ) , I18n.get( "analysis.tile_overhead" ).replace( "{count}" , reply.overhead.toLocaleString() ) ],
      [ "military" , reply.military.toLocaleString() , "" ],
    ];
    Dom.swap( Dom.get( "analysis-tiles" ) , ...tiles.map( ( [ key , value , more ] ) => Dom.el( "div" , { class: "analysis-tile card" , children: [
      Dom.el( "div" , { class: "small text-body-secondary" , text: I18n.get( "analysis.tile_" + key ) } ),
      Dom.el( "div" , { class: "analysis-value" , text: value } ),
      Dom.el( "div" , { class: "small text-body-secondary text-truncate" , text: more , attrs: { title: more } } ),
    ] } ) ) );
  },

  times( count ) {
    return I18n.get( count === 1 ? "analysis.time_one" : "analysis.times" ).replace( "{count}" , count.toLocaleString() );
  },

  // What one hour of the day, or of the week, was like.
  rate( slot ) {
    if ( slot.per_hour === null ) return I18n.get( "analysis.rate_unknown" );
    return I18n.get( "analysis.rate" ).replace( "{count}" , slot.per_hour.toLocaleString() );
  },

  paintRegulars() {
    const rows = this.reply.regulars;
    const shown = this.allRegulars ? rows : rows.slice( 0 , this.regularsFirst );
    Dom.show( Dom.get( "analysis-regulars-empty" ) , rows.length === 0 );
    Dom.show( Dom.get( "analysis-regulars-table" ) , rows.length > 0 );
    Dom.show( Dom.get( "analysis-regulars-all" ) , shown.length < rows.length );
    Dom.text( Dom.get( "analysis-regulars-all" ) , I18n.get( "analysis.regulars_all" ).replace( "{count}" , String( rows.length ) ) );
    Dom.swap( Dom.get( "analysis-regulars-table" ).querySelector( "tbody" ) , ...shown.map( ( row ) => {
      const name = Dom.el( "div" , { class: "d-flex flex-wrap align-items-center gap-2" , children: [ AircraftIcons.svg( row.icon ) , Dom.el( "span" , { class: "fw-semibold" , text: row.name } ) ] } );
      if ( row.military ) name.appendChild( Dom.badge( I18n.get( "map.military" ) , "dark" ) );
      const next = new Date( row.next_at );
      const small = ( text ) => Dom.el( "div" , { class: "small text-body-secondary" , text } );
      const range = row.early_minute === row.late_minute ? "" : I18n.get( "analysis.usual_range" ).replace( "{from}" , this.minute( row.early_minute ) ).replace( "{to}" , this.minute( row.late_minute ) );
      return Dom.el( "tr" , { attrs: { "data-key": "regular-" + row.name + "-" + row.usual_minute } , children: [
        Dom.el( "td" , { children: [ name , small( row.description || row.type ) ] } ),
        Dom.el( "td" , { children: [ Dom.el( "div" , { text: this.day( next ) + " " + this.minute( next.getHours() * 60 + next.getMinutes() ) } ) , small( range ) ] } ),
        Dom.el( "td" , { text: I18n.get( "analysis.chance" ).replace( "{count}" , String( Math.round( row.chance * 100 ) ) ) } ),
        Dom.el( "td" , { text: I18n.get( "analysis.seen_days" ).replace( "{seen}" , String( row.seen_days ) ).replace( "{days}" , String( row.watched_days ) ) } ),
      ] } );
    } ) );
  },

  paintHours() {
    const hours = this.reply.hours;
    const most = Math.max( ...hours.map( ( slot ) => slot.per_hour || 0 ) );
    Dom.swap( Dom.get( "analysis-hours" ) , ...hours.map( ( slot ) => {
      const bar = Dom.el( "span" , { class: "analysis-bar" } );
      bar.style.height = ( most > 0 ? 100 * ( slot.per_hour || 0 ) / most : 0 ) + "%";
      const tip = this.hour( slot.hour ) + ": " + this.rate( slot );
      return Dom.el( "li" , { attrs: { "data-tip": tip } , children: [
        Dom.el( "span" , { class: "analysis-plot" + ( slot.per_hour === null ? " is-unknown" : "" ) , children: [ bar ] } ),
        Dom.el( "span" , { class: "analysis-tick" , text: slot.hour % 6 === 0 ? this.hour( slot.hour ) : "" , attrs: { "aria-hidden": "true" } } ),
        Dom.el( "span" , { class: "visually-hidden" , text: tip } ),
      ] } );
    } ) );
  },

  paintWeek() {
    const week = this.reply.week;
    const most = Math.max( ...week.flatMap( ( row ) => row.hours.map( ( slot ) => slot.per_hour || 0 ) ) );
    const head = [ Dom.el( "td" ) ].concat( [ 0 , 6 , 12 , 18 ].map( ( hour ) => Dom.el( "th" , { text: this.hour( hour ) , attrs: { scope: "colgroup" , colspan: "6" } } ) ) );
    Dom.swap( Dom.get( "analysis-week" ),
      Dom.el( "thead" , { children: [ Dom.el( "tr" , { children: head } ) ] } ),
      Dom.el( "tbody" , { children: week.map( ( row ) => Dom.el( "tr" , { children: [
        Dom.el( "th" , { text: this.weekday( row.weekday , "short" ) , attrs: { scope: "row" } } ),
      ].concat( row.hours.map( ( slot ) => {
        const tip = this.weekday( row.weekday , "long" ) + " " + this.hour( slot.hour ) + ": " + this.rate( slot );
        const cell = Dom.el( "td" , { class: slot.per_hour === null ? "is-unknown" : "" , attrs: { "data-tip": tip } , children: [ Dom.el( "span" , { class: "visually-hidden" , text: tip } ) ] } );
        if ( slot.per_hour !== null ) cell.style.setProperty( "--heat" , ( most > 0 ? 8 + 92 * slot.per_hour / most : 8 ) + "%" );
        return cell;
      } ) ) } ) ) } ) );
  },

  paintCounts( id , rows , label , more ) {
    const most = Math.max( 1 , ...rows.map( ( row ) => row.count ) );
    Dom.swap( Dom.get( id ) , ...( rows.length > 0 ? rows.map( ( row ) => {
      const bar = Dom.el( "span" , { class: "analysis-bar" } );
      bar.style.width = 100 * row.count / most + "%";
      const name = Dom.el( "span" , { class: "d-flex align-items-center gap-2 min-w-0" , children: [
        row.icon && AircraftIcons.svg( row.icon ),
        // The short code or callsign is never the part that is cut.
        Dom.el( "span" , { class: label( row ) === row.name ? "flex-shrink-0" : "text-truncate" , text: label( row ) , attrs: { title: label( row ) } } ),
        more( row ) && Dom.el( "span" , { class: "small text-body-secondary " + ( more( row ) === row.name ? "flex-shrink-0" : "text-truncate" ) , text: more( row ) , attrs: { title: more( row ) } } ),
      ].filter( Boolean ) } );
      return Dom.el( "li" , { children: [ name , Dom.el( "span" , { class: "analysis-count" , text: row.count.toLocaleString() } ) , Dom.el( "span" , { class: "analysis-track" , children: [ bar ] } ) ] } );
    } ) : [ Dom.el( "li" , { class: "text-body-secondary" , text: I18n.get( "analysis.none_known" ) } ) ] ) );
  },

  // One note for every bar and square, over the one that is pointed at or
  // tapped. Screen readers have the same words in the mark itself.
  tips() {
    const tip = Dom.get( "analysis-tip" );
    const results = Dom.get( "analysis-results" );
    const show = ( event ) => {
      const mark = event.target.closest( "[data-tip]" );
      Dom.show( tip , mark !== null );
      if ( !mark ) return;
      Dom.text( tip , mark.getAttribute( "data-tip" ) );
      const at = mark.getBoundingClientRect();
      const half = tip.offsetWidth / 2;
      tip.style.left = Math.min( Math.max( at.left + at.width / 2 , half + 8 ) , document.documentElement.clientWidth - half - 8 ) + "px";
      tip.style.top = at.top - tip.offsetHeight - 6 + "px";
    };
    results.addEventListener( "pointerover" , show );
    results.addEventListener( "click" , show );
    results.addEventListener( "pointerleave" , () => Dom.show( tip , false ) );
    window.addEventListener( "scroll" , () => Dom.show( tip , false ) , { passive: true } );
  },
};
