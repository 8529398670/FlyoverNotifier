// The set times a map or a zone alerts in, as both forms edit them: a list of
// days with a start and an end. Both forms have the same parts under their own
// prefix: maps-windows-list, zone-windows-add and so on.
const AlertTimes = {
  // The times in each form, as the API takes them.
  forms: { maps: [] , zone: [] },
  most: 10,

  init( prefix ) {
    Dom.get( prefix + "-windows-add" ).addEventListener( "click" , () => {
      this.forms[ prefix ].push( this.fresh() );
      this.paint( prefix );
    } );
  },

  fresh() {
    return { days: [ 1 , 2 , 3 , 4 , 5 ] , from: "07:00" , to: "09:00" };
  },

  fill( prefix , windows ) {
    // A copy: the saved row must not change under the form.
    this.forms[ prefix ] = windows.length > 0 ? JSON.parse( JSON.stringify( windows ) ) : [ this.fresh() ];
    this.paint( prefix );
  },

  // The times, or null once it has said what is wrong with them.
  read( prefix ) {
    const windows = this.forms[ prefix ];
    if ( windows.some( ( each ) => each.days.length === 0 ) ) {
      App.showError( I18n.get( "maps.window_need_days" ) );
      return null;
    }
    return JSON.parse( JSON.stringify( windows ) );
  },

  paint( prefix ) {
    const windows = this.forms[ prefix ];
    const part = ( index , name ) => prefix + "-window-" + index + "-" + name;
    Dom.get( prefix + "-windows-list" ).replaceChildren( ...windows.map( ( each , index ) => {
      const days = [ 0 , 1 , 2 , 3 , 4 , 5 , 6 ].flatMap( ( day ) => {
        const box = Dom.el( "input" , { class: "btn-check" , attrs: { type: "checkbox" , id: part( index , "day-" + day ) , autocomplete: "off" } , on: { change: () => {
          each.days = box.checked ? [ ...each.days , day ].sort() : each.days.filter( ( other ) => other !== day );
        } } } );
        box.checked = each.days.includes( day );
        return [ box , Dom.el( "label" , { class: "btn btn-sm btn-outline-primary" , text: Maps.dayName( day ) , attrs: { for: box.id } } ) ];
      } );
      const note = Dom.el( "div" , { class: "form-text mt-0" , text: I18n.get( "maps.window_next_day" ) } );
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
      const name = I18n.get( "maps.window_label" ).replace( "{number}" , String( index + 1 ) );
      const remove = Dom.el( "button" , { class: "btn btn-sm btn-link p-0" , text: I18n.get( "maps.window_remove" ) , attrs: { type: "button" , "aria-label": I18n.get( "maps.window_remove" ) + ": " + name } , on: { click: () => {
        windows.splice( index , 1 );
        this.paint( prefix );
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
    Dom.show( Dom.get( prefix + "-windows-add" ) , windows.length < this.most );
  },

  // Set times in a few words.
  summary( windows ) {
    return windows.map( ( each ) => I18n.get( "maps.watch_time" )
      .replace( "{days}" , () => each.days.length === 7 ? I18n.get( "maps.watch_every_day" ) : each.days.map( ( day ) => Maps.dayName( day ) ).join( ", " ) )
      .replace( "{from}" , each.from ).replace( "{to}" , each.to ) ).join( "; " );
  },
};
