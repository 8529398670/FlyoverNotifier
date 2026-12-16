// The aircraft icons: one silhouette for each class the server names in an
// aircraft's "icon" (server/flyover/icon.go), seen from above with the nose up
// so the map can turn it to the aircraft's track. The names people read are
// aircraft_icons in language.yaml.
//
// Each is drawn in a 64-unit square, with x measured from its middle line:
//
//   half    the outline's right-hand side, nose to tail, mirrored for the left.
//           [x, y] is a straight line to there, [cx, cy, x, y] a curve.
//   pairs   parts drawn on both sides, such as engines
//   parts   parts drawn once
//   detail  parts cut out of the silhouette in the color behind it
//
// Every part runs clockwise, so that overlapping ones join into one shape
// instead of cancelling out.
const AircraftIcons = {
  size: 64,
  // An airliner on the map, in pixels.
  pixels: 32,

  // A box around x, y with rounded ends.
  pod( x , y , width , height ) {
    const round = Math.min( width , height ) / 2;
    return { d: [
      "M" , x - width / 2 + round , y - height / 2 ,
      "H" , x + width / 2 - round , "A" , round , round , 0 , 0 , 1 , x + width / 2 , y - height / 2 + round ,
      "V" , y + height / 2 - round , "A" , round , round , 0 , 0 , 1 , x + width / 2 - round , y + height / 2 ,
      "H" , x - width / 2 + round , "A" , round , round , 0 , 0 , 1 , x - width / 2 , y + height / 2 - round ,
      "V" , y - height / 2 + round , "A" , round , round , 0 , 0 , 1 , x - width / 2 + round , y - height / 2 , "Z" ,
    ] };
  },

  disc( x , y , radius ) {
    return { d: [ "M" , x - radius , y , "A" , radius , radius , 0 , 0 , 1 , x + radius , y , "A" , radius , radius , 0 , 0 , 1 , x - radius , y , "Z" ] };
  },

  // Points joined by straight lines, given clockwise.
  shape( points ) {
    return { d: [ "M" , points.map( ( point ) => point.join( " " ) ).join( " L" ) , "Z" ] };
  },

  // Rotor blades from x, y, each turned that many degrees from straight up.
  blades( x , y , length , width , angles ) {
    return angles.map( ( angle ) => {
      const turn = angle * Math.PI / 180;
      const corner = ( side , up ) => [ x + side * Math.cos( turn ) + up * Math.sin( turn ) , y + side * Math.sin( turn ) - up * Math.cos( turn ) ].map( ( value ) => Number( value.toFixed( 2 ) ) );
      return this.shape( [ corner( -width / 2 , length ) , corner( width / 2 , length ) , corner( width / 2 , 0 ) , corner( -width / 2 , 0 ) ] );
    } );
  },

  star( x , y , radius ) {
    const points = [];
    for ( let index = 0; index < 10; index += 1 ) {
      const reach = index % 2 === 0 ? radius : radius * 0.42;
      const turn = index * Math.PI / 5;
      points.push( [ x + reach * Math.sin( turn ) , y - reach * Math.cos( turn ) ].map( ( value ) => Number( value.toFixed( 2 ) ) ) );
    }
    return this.shape( points );
  },

  // The whole outline from its right-hand half: down that side as given, then
  // back up the left one.
  outline( half ) {
    const ends = half.map( ( step ) => step.slice( -2 ) );
    const d = [ "M" , ends[ 0 ][ 0 ] , ends[ 0 ][ 1 ] ];
    half.slice( 1 ).forEach( ( step ) => d.push( step.length === 4 ? "Q" : "L" , ...step ) );
    d.push( "L" , -ends[ ends.length - 1 ][ 0 ] , ends[ ends.length - 1 ][ 1 ] );
    for ( let index = half.length - 1; index > 0; index -= 1 ) {
      const step = half[ index ];
      if ( step.length === 4 ) d.push( "Q" , -step[ 0 ] , step[ 1 ] , -ends[ index - 1 ][ 0 ] , ends[ index - 1 ][ 1 ] );
      else d.push( "L" , -ends[ index - 1 ][ 0 ] , ends[ index - 1 ][ 1 ] );
    }
    d.push( "Z" );
    return { d };
  },

  // scale is the size on the map next to the others, and fixed is for what has
  // no nose to turn.
  drawings() {
    const pod = ( ...values ) => this.pod( ...values );
    const disc = ( ...values ) => this.disc( ...values );
    const blades = ( ...values ) => this.blades( ...values );
    // Shared outlines.
    const jumbo = [ [ 0 , 2 ] , [ 3.8 , 3.5 , 3.8 , 11 ] , [ 3.8 , 22 ] , [ 30 , 42 ] , [ 30.5 , 46 ] , [ 12 , 38.5 ] , [ 3.8 , 37.5 ] , [ 3 , 51 ] , [ 12 , 58 ] , [ 12 , 61 ] , [ 1.5 , 58.5 ] , [ 0 , 62.5 ] ];
    const jumboEngines = [ [ 11 , 28 , 3.6 , 8 ] , [ 20.5 , 35 , 3.6 , 8 ] ];
    const cabin = [ [ 0 , 8 ] , [ 6 , 9 , 6 , 19 ] , [ 6 , 29 , 2 , 35 ] , [ 1.4 , 56 ] , [ 0 , 57 ] ];
    return {
      airliner: {
        scale: 1,
        half: [ [ 0 , 3 ] , [ 3.4 , 4.5 , 3.4 , 12 ] , [ 3.4 , 24 ] , [ 27 , 39.5 ] , [ 27 , 43.5 ] , [ 3.4 , 37.5 ] , [ 2.6 , 51 ] , [ 10.5 , 57 ] , [ 10.5 , 60 ] , [ 1.3 , 58 ] , [ 0 , 62 ] ],
        pairs: [ [ 10.5 , 27.5 , 4.2 , 9 ] ],
      },
      heavy: {
        scale: 1.2,
        half: [ [ 0 , 2 ] , [ 4.4 , 3.5 , 4.4 , 12 ] , [ 4.4 , 21 ] , [ 30.5 , 40 ] , [ 31 , 44 ] , [ 13 , 38 ] , [ 4.4 , 37.5 ] , [ 3.2 , 51 ] , [ 12.5 , 57.5 ] , [ 12.5 , 60.5 ] , [ 1.6 , 58.5 ] , [ 0 , 62.5 ] ],
        pairs: [ [ 12 , 26.5 , 5.6 , 10.5 ] ],
      },
      four_jet: { scale: 1.35 , half: jumbo , pairs: jumboEngines },
      air_force_one: { scale: 1.45 , half: jumbo , pairs: jumboEngines , detail: [ this.star( 0 , 30 , 7.5 ) ] },
      regional_jet: {
        scale: 0.9,
        half: [ [ 0 , 3 ] , [ 3.2 , 5 , 3.2 , 13 ] , [ 3.2 , 27 ] , [ 23 , 37 ] , [ 23 , 40.5 ] , [ 3.2 , 38 ] , [ 2.6 , 53 ] , [ 9.5 , 58 ] , [ 9.5 , 61 ] , [ 0 , 60 ] ],
        pairs: [ [ 5.4 , 46.5 , 3.8 , 10 ] ],
      },
      business_jet: {
        scale: 0.8,
        half: [ [ 0 , 6 ] , [ 3.6 , 11 , 3.6 , 19 ] , [ 3.6 , 29 ] , [ 25 , 40 ] , [ 25.5 , 44.5 ] , [ 3.6 , 40.5 ] , [ 2.4 , 51 ] , [ 12 , 56.5 ] , [ 12 , 60 ] , [ 0 , 58 ] ],
        pairs: [ [ 6.4 , 44.5 , 4.6 , 9 ] ],
      },
      turboprop: {
        scale: 0.95,
        half: [ [ 0 , 5 ] , [ 3.6 , 6.5 , 3.6 , 14 ] , [ 3.6 , 24 ] , [ 30 , 25.5 ] , [ 30 , 30 ] , [ 3.6 , 33 ] , [ 2 , 52 ] , [ 11 , 53.5 ] , [ 11 , 57.5 ] , [ 1.3 , 57.5 ] , [ 0 , 61 ] ],
        pairs: [ [ 12 , 24.5 , 4.2 , 15 ] , [ 12 , 17 , 14 , 2 ] ],
      },
      four_prop: {
        scale: 1.2,
        half: [ [ 0 , 4 ] , [ 4.6 , 5.5 , 4.6 , 13 ] , [ 4.6 , 23 ] , [ 31.5 , 25 ] , [ 31.5 , 29.5 ] , [ 4.6 , 34 ] , [ 2.4 , 51 ] , [ 13 , 52.5 ] , [ 13 , 57 ] , [ 1.6 , 57 ] , [ 0 , 60 ] ],
        pairs: [ [ 10.5 , 23 , 3.6 , 12 ] , [ 10.5 , 17 , 8.5 , 1.9 ] , [ 21 , 23.5 , 3.6 , 11 ] , [ 21 , 18 , 8.5 , 1.9 ] ],
      },
      twin_prop: {
        scale: 0.8,
        half: [ [ 0 , 8 ] , [ 3.6 , 13 , 3.8 , 22 ] , [ 29 , 24 ] , [ 29 , 31 ] , [ 3.6 , 34 ] , [ 1.6 , 50 ] , [ 11 , 51 ] , [ 11 , 56 ] , [ 0 , 57 ] ],
        pairs: [ [ 11 , 23.5 , 4.8 , 13 ] , [ 11 , 16.5 , 13 , 2 ] ],
      },
      single_prop: {
        scale: 0.75,
        half: [ [ 0 , 10 ] , [ 3 , 10 , 3.6 , 14 ] , [ 3.8 , 21 ] , [ 29.5 , 21.5 ] , [ 29.5 , 29.5 ] , [ 3.8 , 31.5 ] , [ 1.5 , 49 ] , [ 11 , 50 ] , [ 11 , 55.5 ] , [ 1 , 55.5 ] , [ 0 , 58 ] ],
        parts: [ pod( 0 , 9.8 , 20 , 2.6 ) ],
      },
      biplane: {
        scale: 0.75,
        half: [ [ 0 , 10 ] , [ 3.4 , 10 , 3.6 , 14 ] , [ 3.6 , 18 ] , [ 29 , 18 ] , [ 29 , 25 ] , [ 22 , 25 ] , [ 22 , 28.5 ] , [ 26 , 28.5 ] , [ 26 , 34.5 ] , [ 3.4 , 34.5 ] , [ 1.6 , 50 ] , [ 10.5 , 51 ] , [ 10.5 , 56.5 ] , [ 0 , 58 ] ],
        parts: [ pod( 0 , 9.8 , 20 , 2.6 ) ],
        detail: [ pod( 12.5 , 26.8 , 15 , 2 ) , pod( -12.5 , 26.8 , 15 , 2 ) ],
      },
      ultralight: {
        scale: 0.7,
        half: [ [ 0 , 13 ] , [ 30 , 35 ] , [ 30 , 40 ] , [ 12 , 34 ] , [ 0 , 37 ] ],
        parts: [ pod( 0 , 35 , 6 , 24 ) , pod( 0 , 48 , 16 , 2.4 ) ],
      },
      glider: {
        scale: 0.9,
        half: [ [ 0 , 12 ] , [ 2.8 , 15 , 2.6 , 24 ] , [ 31.5 , 27 ] , [ 31.5 , 29.2 ] , [ 2.4 , 31.5 ] , [ 1.1 , 52 ] , [ 8 , 53 ] , [ 8 , 56 ] , [ 0 , 57 ] ],
      },
      balloon: {
        scale: 0.9,
        fixed: true,
        half: [ [ 0 , 4 ] , [ 19 , 4 , 19 , 22 ] , [ 19 , 33 , 6 , 46 ] , [ 5 , 46 ] , [ 5 , 60 ] , [ 0 , 60 ] ],
        detail: [ pod( 0 , 49 , 7 , 3.4 ) , this.outline( [ [ 0 , 8 ] , [ 6 , 12 , 6 , 23 ] , [ 6 , 33 , 2 , 42 ] , [ 0 , 42 ] ] ) ],
      },
      airship: {
        scale: 1.2,
        half: [ [ 0 , 3 ] , [ 11 , 7 , 11 , 26 ] , [ 11 , 38 , 6.5 , 48 ] , [ 15 , 52 ] , [ 15 , 60 ] , [ 4 , 57 ] , [ 0 , 62 ] ],
        detail: [ pod( 4.6 , 27 , 1.6 , 32 ) , pod( -4.6 , 27 , 1.6 , 32 ) ],
      },
      helicopter: {
        scale: 1.1,
        half: cabin,
        pairs: [ [ 3.5 , 48 , 6 , 2.6 ] ],
        parts: [ ...blades( 0 , 22 , 25 , 3.8 , [ 45 , 135 , 225 , 315 ] ) , pod( 3.2 , 55 , 1.8 , 11 ) ],
        detail: [ disc( 0 , 22 , 2.2 ) ],
      },
      military_helicopter: {
        scale: 1.15,
        half: [ [ 0 , 3 ] , [ 3.8 , 5 , 4 , 14 ] , [ 4 , 20 ] , [ 13 , 21.5 ] , [ 13 , 26 ] , [ 4 , 27 ] , [ 3.6 , 34 ] , [ 1.8 , 38 ] , [ 1.5 , 53 ] , [ 9 , 54 ] , [ 9 , 58 ] , [ 0 , 59 ] ],
        pairs: [ [ 12.5 , 23.5 , 3.4 , 11 ] ],
        parts: [ ...blades( 0 , 23 , 28 , 3.8 , [ 35 , 145 , 215 , 325 ] ) , pod( 3 , 59 , 1.8 , 9 ) ],
        detail: [ disc( 0 , 23 , 2 ) ],
      },
      tandem_helicopter: {
        scale: 1.2,
        half: [ [ 0 , 8 ] , [ 5.5 , 9 , 5.5 , 17 ] , [ 5.5 , 52 ] , [ 5 , 58 , 0 , 58 ] ],
        pairs: [ [ 6 , 48 , 4 , 10 ] ],
        parts: [ ...blades( 0 , 15 , 22 , 3.8 , [ 60 , 180 , 300 ] ) , ...blades( 0 , 50 , 22 , 3.8 , [ 0 , 120 , 240 ] ) ],
        detail: [ disc( 0 , 15 , 2.2 ) , disc( 0 , 50 , 2.2 ) ],
      },
      tiltrotor: {
        scale: 1.1,
        half: [ [ 0 , 6 ] , [ 4.4 , 8 , 4.4 , 17 ] , [ 4.4 , 25 ] , [ 20 , 24 ] , [ 20 , 32 ] , [ 4.4 , 33 ] , [ 2.4 , 52 ] , [ 10 , 52 ] , [ 10 , 59 ] , [ 0 , 57 ] ],
        pairs: [ [ 20 , 27 , 5 , 15 ] ],
        parts: [ ...blades( 20 , 20 , 12.5 , 3.2 , [ 60 , 180 , 300 ] ) , ...blades( -20 , 20 , 12.5 , 3.2 , [ 60 , 180 , 300 ] ) ],
      },
      fighter: {
        scale: 1,
        half: [ [ 0 , 2 ] , [ 2.6 , 9 , 3 , 18 ] , [ 6 , 24 ] , [ 23 , 41 ] , [ 23 , 45.5 ] , [ 7 , 45.5 ] , [ 7 , 49 ] , [ 14 , 56 ] , [ 14 , 60 ] , [ 5 , 58.5 ] , [ 4 , 61 ] , [ 1 , 61 ] , [ 0 , 57 ] ],
        detail: [ this.outline( [ [ 0 , 12 ] , [ 1.6 , 15 , 1.4 , 21 ] , [ 0 , 23 ] ] ) ],
      },
      bomber: {
        scale: 1.35,
        half: [ [ 0 , 2 ] , [ 3 , 4 , 3 , 12 ] , [ 3 , 18 ] , [ 31 , 41 ] , [ 31.5 , 44.5 ] , [ 3 , 30 ] , [ 2.6 , 52 ] , [ 12 , 58 ] , [ 12 , 61 ] , [ 0 , 60 ] ],
        pairs: [ [ 9.5 , 23 , 2.6 , 8 ] , [ 12.8 , 25.5 , 2.6 , 8 ] , [ 19.5 , 31.5 , 2.6 , 8 ] , [ 22.8 , 34 , 2.6 , 8 ] ],
      },
      stealth_bomber: {
        scale: 1.25,
        half: [ [ 0 , 14 ] , [ 31 , 38 ] , [ 27 , 43 ] , [ 18 , 36.5 ] , [ 10 , 43.5 ] , [ 5.5 , 40 ] , [ 0 , 46 ] ],
        detail: [ this.outline( [ [ 0 , 19 ] , [ 2.6 , 22 , 2.2 , 26 ] , [ 0 , 26 ] ] ) ],
      },
      military_transport: {
        scale: 1.3,
        half: [ [ 0 , 2 ] , [ 5.8 , 4 , 5.8 , 13 ] , [ 5.8 , 21 ] , [ 30 , 35 ] , [ 30.5 , 39.5 ] , [ 5.8 , 35.5 ] , [ 5 , 43 ] , [ 2.2 , 53 ] , [ 13.5 , 58 ] , [ 13.5 , 62 ] , [ 0 , 60 ] ],
        pairs: [ [ 12 , 24 , 4.2 , 9 ] , [ 20.5 , 29 , 4.2 , 9 ] ],
      },
      tanker: {
        scale: 1.25,
        half: [ [ 0 , 1 ] , [ 3.8 , 2.5 , 3.8 , 10 ] , [ 3.8 , 18 ] , [ 29 , 36 ] , [ 29 , 39.5 ] , [ 3.8 , 33 ] , [ 3 , 44 ] , [ 11.5 , 49.5 ] , [ 11.5 , 52.5 ] , [ 1.2 , 51 ] , [ 1 , 59 ] , [ 0 , 59 ] ],
        pairs: [ [ 10.5 , 23.5 , 3.8 , 8 ] , [ 19 , 29.5 , 3.8 , 8 ] ],
        parts: [ this.shape( [ [ -4.5 , 56.5 ] , [ 0 , 54.5 ] , [ 4.5 , 56.5 ] , [ 4.5 , 58.5 ] , [ 0 , 57.5 ] , [ -4.5 , 58.5 ] ] ) , disc( 0 , 61 , 1.8 ) ],
      },
      radar_plane: {
        scale: 1.3,
        half: [ [ 0 , 2 ] , [ 3.8 , 3.5 , 3.8 , 11 ] , [ 3.8 , 19 ] , [ 29.5 , 36 ] , [ 29.5 , 40 ] , [ 3.8 , 33 ] , [ 3 , 51 ] , [ 12 , 57.5 ] , [ 12 , 60.5 ] , [ 0 , 60 ] ],
        pairs: [ [ 11 , 24 , 3.8 , 8 ] , [ 19.5 , 30 , 3.8 , 8 ] ],
        parts: [ disc( 0 , 42.5 , 9 ) ],
        detail: [ this.shape( [ [ -8 , 41 ] , [ 8 , 41 ] , [ 8 , 44 ] , [ -8 , 44 ] ] ) ],
      },
      spy_plane: {
        scale: 1.1,
        half: [ [ 0 , 5 ] , [ 2.8 , 9 , 3 , 18 ] , [ 3 , 25 ] , [ 31.5 , 31 ] , [ 31.5 , 34 ] , [ 3 , 34.5 ] , [ 2.2 , 52 ] , [ 10.5 , 54 ] , [ 10.5 , 57.5 ] , [ 0 , 60 ] ],
        pairs: [ [ 13.5 , 29.5 , 3.4 , 13 ] ],
      },
      drone: {
        scale: 0.9,
        half: [ [ 0 , 9 ] , [ 4 , 10 , 3.4 , 18 ] , [ 2.2 , 27 ] , [ 31.5 , 28.5 ] , [ 31.5 , 31.5 ] , [ 2.2 , 34 ] , [ 1.8 , 46 ] , [ 12 , 55 ] , [ 10 , 57.5 ] , [ 1.8 , 51 ] , [ 0 , 52 ] ],
        parts: [ pod( 0 , 53 , 10 , 2 ) ],
      },
      rocket: {
        scale: 0.9,
        half: [ [ 0 , 2 ] , [ 7 , 9 , 7 , 24 ] , [ 7 , 38 ] , [ 15 , 48 ] , [ 15 , 55 ] , [ 6 , 50 ] , [ 4 , 50 ] , [ 0 , 62 ] ],
        detail: [ disc( 0 , 22 , 3.2 ) ],
      },
      vehicle: {
        scale: 0.6,
        half: [ [ 0 , 8 ] , [ 10 , 8 , 11 , 14 ] , [ 11 , 54 ] , [ 10 , 57 , 0 , 57 ] ],
        pairs: [ [ 11.5 , 18 , 4 , 9 ] , [ 11.5 , 46 , 4 , 9 ] ],
        detail: [ this.shape( [ [ -7 , 18 ] , [ 7 , 18 ] , [ 6 , 25 ] , [ -6 , 25 ] ] ) ],
      },
      unknown: { scale: 0.75 , half: [ [ 0 , 5 ] , [ 21 , 56 ] , [ 0 , 44 ] ] },
    };
  },

  // Each icon's path data, worked out once.
  made: null,

  all() {
    if ( this.made ) return this.made;
    const text = ( parts ) => parts.map( ( part ) => part.d.join( " " ) ).join( " " );
    this.made = {};
    Object.entries( this.drawings() ).forEach( ( [ name , drawing ] ) => {
      const pairs = ( drawing.pairs || [] ).flatMap( ( [ x , ...rest ] ) => [ this.pod( x , ...rest ) , this.pod( -x , ...rest ) ] );
      this.made[ name ] = {
        scale: drawing.scale,
        fixed: Boolean( drawing.fixed ),
        body: text( [ this.outline( drawing.half ) , ...pairs , ...( drawing.parts || [] ) ] ),
        detail: text( drawing.detail || [] ),
      };
    } );
    return this.made;
  },

  // A name this page does not know, from a newer server, is drawn as unknown.
  of( name ) {
    return this.all()[ name ] || this.all().unknown;
  },

  label( name ) {
    return I18n.get( "aircraft_icons." + name );
  },

  svg( name ) {
    const space = "http://www.w3.org/2000/svg";
    const icon = this.of( name );
    const svg = document.createElementNS( space , "svg" );
    svg.setAttribute( "viewBox" , [ -this.size / 2 , 0 , this.size , this.size ].join( " " ) );
    svg.setAttribute( "aria-hidden" , "true" );
    svg.setAttribute( "class" , "aircraft-shape" );
    [ [ "body" , icon.body ] , [ "detail" , icon.detail ] ].forEach( ( [ part , d ] ) => {
      if ( !d ) return;
      const path = document.createElementNS( space , "path" );
      path.setAttribute( "class" , "aircraft-" + part );
      path.setAttribute( "d" , d );
      svg.appendChild( path );
    } );
    return svg;
  },

  // The key under the map: every icon with its name.
  fillKey( list ) {
    Dom.swap( list , ...Object.keys( this.all() ).map( ( name ) => Dom.el( "li" , {
      class: "d-flex align-items-center gap-2",
      attrs: { "data-key": name },
      children: [ this.svg( name ) , Dom.el( "span" , { text: this.label( name ) } ) ],
    } ) ) );
  },
};
