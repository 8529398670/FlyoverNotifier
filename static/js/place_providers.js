// Who finds the places people search the map for: the Address search screen,
// with a person's choice, their own keys and their past searches, and for an
// instance's admins the keys everyone in it shares. The server's own keys are
// the owner's, on their Aircraft sources screen. The nearest key is used, as
// for the aircraft sources (source_keys.js), and is never shown again.
const PlaceProviders = {
  cards: [],
  canWrite: false,

  async init( me , admin ) {
    Dom.show( Dom.get( "place-providers-panel" ) , true );
    this.canWrite = !me.viewing && me.role !== "viewer";
    this.add( "my-places" , "/api/places/providers" );
    if ( admin ) {
      Dom.show( Dom.get( "shared-places-panel" ) , true );
      this.add( "shared-places" , "/api/admin/place-providers" );
    }
    Dom.onPress( Dom.get( "places-clear" ) , () => this.clearPast() );
    await this.start( "place-providers" );
  },

  // The owner's own session, outside every instance.
  async initOwner( me ) {
    if ( !me.is_owner || me.scope !== "c" ) return;
    this.canWrite = true;
    this.add( "server-places" , "/api/owner/place-providers" );
    await this.start( "sources" );
  },

  async start( screen ) {
    window.addEventListener( "nav" , ( event ) => {
      if ( event.detail.screen === screen ) this.refresh().catch( ( error ) => App.showError( error.message ) );
    } );
    await this.refresh();
  },

  add( id , path ) {
    const card = { id , path , provider: null };
    this.cards.push( card );
    Dom.onSubmit( Dom.get( id + "-form" ) , async ( event ) => {
      event.preventDefault();
      if ( await this.save( card , card.provider , Dom.get( id + "-input" ).value.trim() ) ) this.close( card );
    } );
    Dom.get( id + "-cancel" ).addEventListener( "click" , () => this.close( card ) );
  },

  // ---- the choice

  async choose( provider , before ) {
    const set = async ( name ) => {
      await Api.post( "/api/places/provider" , { name } );
      await Promise.all( [ this.refresh() , Zones.refresh() ] );
    };
    try {
      if ( before ) await Undo.run( { label: I18n.get( "undo.place_provider" ) , do: () => set( provider.name ) , undo: () => set( before.name ) } );
      else await set( provider.name );
    } catch ( error ) {
      App.showError( error.message );
      // Back to what is saved.
      await this.refresh();
    }
    // The rows were made again, so the keyboard is put back where it was.
    const radio = Dom.get( "place-provider-" + provider.name );
    if ( radio ) radio.focus();
  },

  radio( provider , before ) {
    const radio = Dom.el( "input" , { class: "form-check-input" , attrs: { id: "place-provider-" + provider.name , type: "radio" , name: "place-provider" , "aria-label": I18n.get( "place_providers.choose" ).replace( "{name}" , provider.label ) } } );
    radio.checked = provider.chosen;
    radio.disabled = !this.canWrite || !provider.enabled || ( provider.needs_key && provider.key_from === "none" && !provider.chosen );
    radio.addEventListener( "change" , () => this.choose( provider , before ) );
    return Dom.el( "td" , { children: [ radio ] } );
  },

  // ---- keys

  open( card , provider ) {
    card.provider = provider;
    Dom.text( Dom.get( card.id + "-label" ) , I18n.get( "sources.key_label" ).replace( "{name}" , provider.label ) );
    Dom.text( Dom.get( card.id + "-help" ) , I18n.get( "place_providers.key_help_" + provider.name ) + " " + I18n.get( "sources.key_help" ) );
    Dom.get( card.id + "-input" ).value = "";
    Dom.show( Dom.get( card.id + "-form" ) , true );
    Dom.get( card.id + "-input" ).focus();
  },

  close( card ) {
    Dom.get( card.id + "-input" ).value = "";
    Dom.show( Dom.get( card.id + "-form" ) , false );
  },

  // Not undoable: the key is never shown again, so there is nothing to put back.
  async save( card , provider , key ) {
    try {
      await Api.post( card.path + "/" + provider.name + "/key" , { key } );
      // Every card: an instance's key changes what a person's falls back to.
      await this.refresh();
      Dom.toast( I18n.get( "ui.saved" ) , "ok" );
    } catch ( error ) {
      App.showError( error.message );
      return false;
    }
    return true;
  },

  async remove( card , provider ) {
    if ( await Dom.confirm( I18n.get( "place_providers.remove_confirm" ).replace( "{name}" , provider.label ) ) ) await this.save( card , provider , "" );
  },

  // ---- past searches

  async clearPast() {
    if ( !( await Dom.confirm( I18n.get( "place_providers.clear_confirm" ) ) ) ) return;
    try {
      await Api.post( "/api/places/history/clear" );
      await Zones.refresh();
      Dom.toast( I18n.get( "place_providers.cleared" ) , "ok" );
    } catch ( error ) { App.showError( error.message ); }
  },

  // ---- the rows

  name( provider ) {
    const cell = Dom.el( "td" , { children: [ Dom.el( "a" , { text: provider.label , attrs: { href: provider.website , target: "_blank" , rel: "noopener" } } ) ] } );
    cell.appendChild( Dom.el( "div" , { class: "small text-body-secondary" , text: I18n.get( "place_providers.about_" + provider.name ) } ) );
    return cell;
  },

  // How much of the day's limits is gone, or why it cannot be used.
  status( card , provider ) {
    const cell = Dom.el( "td" );
    const line = ( key , used , daily ) => {
      if ( daily > 0 ) cell.appendChild( Dom.el( "div" , { class: "small text-nowrap" , text: I18n.get( "place_providers.use_" + key ).replace( "{used}" , String( used ) ).replace( "{daily}" , String( daily ) ) } ) );
    };
    if ( !provider.enabled ) cell.appendChild( Dom.badge( I18n.get( "sources.status_off" ) , "secondary" ) );
    else if ( provider.key_from === "none" && provider.needs_key ) cell.appendChild( Dom.badge( I18n.get( "sources.status_no_key" ) , provider.chosen ? "warning" : "secondary" ) );
    else {
      line( "search" , provider.used , provider.daily );
      line( "suggest" , provider.used_suggest , provider.daily_suggest );
      line( "tiles" , provider.used_tiles , provider.daily_tiles );
    }
    return cell;
  },

  row( card , provider , chosen ) {
    const mine = card.id === "my-places";
    const button = ( key , look , click ) => Dom.el( "button" , { class: "btn btn-sm " + look , text: I18n.get( "sources." + key ) , attrs: { type: "button" } , on: { click } } );
    const actions = this.canWrite && provider.needs_key ? [ Dom.rowActions( provider.label , [
      button( provider.key_set ? "key_change" : "key_add" , "btn-outline-primary" , () => this.open( card , provider ) ),
      provider.key_set ? button( "key_remove" , "btn-outline-danger" , () => this.remove( card , provider ) ) : null,
    ] , 2 ) ] : [];
    return Dom.el( "tr" , { attrs: { "data-key": card.id + "-" + provider.name } , children: [
      mine ? this.radio( provider , chosen ) : null,
      this.name( provider ),
      Dom.el( "td" , { text: I18n.get( "source_keys.from_" + ( provider.needs_key ? provider.key_from : "optional" ) ) } ),
      this.status( card , provider ),
      Dom.el( "td" , { children: actions } ),
    ].filter( Boolean ) } );
  },

  async refresh() {
    await Promise.all( this.cards.map( async ( card ) => {
      const { providers } = await Api.request( card.path );
      const chosen = providers.find( ( provider ) => provider.chosen );
      Dom.swap( Dom.get( card.id + "-table" ).querySelector( "tbody" ) , ...providers.map( ( provider ) => this.row( card , provider , chosen ) ) );
      Pager.label( card.id + "-table" );
    } ) );
  },
};
