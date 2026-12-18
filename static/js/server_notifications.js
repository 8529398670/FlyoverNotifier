// The owner's part of the Notifications screen: the Pushover app token and the
// iPB connection, which every instance sends alerts with. The owner has it
// inside an instance, under their own settings, and in control, where there is
// no zone to alert for and so nothing else on the screen.
const ServerNotifications = {
  owner: false,
  inControl: false,

  async init( me ) {
    this.owner = me.is_owner === true;
    this.inControl = me.scope === "c";
    if ( !this.owner ) return;
    if ( this.inControl ) {
      Dom.all( "#notifications-panel > :not(h2):not([data-server-wide])" ).forEach( ( part ) => Dom.show( part , false ) );
      Dom.show( Dom.get( "notifications-panel" ) , true );
    }
    Dom.all( "[data-server-wide]" ).forEach( ( part ) => Dom.show( part , true ) );
    Dom.onSubmit( Dom.get( "server-pushover-form" ) , async ( event ) => {
      event.preventDefault();
      await this.save( "/api/owner/pushover" , { token: Dom.get( "server-pushover-token" ).value.trim() } );
    } );
    Dom.onPress( Dom.get( "server-pushover-remove" ) , () => this.save( "/api/owner/pushover" , { token: "" } ) );
    Dom.onSubmit( Dom.get( "server-ipb-form" ) , async ( event ) => {
      event.preventDefault();
      const saved = await this.save( "/api/owner/ipb" , { url: Dom.get( "server-ipb-url" ).value.trim() , token: Dom.get( "server-ipb-token" ).value.trim() } );
      if ( saved ) Undo.saved( event.target );
    } );
    await this.refresh();
  },

  async refresh() {
    const payload = await Api.request( "/api/owner/notifications" );
    const address = Dom.get( "server-ipb-url" );
    if ( document.activeElement !== address ) address.value = payload.ipb_url;
    Dom.show( Dom.get( "server-ipb-token-help" ) , payload.ipb_token_set );
    Dom.show( Dom.get( "server-pushover-form" ) , payload.pushover_on );
    Dom.show( Dom.get( "server-pushover-off" ) , !payload.pushover_on );
    Dom.show( Dom.get( "server-pushover-token-help" ) , payload.pushover_token_set );
    Dom.show( Dom.get( "server-pushover-remove" ) , payload.pushover_token_set );
  },

  async save( path , body ) {
    try {
      await Api.post( path , body );
      [ "server-pushover-token" , "server-ipb-token" ].forEach( ( id ) => { Dom.get( id ).value = ""; } );
      await this.refresh();
      // The owner's own cards above say what the server can send with.
      if ( !this.inControl ) await Notifications.refresh();
      Dom.toast( I18n.get( "ui.saved" ) , "ok" );
    } catch ( error ) {
      App.showError( error.message );
      return false;
    }
    return true;
  },
};
