// The Map screen's ground, drawn by MapLibre from OpenStreetMap's data rather
// than from finished pictures. It writes the names itself, so they stay
// upright however far the map is turned (map_turn.js).
// It lies under Leaflet's map, not inside it, and is not turned by CSS: it is
// told which way is up. Leaflet still takes every touch and draws everything
// on top, and this goes wherever Leaflet goes.
// "failed" is fired when it cannot be drawn: no WebGL, or no answer.
const VectorBase = L.Layer.extend( {
  options: {
    style: "https://tiles.openfreemap.org/styles/liberty",
    worker: "/vendor/maplibre/maplibre-gl-csp-worker.js",
  },
  onAdd( map ) {
    this.sight = map.getContainer().parentElement;
    this.element = Dom.el( "div" , { class: "map-ground" , attrs: { "aria-hidden": "true" } } );
    this.sight.prepend( this.element );
    this.sight.classList.add( "has-ground" );
    let ready = false;
    try {
      maplibregl.setWorkerUrl( this.options.worker );
      this.ground = new maplibregl.Map( Object.assign( this.view() , {
        container: this.element,
        style: this.options.style,
        interactive: false,
        attributionControl: false,
        trackResize: false,
        // Else it moves away from where Leaflet is to fill the frame, near a
        // pole or far out.
        transformConstrain: ( center , zoom ) => ( { center , zoom } ),
      } ) );
    } catch ( error ) {
      window.setTimeout( () => this.fail() );
      return;
    }
    this.ground.on( "load" , () => { ready = true; } );
    // Later, or for one piece of the map, it may pass.
    this.ground.on( "error" , ( event ) => {
      if ( !ready && !event.tile ) window.setTimeout( () => this.fail() );
    } );
    this.sizes = new ResizeObserver( () => {
      if ( !this.element.clientWidth || !this.element.clientHeight ) return;
      this.ground.resize();
      this.follow();
    } );
    this.sizes.observe( this.element );
  },

  onRemove() {
    window.cancelAnimationFrame( this.frame );
    if ( this.sizes ) this.sizes.disconnect();
    if ( this.ground ) this.ground.remove();
    this.element.remove();
    this.sight.classList.remove( "has-ground" );
    this.sizes = this.ground = null;
  },

  getEvents() {
    return { move: this.follow , zoom: this.follow , viewreset: this.follow , turn: this.follow , zoomanim: this.followZoom };
  },

  fail() {
    if ( this._map ) this.fire( "failed" );
  },

  // Where Leaflet's map is. A MapLibre zoom is one less than Leaflet's.
  view() {
    const map = this._map;
    const middle = map.layerPointToLatLng( map.containerPointToLayerPoint( map.getSize().divideBy( 2 ) ) );
    return { center: [ middle.lng , middle.lat ] , zoom: map.getZoom() - 1 , bearing: MapTurn.shown };
  },

  follow() {
    // followZoom has it until Leaflet's own zoom is over.
    if ( this._map._animatingZoom ) return;
    window.cancelAnimationFrame( this.frame );
    this.show( this.view() );
  },

  // At once, so it is never a frame behind what Leaflet draws on it.
  show( view ) {
    if ( !this.ground ) return;
    this.ground.jumpTo( view );
    this.ground.redraw();
  },

  // Leaflet zooms by stretching what is drawn, and says only where that ends.
  // How far that is, each frame, is read off the pane it keeps for this.
  followZoom( event ) {
    const map = this._map;
    const zoom = map.getZoom();
    const from = map.project( map.layerPointToLatLng( map.containerPointToLayerPoint( map.getSize().divideBy( 2 ) ) ) , zoom );
    const move = map.project( event.center , zoom ).subtract( from );
    const grown = map.getZoomScale( event.zoom , zoom );
    const step = () => {
      if ( !map._animatingZoom ) return;
      const drawn = new DOMMatrixReadOnly( window.getComputedStyle( map._proxy ).transform ).a;
      const scale = drawn / map.getZoomScale( zoom , 1 );
      const done = grown === 1 ? 1 : ( scale - 1 ) / ( grown - 1 );
      const middle = map.unproject( from.add( move.multiplyBy( grown * done / scale ) ) , zoom );
      this.show( { center: [ middle.lng , middle.lat ] , zoom: zoom + Math.log2( scale ) - 1 , bearing: MapTurn.shown } );
      this.frame = window.requestAnimationFrame( step );
    };
    window.cancelAnimationFrame( this.frame );
    this.frame = window.requestAnimationFrame( step );
  },
} );
