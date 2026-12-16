// A person's Aircraft sources screen: which sources they use, their own keys for
// the ones that take one, and, for an instance's admins, the keys everyone in it
// shares. Your key is used first, then the instance's, then the server's (js/sources.js). A saved
// key is never shown again.
const SourceKeys = {
  cards: [],

  async init( me , admin ) {
    Dom.show( Dom.get( "source-keys-panel" ) , true );
    this.canWrite = !me.viewing && me.role !== "viewer";
    this.add( "my-source-keys" , "/api/sources" );
    if ( admin ) {
      Dom.show( Dom.get( "shared-source-keys-panel" ) , true );
      this.add( "shared-source-keys" , "/api/admin/sources" );
    }
    const shared = Dom.get( "my-sources-shared" );
    shared.disabled = !this.canWrite;
    shared.addEventListener( "change" , () => this.choose( "/api/sources/shared" , shared.checked , I18n.get( "source_keys.shared_switch" ) , shared.id ) );
    window.addEventListener( "nav" , ( event ) => {
      if ( event.detail.screen === "source-keys" ) this.refresh().catch( ( error ) => App.showError( error.message ) );
    } );
    await this.refresh();
  },

  add( id , path ) {
    const card = { id , path , source: null };
    this.cards.push( card );
    Dom.onSubmit( Dom.get( id + "-form" ) , async ( event ) => {
      event.preventDefault();
      if ( await this.save( card , card.source , Dom.get( id + "-input" ).value.trim() ) ) this.close( card );
    } );
    Dom.get( id + "-cancel" ).addEventListener( "click" , () => this.close( card ) );
  },

  // Switches a source, or shared positions, on or off for this person.
  async choose( path , enabled , label , id ) {
    const set = async ( value ) => {
      await Api.post( path , { enabled: value } );
      await this.refresh();
      FlyoverMap.poll();
    };
    try {
      await Undo.run( { label , do: () => set( enabled ) , undo: () => set( !enabled ) } );
    } catch ( error ) {
      App.showError( error.message );
      // Back to what is saved.
      await this.refresh();
    }
    // The rows were made again, so the keyboard is put back where it was.
    if ( Dom.get( id ) ) Dom.get( id ).focus();
  },

  tick( source ) {
    const id = "my-source-" + source.name;
    const box = Dom.el( "input" , { class: "form-check-input" , attrs: { id , type: "checkbox" , "aria-label": I18n.get( "source_keys.choose" ).replace( "{name}" , source.label ) } } );
    box.checked = source.chosen;
    box.disabled = !this.canWrite;
    box.addEventListener( "change" , () => this.choose( "/api/sources/" + source.name + "/enabled" , box.checked , source.label , id ) );
    return Dom.el( "td" , { children: [ box ] } );
  },

  open( card , source ) {
    card.source = source;
    Dom.text( Dom.get( card.id + "-label" ) , I18n.get( "sources.key_label" ).replace( "{name}" , source.label ) );
    Dom.text( Dom.get( card.id + "-help" ) , Sources.keyHelp( source ) );
    Dom.get( card.id + "-input" ).value = "";
    Dom.show( Dom.get( card.id + "-form" ) , true );
    Dom.get( card.id + "-input" ).focus();
  },

  close( card ) {
    Dom.get( card.id + "-input" ).value = "";
    Dom.show( Dom.get( card.id + "-form" ) , false );
  },

  // Not undoable: the key is never shown again, so there is nothing to put back.
  async save( card , source , key ) {
    try {
      await Api.post( card.path + "/" + source.name + "/key" , { key } );
      // Both cards: an instance's key changes what a person's falls back to.
      await this.refresh();
      Dom.toast( I18n.get( "ui.saved" ) , "ok" );
    } catch ( error ) {
      App.showError( error.message );
      return false;
    }
    return true;
  },

  async remove( card , source ) {
    if ( await Dom.confirm( I18n.get( "source_keys.remove_confirm" ).replace( "{name}" , source.label ) ) ) await this.save( card , source , "" );
  },

  // How the key this card is about is doing; nothing without one.
  status( source ) {
    const cell = Dom.el( "td" );
    const badge = ( key , look ) => cell.appendChild( Dom.badge( I18n.get( "sources.status_" + key ) , look ) );
    const line = ( text ) => cell.appendChild( Dom.el( "div" , { class: "small text-body-secondary" , text } ) );
    if ( !source.enabled ) {
      badge( "off" , "secondary" );
      line( I18n.get( "source_keys.off_by_owner" ) );
      return cell;
    }
    if ( source.chosen && source.needs_key && source.key_from === "none" ) {
      badge( "no_key" , "warning" );
      return cell;
    }
    if ( !source.key_set ) {
      if ( source.reserve ) badge( "reserve" , "info" );
      return cell;
    }
    if ( source.last_error ) {
      badge( "failed" , "danger" );
      line( source.last_error );
      if ( source.retry_at ) line( I18n.get( "sources.retry_at" ).replace( "{when}" , Dom.ago( new Date( source.retry_at ) ) ) );
    } else if ( source.last_ok ) badge( "ok" , "success" );
    else if ( source.reserve ) badge( "reserve" , "info" );
    else badge( "idle" , "secondary" );
    if ( source.daily > 0 ) line( I18n.get( "source_keys.use" ).replace( "{used}" , String( source.used_today ) ).replace( "{daily}" , String( source.daily ) ) );
    return cell;
  },

  row( card , source ) {
    const button = ( key , look , click ) => Dom.el( "button" , { class: "btn btn-sm " + look , text: I18n.get( "sources." + key ) , attrs: { type: "button" } , on: { click } } );
    const actions = this.canWrite && source.takes_key ? [ Dom.rowActions( source.label , [
      button( source.key_set ? "key_change" : "key_add" , "btn-outline-primary" , () => this.open( card , source ) ),
      source.key_set ? button( "key_remove" , "btn-outline-danger" , () => this.remove( card , source ) ) : null,
    ] , 2 ) ] : [];
    return Dom.el( "tr" , { attrs: { "data-key": card.id + "-" + source.name } , children: [
      card.id === "my-source-keys" ? this.tick( source ) : null,
      Dom.el( "td" , { children: [ Dom.el( "a" , { text: source.label , attrs: { href: source.website , target: "_blank" , rel: "noopener" } } ) ] } ),
      Dom.el( "td" , { text: I18n.get( "source_keys.from_" + ( source.key_from === "none" && !source.needs_key ? "optional" : source.key_from ) ) } ),
      this.status( source ),
      Dom.el( "td" , { children: actions } ),
    ].filter( Boolean ) } );
  },

  async refresh() {
    await Promise.all( this.cards.map( async ( card ) => {
      const payload = await Api.request( card.path );
      Dom.swap( Dom.get( card.id + "-table" ).querySelector( "tbody" ) , ...payload.sources.map( ( source ) => this.row( card , source ) ) );
      Pager.label( card.id + "-table" );
      if ( payload.shared !== undefined ) Dom.get( "my-sources-shared" ).checked = payload.shared;
    } ) );
  },
};
