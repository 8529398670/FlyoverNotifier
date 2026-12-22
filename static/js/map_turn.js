// Turns the Map screen's map so the way the person is going is up (follow.js
// says when, and which way). Leaflet has no such thing, so while it is on, the
// map is a square larger than its frame, and that square is turned by CSS. The
// parts of Leaflet that take the page to be upright are put right here. The
// ground under it is not turned that way: its names would be too
// (vector_base.js). Google's is, being finished pictures.
// --map-turn, on the frame, is how far (style.css).
const MapTurn = {
  on: false,
  // Counted on past 360, so the map always takes the shorter way around.
  degrees: 0,
  // How far it is turned on the screen, on its way there. The map fires "turn"
  // as this changes.
  shown: 0,
  frameId: 0,
  // Smaller changes than this are the GPS wavering.
  leastDegrees: 3,
  map: null,

  init( map ) {
    this.map = map;
    this.frame = Dom.get( "map-frame" );
    this.sight = Dom.get( "map-sight" );
    this.canvas = map.getContainer();
    // Leaflet itself only listens for the window's resize, which an iPad can
    // send before the page has grown to the full screen.
    new ResizeObserver( () => this.resized() ).observe( this.sight );

    const pointOf = map.mouseEventToContainerPoint;
    map.mouseEventToContainerPoint = ( event ) => {
      if ( !this.on ) return pointOf.call( map , event );
      const box = this.sight.getBoundingClientRect();
      const away = this.toMap( event.clientX - box.left - box.width / 2 , event.clientY - box.top - box.height / 2 );
      return map.getSize().divideBy( 2 ).add( away );
    };
    // A fit is measured for an upright map, and is of somewhere else.
    const fitBounds = map.fitBounds;
    map.fitBounds = ( ...settings ) => {
      Follow.leave();
      return fitBounds.apply( map , settings );
    };
  },

  // heading is in degrees clockwise from north.
  to( heading ) {
    if ( !this.on ) {
      this.on = true;
      this.frame.classList.add( "is-turned" );
      this.measure();
    }
    const change = ( ( heading - this.degrees ) % 360 + 540 ) % 360 - 180;
    if ( Math.abs( change ) < this.leastDegrees ) return;
    this.degrees += change;
    this.frame.style.setProperty( "--map-turn" , this.degrees + "deg" );
    this.watch();
  },

  // Tells the ground of each step of the turn, which CSS makes (style.css).
  watch() {
    window.cancelAnimationFrame( this.frameId );
    const step = () => {
      this.show( parseFloat( window.getComputedStyle( this.frame ).getPropertyValue( "--map-turn" ) ) || 0 );
      if ( Math.abs( this.degrees - this.shown ) > 0.01 ) this.frameId = window.requestAnimationFrame( step );
    };
    this.frameId = window.requestAnimationFrame( step );
  },

  show( degrees ) {
    if ( degrees === this.shown ) return;
    this.shown = degrees;
    this.map.fire( "turn" );
  },

  // North is up again.
  flat() {
    if ( !this.on ) return;
    this.on = false;
    this.degrees = 0;
    window.cancelAnimationFrame( this.frameId );
    this.frame.classList.remove( "is-turned" );
    [ "--map-turn" , "--sight-width" , "--sight-height" , "--map-side" ].forEach( ( name ) => this.frame.style.removeProperty( name ) );
    this.map.invalidateSize();
    this.show( 0 );
  },

  resized() {
    if ( this.on ) this.measure();
    // Without a size, the screen is hidden.
    else if ( this.sight.clientWidth && this.sight.clientHeight ) this.map.invalidateSize( { debounceMoveend: true } );
  },

  // As wide as the frame is from corner to corner, so no turn leaves a gap.
  measure() {
    const [ width , height ] = [ this.sight.clientWidth , this.sight.clientHeight ];
    // The screen is hidden.
    if ( width === 0 || height === 0 ) return;
    this.frame.style.setProperty( "--sight-width" , width + "px" );
    this.frame.style.setProperty( "--sight-height" , height + "px" );
    this.frame.style.setProperty( "--map-side" , 2 * Math.ceil( Math.hypot( width , height ) / 2 ) + "px" );
    this.map.invalidateSize();
  },

  turned( x , y , degrees ) {
    const angle = degrees * Math.PI / 180;
    return L.point( x * Math.cos( angle ) - y * Math.sin( angle ) , x * Math.sin( angle ) + y * Math.cos( angle ) );
  },

  // A distance across the screen as one across the map, and back.
  toMap( x , y ) { return this.turned( x , y , this.degrees ); },
  toScreen( x , y ) { return this.turned( x , y , -this.degrees ); },

  // Whether a place is in the frame: the map's own bounds go past it.
  sees( place ) {
    if ( !this.on ) return this.map.getBounds().contains( place );
    const away = this.map.latLngToContainerPoint( place ).subtract( this.map.getSize().divideBy( 2 ) );
    const spot = this.toScreen( away.x , away.y );
    return Math.abs( spot.x ) <= this.sight.clientWidth / 2 && Math.abs( spot.y ) <= this.sight.clientHeight / 2;
  },

  holds( element ) {
    return Boolean( this.canvas ) && this.canvas.contains( element );
  },

  // Keeps a popup or tooltip upright, turned around the place it points at.
  upright( overlay , place ) {
    const element = overlay._container;
    if ( !this.holds( element ) ) return;
    const origin = place.subtract( L.DomUtil.getPosition( element ) ).subtract( [ element.offsetLeft , element.offsetTop ] );
    element.style.transformOrigin = origin.x + "px " + origin.y + "px";
    element.style.transform += " rotate(var(--map-turn, 0deg))";
  },
};

( function () {
  // Dragging the map, or a zone's dots, goes the way the finger goes.
  const move = L.Draggable.prototype._onMove;
  L.Draggable.prototype._onMove = function ( event ) {
    const touches = event.touches;
    if ( !MapTurn.on || !MapTurn.holds( this._element ) || ( touches && touches.length > 1 ) ) return move.call( this , event );
    const finger = touches && touches.length === 1 ? touches[ 0 ] : event;
    const start = this._startPoint;
    const away = MapTurn.toMap( finger.clientX - start.x , finger.clientY - start.y );
    // Leaflet takes this from the box around the element, which a turn widens.
    this._parentScale = { x: 1 , y: 1 };
    return move.call( this , {
      type: event.type,
      target: event.target,
      clientX: start.x + away.x,
      clientY: start.y + away.y,
      preventDefault: () => event.preventDefault(),
    } );
  };

  const popup = L.Popup.prototype;
  [ "_updatePosition" , "_animateZoom" ].forEach( ( name ) => {
    const place = popup[ name ];
    popup[ name ] = function ( ...settings ) {
      place.apply( this , settings );
      if ( this._container && this._map ) MapTurn.upright( this , L.DomUtil.getPosition( this._container ) );
    };
  } );

  const tooltip = L.Tooltip.prototype;
  const setTooltip = tooltip._setPosition;
  tooltip._setPosition = function ( place ) {
    setTooltip.call( this , place );
    MapTurn.upright( this , place );
  };

  // Moves the map so an opening popup is in the frame.
  const adjust = popup._adjustPan;
  popup._adjustPan = function () {
    if ( !MapTurn.on || !MapTurn.holds( this._container ) ) return adjust.call( this );
    if ( !this.options.autoPan ) return;
    // Measured where the map is, not where it was going.
    if ( this._map._panAnim ) this._map._panAnim.stop();
    const from = L.point( this.options.autoPanPaddingTopLeft || this.options.autoPanPadding );
    const to = L.point( this.options.autoPanPaddingBottomRight || this.options.autoPanPadding );
    const box = this._container.getBoundingClientRect();
    const sight = MapTurn.sight.getBoundingClientRect();
    let [ x , y ] = [ 0 , 0 ];
    if ( box.right + to.x > sight.right ) x = box.right + to.x - sight.right;
    if ( box.left - x - from.x < sight.left ) x = box.left - from.x - sight.left;
    if ( box.bottom + to.y > sight.bottom ) y = box.bottom + to.y - sight.bottom;
    if ( box.top - y - from.y < sight.top ) y = box.top - from.y - sight.top;
    if ( x || y ) this._map.panBy( MapTurn.toMap( x , y ) );
  };
} )();
