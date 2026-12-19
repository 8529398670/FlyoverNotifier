// When a zone alerts: the set times as its form edits them, a list of days with
// a start and an end, and how times and watches read in words.
const AlertTimes = {
  // The times in the form, as the API takes them.
  windows: [],
  most: 10,

  init() {
    Dom.get( "zone-windows-add" ).addEventListener( "click" , () => {
      this.windows.push( this.fresh() );
      this.paint();
      ZoneBar.touched();
    } );
  },

  fresh() {
    return { days: [ 1 , 2 , 3 , 4 , 5 ] , from: "07:00" , to: "09:00" };
  },

  fill( windows ) {
    // A copy: the saved row must not change under the form.
    this.windows = windows.length > 0 ? JSON.parse( JSON.stringify( windows ) ) : [ this.fresh() ];
    this.paint();
  },

  // The times, or null once it has said what is wrong with them.
  read() {
    const windows = this.windows;
    if ( windows.some( ( each ) => each.days.length === 0 ) ) {
      App.showError( I18n.get( "zones.window_need_days" ) );
      return null;
    }
    return this.copy();
  },

  copy() {
    return JSON.parse( JSON.stringify( this.windows ) );
  },

  // Whether nothing is left to fill in.
  complete() {
    return this.windows.every( ( each ) => each.days.length > 0 && each.from !== "" && each.to !== "" );
  },

  paint() {
    const windows = this.windows;
    const part = ( index , name ) => "zone-window-" + index + "-" + name;
    Dom.get( "zone-windows-list" ).replaceChildren( ...windows.map( ( each , index ) => {
      const days = [ 0 , 1 , 2 , 3 , 4 , 5 , 6 ].flatMap( ( day ) => {
        const box = Dom.el( "input" , { class: "btn-check" , attrs: { type: "checkbox" , id: part( index , "day-" + day ) , autocomplete: "off" } , on: { change: () => {
          each.days = box.checked ? [ ...each.days , day ].sort() : each.days.filter( ( other ) => other !== day );
        } } } );
        box.checked = each.days.includes( day );
        return [ box , Dom.el( "label" , { class: "btn btn-sm btn-outline-primary" , text: this.dayName( day ) , attrs: { for: box.id } } ) ];
      } );
      const note = Dom.el( "div" , { class: "form-text mt-0" , text: I18n.get( "zones.window_next_day" ) } );
      const paintNote = () => Dom.show( note , each.from !== "" && each.to !== "" && each.to <= each.from );
      const time = ( field , label ) => {
        const input = Dom.el( "input" , { class: "form-control form-control-sm" , attrs: { type: "time" , id: part( index , field ) } , on: { input: () => {
          each[ field ] = input.value;
          paintNote();
        } } } );
        input.value = each[ field ];
        return Dom.el( "div" , { class: "col-6" , children: [ Dom.el( "label" , { class: "form-label small mb-1" , text: I18n.get( label ) , attrs: { for: input.id } } ) , input ] } );
      };
      paintNote();
      const name = I18n.get( "zones.window_label" ).replace( "{number}" , String( index + 1 ) );
      const remove = Dom.el( "button" , { class: "btn btn-sm btn-link p-0" , text: I18n.get( "zones.window_remove" ) , attrs: { type: "button" , "aria-label": I18n.get( "zones.window_remove" ) + ": " + name } , on: { click: () => {
        windows.splice( index , 1 );
        this.paint();
        ZoneBar.touched();
      } } } );
      const head = Dom.el( "div" , { class: "d-flex justify-content-between small" , children: [ Dom.el( "span" , { class: "fw-semibold" , text: name } ) ] } );
      if ( windows.length > 1 ) head.appendChild( remove );
      return Dom.el( "div" , { class: "border rounded p-2 d-flex flex-column gap-2" , attrs: { role: "group" , "aria-label": name } , children: [
        head,
        Dom.el( "div" , { class: "d-flex flex-wrap gap-1" , children: days } ),
        Dom.el( "div" , { class: "row g-2" , children: [ time( "from" , "zones.quiet_from" ) , time( "to" , "zones.quiet_to" ) ] } ),
        note,
      ] } );
    } ) );
    Dom.show( Dom.get( "zone-windows-add" ) , windows.length < this.most );
  },

  // ---- in words

  // Whether someone started the zone for a while, and it has not ended.
  watched( zone ) {
    return Boolean( zone.watch_until ) && new Date( zone.watch_until ) > new Date();
  },

  lengthText( minutes ) {
    if ( minutes < 60 || minutes % 30 !== 0 ) return I18n.get( "zones.watch_minutes" ).replace( "{count}" , String( minutes ) );
    if ( minutes === 60 ) return I18n.get( "zones.watch_hour" );
    return I18n.get( "zones.watch_hours" ).replace( "{count}" , ( minutes / 60 ).toLocaleString() );
  },

  // 0 is Sunday. 2026-01-04 was one.
  dayName( day , length = "short" ) {
    return new Date( Date.UTC( 2026 , 0 , 4 + day ) ).toLocaleDateString( undefined , { weekday: length , timeZone: "UTC" } );
  },

  untilText( value ) {
    const until = new Date( value );
    const options = { hour: "numeric" , minute: "2-digit" };
    if ( until.toDateString() !== new Date().toDateString() ) options.weekday = "short";
    // A weekday says which day only within the week.
    if ( until - new Date() > 6 * 86400000 ) Object.assign( options , { month: "short" , day: "numeric" } );
    return until.toLocaleTimeString( [] , options );
  },

  // Set times in a few words.
  summary( windows ) {
    return windows.map( ( each ) => I18n.get( "zones.watch_time" )
      .replace( "{days}" , () => each.days.length === 7 ? I18n.get( "zones.watch_every_day" ) : each.days.map( ( day ) => this.dayName( day ) ).join( ", " ) )
      .replace( "{from}" , each.from ).replace( "{to}" , each.to ) ).join( "; " );
  },
};
