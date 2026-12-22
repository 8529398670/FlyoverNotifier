// The Alerts screen: everything that alerts in one place, and History beside it.
// Zones paints its own list there and PlaneAlerts its own; this narrows both to
// what someone is looking for. Which tab is showing is nav.js's.
const AlertsPage = {
  init() {
    Dom.get( "alerts-find" ).addEventListener( "input" , () => this.filter() );
    Dom.get( "alerts-kind" ).addEventListener( "change" , () => this.filter() );
  },

  // Whether a row has every word: in its name or the line about it.
  finds( row , words ) {
    const text = Array.from( row.children ).slice( 0 , 2 ).map( ( part ) => part.textContent ).join( " " ).toLowerCase();
    return words.every( ( word ) => text.includes( word ) );
  },

  // After either list was painted, or what to look for changed. A row with the
  // form open in it stays.
  filter() {
    const words = Dom.get( "alerts-find" ).value.toLowerCase().split( /\s+/ ).filter( Boolean );
    const kind = Dom.get( "alerts-kind" ).value;
    const narrowed = words.length > 0;
    let shown = 0;
    [ [ "zone" , "all-zones" ] , [ "plane" , "plane-alerts-list" ] ].forEach( ( [ name , id ] ) => {
      const list = Dom.get( id );
      let left = 0;
      Array.from( list.children ).forEach( ( row ) => {
        const keep = this.finds( row , words ) || row.querySelector( "form:not(.zone-switch)" ) !== null;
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
