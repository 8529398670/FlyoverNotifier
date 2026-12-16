// The person's zones: the list beside the map, and the form with its drawing.
//
// A zone being made or changed is this.draft: the settings the API takes, plus
// id for one that exists. The map shows it in its own layer until it is saved.
const Zones = {
  rows: [],
  position: null,
  elevationLookup: false,
  draft: null,
  layer: null,
  // Set once the person types a ground height, so a lookup leaves it alone.
  elevationTyped: false,

  async init() {
    this.layer = L.layerGroup().addTo( FlyoverMap.map );
    [ "circle" , "polygon" , "follow" ].forEach( ( shape ) => {
      Dom.get( "zone-add-" + shape ).addEventListener( "click" , () => this.add( shape ) );
    } );
    FlyoverMap.map.on( "click" , ( event ) => this.onMapClick( event.latlng ) );
    Dom.onSubmit( Dom.get( "zone-form" ) , ( event ) => this.onSave( event ) );
    Dom.get( "zone-cancel" ).addEventListener( "click" , () => this.close() );
    Dom.get( "zone-radius" ).addEventListener( "input" , () => {
      const meters = Units.farToMeters( Number( Dom.get( "zone-radius" ).value ) );
      if ( this.draft && meters > 0 ) {
        this.draft.radius_m = meters;
        this.drawDraft();
      }
    } );
    Dom.all( "[name=zone-mode]" ).forEach( ( input ) => input.addEventListener( "change" , () => this.paintForm() ) );
    Dom.get( "zone-sensitivity" ).addEventListener( "input" , () => this.paintForm() );
    Dom.get( "zone-lead" ).addEventListener( "input" , () => this.paintForm() );
    [ "zone-map" , "zone-map-alerts" ].forEach( ( id ) => Dom.get( id ).addEventListener( "change" , () => this.paintForm() ) );
    Dom.get( "zone-quiet" ).addEventListener( "change" , () => this.paintForm() );
    Dom.get( "zone-elevation" ).addEventListener( "input" , () => { this.elevationTyped = true; } );
    Changes.watch( "zones" , { screen: "map" , refresh: () => this.refresh() } );
    await this.refresh();
  },

  async refresh() {
    const [ payload , maps ] = await Promise.all( [ Api.request( "/api/zones" ) , Api.request( "/api/maps" ) ] );
    Maps.take( maps );
    this.rows = payload.zones;
    this.position = payload.position;
    this.elevationLookup = payload.elevation_lookup;
    Places.take( payload );
    this.paint();
    FlyoverMap.poll();
  },

  paint() {
    Maps.paint();
    if ( SharedMap.map ) {
      FlyoverMap.drawZones( SharedMap.zones() , null );
      return;
    }
    const shown = this.rows.filter( ( zone ) => Maps.holds( zone ) );
    FlyoverMap.drawZones( shown.filter( ( zone ) => !this.draft || zone.id !== this.draft.id ) , this.position );
    FlyoverMap.showHere( this.position );
    Dom.show( Dom.get( "zones-empty" ) , shown.length === 0 );
    Dom.swap( Dom.get( "zones-list" ) , ...shown.map( ( zone ) => this.row( zone ) ) );
  },

  row( zone ) {
    const name = Dom.el( "div" , { class: "d-flex flex-wrap align-items-center gap-2" , children: [ Dom.el( "span" , { class: "fw-semibold text-break" , text: zone.name } ) ] } );
    if ( !zone.enabled ) name.appendChild( Dom.badge( I18n.get( "zones.badge_off" ) , "secondary" ) );
    else if ( Maps.find( zone.map_id ) && !Maps.find( zone.map_id ).alerts && !Maps.watched( Maps.find( zone.map_id ) ) ) name.appendChild( Dom.badge( I18n.get( "zones.badge_map_off" ) , "secondary" ) );
    else if ( zone.waiting ) name.appendChild( Dom.badge( I18n.get( "zones.badge_waiting" ) , "warning" ) );
    const details = [ I18n.get( "zones.summary" ).replace( "{mode}" , I18n.get( "zones.summary_" + zone.mode ) ).replace( "{count}" , String( zone.lead_minutes ) ) ];
    if ( !Maps.current() && Maps.find( zone.map_id ) ) details.push( Maps.find( zone.map_id ).name );
    if ( Maps.find( zone.map_id ) && !zone.use_map_alerts ) details.push( I18n.get( "zones.summary_own" ) );
    const button = ( key , look , click ) => Dom.el( "button" , { class: "btn btn-sm " + look , text: I18n.get( key ) , attrs: { type: "button" } , on: { click } } );
    const actions = Dom.rowActions( zone.name , [
      button( "zones.edit_button" , "btn-outline-secondary" , () => this.edit( zone ) ),
      button( zone.enabled ? "zones.turn_off" : "zones.turn_on" , "btn-outline-secondary" , () => this.toggle( zone ) ),
      button( "zones.delete_button" , "btn-outline-danger" , () => this.remove( zone ) ),
    ] , 3 );
    actions.setAttribute( "data-write" , "" );
    return Dom.el( "li" , { attrs: { "data-key": "zone-" + zone.id } , children: [
      name,
      Dom.el( "div" , { class: "small text-body-secondary mb-1" , text: details.join( " · " ) } ),
      actions,
    ] } );
  },

  // What the API takes, from a row or a draft.
  settingsOf( zone ) {
    const settings = {};
    [ "name" , "shape" , "radius_m" , "mode" , "sensitivity" , "lead_minutes" , "max_altitude_ft" , "elevation_ft" ,
      "quiet_from" , "quiet_to" , "time_zone" , "enabled" , "push" , "ipb" , "map_id" , "use_map_alerts" ].forEach( ( field ) => { settings[ field ] = zone[ field ]; } );
    if ( zone.shape === "circle" ) settings.center = zone.center;
    if ( zone.shape === "polygon" ) settings.points = zone.points;
    return settings;
  },

  async send( id , settings ) {
    const zone = await Api.post( "/api/zones" + ( id ? "/" + id : "" ) , settings );
    await this.refresh();
    return zone;
  },

  async toggle( zone ) {
    const before = this.settingsOf( zone );
    const after = Object.assign( {} , before , { enabled: !zone.enabled } );
    try {
      await Undo.run( { label: I18n.get( "undo.zone_change" ) , do: () => this.send( zone.id , after ) , undo: () => this.send( zone.id , before ) } );
    } catch ( error ) { App.showError( error.message ); }
  },

  async erase( id ) {
    await Api.post( "/api/zones/" + id + "/delete" );
    await this.refresh();
  },

  async restore( id ) {
    await Api.post( "/api/zones/" + id + "/restore" );
    await this.refresh();
  },

  async remove( zone ) {
    if ( this.draft && this.draft.id === zone.id ) this.close();
    try {
      await Undo.run( { label: I18n.get( "undo.zone_delete" ) , toast: true , do: () => this.erase( zone.id ) , undo: () => this.restore( zone.id ) } );
    } catch ( error ) { App.showError( error.message ); }
  },

  // ---- the form

  add( shape ) {
    this.open( {
      id: "" , name: I18n.get( shape === "follow" ? "zones.default_name_follow" : "zones.default_name" ) , shape,
      center: null , radius_m: Units.farToMeters( Units.metric ? 1 : 0.5 ) , points: [],
      mode: "hearing" , sensitivity: 3 , lead_minutes: 3 , max_altitude_ft: 0 , elevation_ft: 0,
      quiet_from: "" , quiet_to: "" , time_zone: "" , enabled: true , push: true , ipb: Notifications.ipbKeySet,
      map_id: Maps.current() ? Maps.chosen : "" , use_map_alerts: Boolean( Maps.current() ),
    } );
    // Named after the first one only: a second Home would not say much.
    if ( this.rows.length > 0 && shape !== "follow" ) Dom.get( "zone-name" ).value = "";
  },

  edit( zone ) {
    this.open( Object.assign( { id: zone.id , center: zone.center , points: zone.points } , this.settingsOf( zone ) ) );
    const shape = FlyoverMap.shapeOf( zone , this.position );
    if ( shape ) {
      // A circle has no bounds until it is on a map.
      shape.addTo( FlyoverMap.map );
      FlyoverMap.map.fitBounds( shape.getBounds().pad( 0.5 ) , { maxZoom: 16 } );
      shape.remove();
    }
  },

  open( draft ) {
    Maps.close();
    // A copy: dragging a corner must not move the saved row under it.
    this.draft = JSON.parse( JSON.stringify( draft ) );
    this.elevationTyped = false;
    Dom.text( Dom.get( "zone-form-title" ) , I18n.get( draft.id ? "zones.edit_title" : "zones.new_title" ) );
    Dom.get( "zone-name" ).value = draft.name;
    Dom.text( Dom.get( "zone-radius-label" ) , I18n.get( "zones.radius_label" ).replace( "{unit}" , Units.far() ) );
    Dom.get( "zone-radius" ).value = Units.round( Units.metersToFar( draft.radius_m ) , 2 );
    Dom.show( Dom.get( "zone-radius-field" ) , draft.shape !== "polygon" );
    Dom.get( "zone-radius" ).disabled = draft.shape === "polygon";
    Dom.get( "zone-mode-" + draft.mode ).checked = true;
    Dom.get( "zone-sensitivity" ).value = draft.sensitivity;
    Dom.get( "zone-lead" ).value = draft.lead_minutes;
    const option = ( value , text ) => Dom.el( "option" , { text , attrs: { value } } );
    Dom.get( "zone-map" ).replaceChildren( option( "" , I18n.get( "zones.map_none" ) ) , ...Maps.rows.map( ( row ) => option( row.id , row.name ) ) );
    Dom.get( "zone-map" ).value = Maps.find( draft.map_id ) ? draft.map_id : "";
    Dom.show( Dom.get( "zone-map-field" ) , Maps.rows.length > 0 );
    Dom.get( "zone-map-alerts" ).checked = draft.use_map_alerts;
    Dom.get( "zone-push" ).checked = draft.push;
    Dom.get( "zone-ipb" ).checked = draft.ipb;
    Dom.text( Dom.get( "zone-ceiling-label" ) , I18n.get( "zones.ceiling_label" ).replace( "{unit}" , Units.near() ) );
    Dom.get( "zone-ceiling" ).value = draft.max_altitude_ft ? Units.round( Units.feetToNear( draft.max_altitude_ft ) , 0 ) : "";
    Dom.text( Dom.get( "zone-elevation-label" ) , I18n.get( "zones.elevation_label" ).replace( "{unit}" , Units.near() ) );
    Dom.get( "zone-elevation" ).value = Units.round( Units.feetToNear( draft.elevation_ft ) , 0 );
    Dom.get( "zone-quiet" ).checked = draft.quiet_from !== "";
    Dom.get( "zone-quiet-from" ).value = draft.quiet_from || "22:00";
    Dom.get( "zone-quiet-to" ).value = draft.quiet_to || "07:00";
    const hint = Dom.get( "zone-draw-hint" );
    Dom.text( hint , I18n.get( "zones.draw_" + draft.shape ) );
    Dom.show( hint , true );
    Dom.show( Dom.get( "zone-form-card" ) , true );
    Dom.get( "flyover-map" ).classList.toggle( "is-drawing" , draft.shape !== "follow" );
    this.paintForm();
    this.drawDraft();
    this.paint();
    FlyoverMap.map.invalidateSize();
    Dom.reveal( hint , "center" );
  },

  close() {
    if ( !this.draft ) {
      this.paint();
      return;
    }
    this.draft = null;
    this.layer.clearLayers();
    Dom.show( Dom.get( "zone-form-card" ) , false );
    Dom.show( Dom.get( "zone-draw-hint" ) , false );
    Dom.get( "flyover-map" ).classList.remove( "is-drawing" );
    FlyoverMap.map.invalidateSize();
    this.paint();
  },

  mode() {
    return document.querySelector( "[name=zone-mode]:checked" ).value;
  },

  paintForm() {
    Dom.show( Dom.get( "zone-sensitivity-field" ) , this.mode() !== "overhead" );
    Dom.text( Dom.get( "zone-sensitivity-text" ) , I18n.get( "zones.sensitivity_" + Dom.get( "zone-sensitivity" ).value ) );
    Dom.text( Dom.get( "zone-lead-text" ) , I18n.get( "zones.lead_text" ).replace( "{count}" , Dom.get( "zone-lead" ).value ) );
    const inMap = Dom.get( "zone-map" ).value !== "";
    const own = !inMap || !Dom.get( "zone-map-alerts" ).checked;
    Dom.show( Dom.get( "zone-map-alerts-field" ) , inMap );
    Dom.show( Dom.get( "zone-ways" ) , own );
    Dom.show( Dom.get( "zone-quiet-field" ) , own );
    Dom.show( Dom.get( "zone-quiet-times" ) , Dom.get( "zone-quiet" ).checked );
  },

  // ---- drawing

  // Leaflet counts past 180 when the map is dragged round the world.
  point( latlng ) {
    const wrapped = latlng.wrap();
    return { lat: Number( wrapped.lat.toFixed( 6 ) ) , lon: Number( wrapped.lng.toFixed( 6 ) ) };
  },

  onMapClick( latlng ) {
    if ( !this.draft || this.draft.shape === "follow" ) return;
    if ( this.draft.shape === "circle" ) this.draft.center = this.point( latlng );
    else if ( this.draft.points.length < 100 ) this.draft.points.push( this.point( latlng ) );
    this.drawDraft();
    this.lookUpElevation();
  },

  handle( point , onMove , onTap ) {
    const marker = L.marker( [ point.lat , point.lon ] , {
      draggable: true,
      icon: L.divIcon( { className: "zone-corner" , iconSize: [ 20 , 20 ] } ),
    } );
    marker.on( "drag" , () => onMove( this.point( marker.getLatLng() ) ) );
    marker.on( "dragend" , () => {
      this.drawDraft();
      this.lookUpElevation();
    } );
    if ( onTap ) marker.on( "click" , onTap );
    marker.addTo( this.layer );
  },

  drawDraft() {
    this.layer.clearLayers();
    const draft = this.draft;
    const style = { color: "#1f5fd6" , weight: 3 , fillOpacity: 0.2 , interactive: false };
    if ( draft.shape === "circle" && draft.center ) {
      const circle = L.circle( [ draft.center.lat , draft.center.lon ] , Object.assign( { radius: draft.radius_m } , style ) ).addTo( this.layer );
      this.handle( draft.center , ( point ) => {
        draft.center = point;
        circle.setLatLng( [ point.lat , point.lon ] );
      } );
    }
    if ( draft.shape === "follow" && this.position ) {
      L.circle( [ this.position.lat , this.position.lon ] , Object.assign( { radius: draft.radius_m } , style ) ).addTo( this.layer );
    }
    if ( draft.shape !== "polygon" ) return;
    const corners = () => draft.points.map( ( point ) => [ point.lat , point.lon ] );
    const outline = L.polygon( corners() , style ).addTo( this.layer );
    draft.points.forEach( ( point , index ) => this.handle( point , ( moved ) => {
      draft.points[ index ] = moved;
      outline.setLatLngs( corners() );
    } , () => {
      draft.points.splice( index , 1 );
      this.drawDraft();
    } ) );
  },

  middle() {
    const draft = this.draft;
    if ( draft.shape === "circle" ) return draft.center;
    if ( draft.shape !== "polygon" || draft.points.length < 3 ) return null;
    const sum = draft.points.reduce( ( total , point ) => ( { lat: total.lat + point.lat , lon: total.lon + point.lon } ) , { lat: 0 , lon: 0 } );
    return { lat: sum.lat / draft.points.length , lon: sum.lon / draft.points.length };
  },

  // Fills in the ground height for where the zone now is. A failure is not
  // worth a message: the field is there to type in.
  async lookUpElevation() {
    const point = this.middle();
    const draft = this.draft;
    if ( !this.elevationLookup || this.elevationTyped || !point ) return;
    try {
      const answer = await Api.post( "/api/elevation" , point );
      if ( this.draft === draft && !this.elevationTyped ) Dom.get( "zone-elevation" ).value = Units.round( Units.feetToNear( answer.elevation_ft ) , 0 );
    } catch ( error ) { /* typed by hand instead */ }
  },

  async onSave( event ) {
    event.preventDefault();
    const draft = this.draft;
    if ( draft.shape === "circle" && !draft.center ) return App.showError( I18n.get( "zones.need_center" ) );
    if ( draft.shape === "polygon" && draft.points.length < 3 ) return App.showError( I18n.get( "zones.need_corners" ) );
    const quiet = Dom.get( "zone-quiet" ).checked;
    Object.assign( draft , {
      name: Dom.get( "zone-name" ).value.trim(),
      mode: this.mode(),
      sensitivity: Number( Dom.get( "zone-sensitivity" ).value ),
      lead_minutes: Number( Dom.get( "zone-lead" ).value ),
      max_altitude_ft: Units.nearToFeet( Number( Dom.get( "zone-ceiling" ).value ) ),
      elevation_ft: Units.nearToFeet( Number( Dom.get( "zone-elevation" ).value ) ),
      map_id: Dom.get( "zone-map" ).value,
      use_map_alerts: Dom.get( "zone-map" ).value !== "" && Dom.get( "zone-map-alerts" ).checked,
      push: Dom.get( "zone-push" ).checked,
      ipb: Dom.get( "zone-ipb" ).checked,
      quiet_from: quiet ? Dom.get( "zone-quiet-from" ).value : "",
      quiet_to: quiet ? Dom.get( "zone-quiet-to" ).value : "",
      time_zone: quiet ? Intl.DateTimeFormat().resolvedOptions().timeZone : "",
    } );
    const old = this.rows.find( ( zone ) => zone.id === draft.id );
    const settings = this.settingsOf( draft );
    try {
      const saved = await Api.post( "/api/zones" + ( draft.id ? "/" + draft.id : "" ) , settings );
      Undo.saved( event.target );
      this.close();
      await this.refresh();
      if ( old ) {
        const before = this.settingsOf( old );
        Undo.record( { label: I18n.get( "undo.zone_change" ) , toast: true , undo: () => this.send( saved.id , before ) , redo: () => this.send( saved.id , settings ) } );
      } else {
        Undo.record( { label: I18n.get( "undo.zone_add" ) , toast: true , undo: () => this.erase( saved.id ) , redo: () => this.restore( saved.id ) } );
      }
      if ( settings.shape === "follow" && !Follow.on() ) Follow.start( false );
    } catch ( error ) {
      App.showError( error.message );
    }
    return undefined;
  },
};
