// Distances and heights in the person's units. The server works in meters and
// feet throughout; only what is shown and typed is converted.
const Units = {
  metric: false,

  set( units ) {
    this.metric = units === "metric";
  },

  // The larger and smaller unit's names.
  far() { return I18n.get( this.metric ? "map.unit_km" : "map.unit_mi" ); },
  near() { return I18n.get( this.metric ? "map.unit_m" : "map.unit_ft" ); },

  metersToFar( meters ) { return meters / ( this.metric ? 1000 : 1609.344 ); },
  farToMeters( value ) { return value * ( this.metric ? 1000 : 1609.344 ); },
  feetToNear( feet ) { return this.metric ? feet * 0.3048 : feet; },
  nearToFeet( value ) { return this.metric ? value / 0.3048 : value; },

  distance( meters ) {
    return this.metersToFar( meters ).toFixed( 1 ) + " " + this.far();
  },

  height( feet ) {
    const step = this.metric ? 10 : 100;
    return ( Math.round( this.feetToNear( feet ) / step ) * step ).toLocaleString() + " " + this.near();
  },

  // A number for an input: no more digits than anyone would type.
  round( value , digits ) {
    return String( Number( value.toFixed( digits ) ) );
  },
};
