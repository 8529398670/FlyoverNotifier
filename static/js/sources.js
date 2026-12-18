// The owner's Aircraft sources screen: each ADS-B service, its key and how it
// is doing, the iPB connection and the Pushover token. Only in the owner's own session, not
// inside an instance: these belong to the whole server.
const Sources = {
  keyFor: "",

  async init( me ) {
    if ( !me.is_owner || me.scope !== "c" ) return;
    Dom.show( Dom.get( "sources-panel" ) , true );
    Dom.onSubmit( Dom.get( "source-key-form" ) , async ( event ) => {
      event.preventDefault();
      if ( await this.change( "/key" , this.keyFor , { key: Dom.get( "source-key" ).value.trim() } ) ) this.closeKey();
    } );
    Dom.get( "source-key-cancel" ).addEventListener( "click" , () => this.closeKey() );
    Dom.onSubmit( Dom.get( "sources-ipb-form" ) , ( event ) => this.saveIPB( event ) );
    Dom.onSubmit( Dom.get( "sources-pushover-form" ) , async ( event ) => {
      event.preventDefault();
      await this.savePushover( Dom.get( "sources-pushover-token" ).value.trim() );
    } );
    Dom.onPress( Dom.get( "sources-pushover-remove" ) , () => this.savePushover( "" ) );
    window.addEventListener( "nav" , ( event ) => {
      if ( event.detail.screen === "sources" ) this.refresh();
    } );
    await this.refresh();
  },

  async change( what , name , body ) {
    try {
      await Api.post( "/api/owner/sources/" + name + what , body );
      await this.refresh();
    } catch ( error ) {
      App.showError( error.message );
      return false;
    }
    return true;
  },

  openKey( source ) {
    this.keyFor = source.name;
    Dom.text( Dom.get( "source-key-label" ) , I18n.get( "sources.key_label" ).replace( "{name}" , source.label ) );
    Dom.text( Dom.get( "source-key-help" ) , this.keyHelp( source ) );
    Dom.get( "source-key" ).value = "";
    Dom.show( Dom.get( "source-key-form" ) , true );
    Dom.get( "source-key" ).focus();
  },

  keyHelp( source ) {
    return ( source.key_pair ? I18n.get( "sources.key_pair_help" ) + " " : "" ) + I18n.get( "sources.key_help" );
  },

  closeKey() {
    Dom.get( "source-key" ).value = "";
    Dom.show( Dom.get( "source-key-form" ) , false );
  },

  async removeKey( source ) {
    if ( await Dom.confirm( I18n.get( "sources.key_remove_confirm" ).replace( "{name}" , source.label ) ) ) await this.change( "/key" , source.name , { key: "" } );
  },

  toggle( source ) {
    const set = ( enabled ) => this.change( "/enabled" , source.name , { enabled } );
    return Undo.run( { label: source.label , do: () => set( !source.enabled ) , undo: () => set( source.enabled ) } );
  },

  status( source ) {
    const badge = ( key , look ) => Dom.badge( I18n.get( "sources.status_" + key ) , look );
    if ( !source.enabled ) return badge( "off" , "secondary" );
    if ( source.needs_key && !source.key_set ) return badge( "no_key" , "secondary" );
    if ( source.last_error ) return badge( "failed" , "danger" );
    if ( source.reserve ) return badge( "reserve" , "info" );
    return source.last_ok ? badge( "ok" , "success" ) : badge( "idle" , "secondary" );
  },

  row( source ) {
    const button = ( key , look , click ) => Dom.el( "button" , { class: "btn btn-sm " + look , text: I18n.get( "sources." + key ) , attrs: { type: "button" } , on: { click } } );
    const status = Dom.el( "td" , { children: [ this.status( source ) ] } );
    if ( source.enabled && source.last_error ) {
      status.appendChild( Dom.el( "div" , { class: "small" , text: source.last_error } ) );
      if ( source.retry_at ) status.appendChild( Dom.el( "div" , { class: "small text-body-secondary" , text: I18n.get( "sources.retry_at" ).replace( "{when}" , Dom.ago( new Date( source.retry_at ) ) ) } ) );
    }
    return Dom.el( "tr" , { attrs: { "data-key": "source-" + source.name } , children: [
      Dom.el( "td" , { children: [ Dom.el( "a" , { text: source.label , attrs: { href: source.website , target: "_blank" , rel: "noopener" } } ) ] } ),
      status,
      Dom.el( "td" , { children: [
        Dom.when( source.last_ok , I18n.get( "sources.last_never" ) ),
        Dom.el( "div" , { class: "small text-body-secondary" , text: source.last_ok ? I18n.get( "sources.last_count" ).replace( "{count}" , String( source.last_count ) ) : "" } ),
      ] } ),
      Dom.el( "td" , { text: source.daily > 0 ? I18n.get( "sources.use" ).replace( "{used}" , String( source.used_today ) ).replace( "{daily}" , String( source.daily ) ) : "" } ),
      Dom.el( "td" , { children: [ Dom.rowActions( source.label , [
        source.takes_key ? button( source.key_set ? "key_change" : "key_add" , "btn-outline-primary" , () => this.openKey( source ) ) : null,
        button( source.enabled ? "turn_off" : "turn_on" , "btn-outline-secondary" , () => this.toggle( source ) ),
        source.key_set ? button( "key_remove" , "btn-outline-danger" , () => this.removeKey( source ) ) : null,
      ] , 3 ) ] } ),
    ] } );
  },

  async refresh() {
    const payload = await Api.request( "/api/owner/sources" );
    Dom.swap( Dom.get( "sources-table" ).querySelector( "tbody" ) , ...payload.sources.map( ( source ) => this.row( source ) ) );
    Pager.label( "sources-table" );
    const address = Dom.get( "sources-ipb-url" );
    if ( document.activeElement !== address ) address.value = payload.ipb_url;
    Dom.show( Dom.get( "sources-ipb-token-help" ) , payload.ipb_token_set );
    Dom.show( Dom.get( "sources-pushover-form" ) , payload.pushover_on );
    Dom.show( Dom.get( "sources-pushover-off" ) , !payload.pushover_on );
    Dom.show( Dom.get( "sources-pushover-token-help" ) , payload.pushover_token_set );
    Dom.show( Dom.get( "sources-pushover-remove" ) , payload.pushover_token_set );
  },

  async savePushover( token ) {
    try {
      await Api.post( "/api/owner/pushover" , { token } );
      Dom.get( "sources-pushover-token" ).value = "";
      await this.refresh();
      Dom.toast( I18n.get( "ui.saved" ) , "ok" );
    } catch ( error ) { App.showError( error.message ); }
  },

  async saveIPB( event ) {
    event.preventDefault();
    try {
      await Api.post( "/api/owner/ipb" , { url: Dom.get( "sources-ipb-url" ).value.trim() , token: Dom.get( "sources-ipb-token" ).value.trim() } );
      Dom.get( "sources-ipb-token" ).value = "";
      Undo.saved( event.target );
      await this.refresh();
      Dom.toast( I18n.get( "ui.saved" ) , "ok" );
    } catch ( error ) { App.showError( error.message ); }
  },
};
