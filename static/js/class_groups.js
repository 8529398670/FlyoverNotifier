// The classes of aircraft to tick, in groups, in a zone's filter and in an
// alert's form. The box of a group ticks all of it, and is half ticked when
// only some are. Only the classes are read and saved.
const ClassGroups = {
  // Every group there is, from GET /api/zones and GET /api/plane-alerts.
  groups: [],

  check( id , text , value , look ) {
    const input = Dom.el( "input" , { class: "form-check-input" , attrs: { id , type: "checkbox" , value } } );
    return { input , row: Dom.el( "div" , { class: "form-check mb-0" , children: [ input , Dom.el( "label" , { class: "form-check-label" + look , text , attrs: { for: id } } ) ] } ) };
  },

  // prefix begins the ids, which have to differ between the two forms.
  fill( box , prefix , chosen ) {
    box.replaceChildren( ...this.groups.map( ( group ) => {
      const name = I18n.get( "aircraft_groups." + group.name );
      const all = this.check( prefix + "-group-" + group.name , name , "" , " fw-semibold" );
      all.input.setAttribute( "data-class-group" , "" );
      const each = group.classes.map( ( one ) => this.check( prefix + "-class-" + one , AircraftIcons.label( one ) , one , "" ) );
      each.forEach( ( one ) => { one.input.checked = chosen.includes( one.input.value ); } );
      const paint = () => {
        const count = each.filter( ( one ) => one.input.checked ).length;
        all.input.checked = count === each.length;
        all.input.indeterminate = count > 0 && count < each.length;
      };
      // Before the form hears of either, so that it reads them as they are now.
      all.input.addEventListener( "input" , () => {
        const on = all.input.checked;
        each.forEach( ( one ) => { one.input.checked = on; } );
      } );
      each.forEach( ( one ) => one.input.addEventListener( "input" , paint ) );
      paint();
      return Dom.el( "div" , { class: "class-group" , attrs: { role: "group" , "aria-label": name } , children: [ all.row , Dom.el( "div" , { class: "plane-classes" , children: each.map( ( one ) => one.row ) } ) ] } );
    } ) );
  },

  read( box ) {
    return Dom.all( "input:checked:not([data-class-group])" , box ).map( ( input ) => input.value );
  },
};
