// The Alerts screen: everything that alerts in one place, and History beside it.
// Zones paints its own list there and PlaneAlerts its own; this narrows both to
// what someone is looking for. Which tab is showing is nav.js's.
const AlertsPage = {
  init() {
    Dom.get( "alerts-find" ).addEventListener( "input" , () => this.filter() );
    [ "alerts-kind" , "alerts-map" ].forEach( ( id ) => Dom.get( id ).addEventListener( "change" , () => this.filter() ) );
  },

  // Whether a row has every word: in its name or the line about it.
  finds( row , words ) {
    const text = Array.from( row.children ).slice( 0 , 2 ).map( ( part ) => part.textContent ).join( " " ).toLowerCase();
    return words.every( ( word ) => text.includes( word ) );
  },

  // The maps to choose from: any, each, and those on none.
  paintMaps() {
    const select = Dom.get( "alerts-map" );
    const options = [ [ "" , I18n.get( "maps.filter_any" ) ] ].concat( Maps.rows.map( ( map ) => [ map.id , map.name ] ) , [ [ "none" , I18n.get( "maps.filter_none" ) ] ] );
    const key = JSON.stringify( options );
    if ( select.made === key ) return;
    select.made = key;
    const chosen = select.value;
    select.replaceChildren( ...options.map( ( [ value , text ] ) => Dom.el( "option" , { text , attrs: { value } } ) ) );
    select.value = options.some( ( [ value ] ) => value === chosen ) ? chosen : "";
    Dom.show( select , Maps.rows.length > 0 );
  },

  onMap( row , field , map ) {
    if ( map === "" ) return true;
    const id = row.getAttribute( "data-key" ).replace( /^(zone|plane-alert)-/ , "" );
    const on = Maps.having( field , id );
    return map === "none" ? on.length === 0 : on.some( ( each ) => each.id === map );
  },

  // After either list was painted, or what to look for changed. A row with the
  // form open in it stays.
  filter() {
    const words = Dom.get( "alerts-find" ).value.toLowerCase().split( /\s+/ ).filter( Boolean );
    const kind = Dom.get( "alerts-kind" ).value;
    this.paintMaps();
    const map = Dom.get( "alerts-map" ).value;
    const narrowed = words.length > 0 || map !== "";
    let shown = 0;
    [ [ "zone" , "all-zones" , "zone_ids" ] , [ "plane" , "plane-alerts-list" , "plane_alert_ids" ] ].forEach( ( [ name , id , field ] ) => {
      const list = Dom.get( id );
      let left = 0;
      Array.from( list.children ).forEach( ( row ) => {
        const keep = ( this.finds( row , words ) && this.onMap( row , field , map ) ) || row.querySelector( "form:not(.zone-switch)" ) !== null;
        row.hidden = !keep;
        if ( keep ) left += 1;
      } );
      const show = ( kind === "" || kind === name ) && ( left > 0 || !narrowed );
      Dom.show( list.closest( ".card" ) , show );
      if ( show ) shown += 1;
    } );
    Dom.show( Dom.get( "alerts-none-match" ) , shown === 0 );
  },
};
