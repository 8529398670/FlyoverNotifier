// How alerts reach a person: Web Push to their own devices, their iPB key, and
// the units everything is written in. A subscription outlives a session, so
// the devices list is how a lost phone stops getting alerts.
const Notifications = {
  worker: null,
  ipbKeySet: false,

  supported() {
    return "serviceWorker" in navigator && "PushManager" in window && "Notification" in window;
  },

  // An iPad asks to be treated as a Mac, but still has a touch screen.
  onIOS() {
    return /iPhone|iPad|iPod/.test( navigator.userAgent ) || ( navigator.platform === "MacIntel" && navigator.maxTouchPoints > 1 );
  },

  standalone() {
    return window.matchMedia( "(display-mode: standalone)" ).matches || navigator.standalone === true;
  },

  async init() {
    Dom.show( Dom.get( "notifications-panel" ) , true );
    Dom.show( Dom.get( "install-card" ) , this.onIOS() && !this.standalone() );
    if ( this.supported() ) {
      this.worker = navigator.serviceWorker.register( "/sw.js" );
      this.worker.catch( () => { this.worker = null; } );
    }
    Dom.onPress( Dom.get( "notify-enable" ) , () => this.enable() );
    Dom.onPress( Dom.get( "notify-disable" ) , () => this.disable() );
    Dom.onPress( Dom.get( "notify-test" ) , () => this.test() );
    Dom.onSubmit( Dom.get( "ipb-form" ) , async ( event ) => {
      event.preventDefault();
      const value = Dom.get( "ipb-key" ).value.trim();
      if ( value !== "" ) await this.saveIPBKey( value );
    } );
    Dom.onPress( Dom.get( "ipb-remove" ) , () => this.saveIPBKey( "" ) );
    Dom.all( "[name=units]" ).forEach( ( input ) => input.addEventListener( "change" , () => this.changeUnits( input.value ) ) );
    await this.refresh();
  },

  // The permission question only appears from a tap, and awaiting anything
  // before it can lose the tap, so it comes first.
  async enable() {
    const permission = await Notification.requestPermission();
    if ( permission === "granted" ) {
      try {
        const registration = await navigator.serviceWorker.ready;
        const key = await Api.request( "/api/push/key" );
        const subscription = await registration.pushManager.subscribe( {
          userVisibleOnly: true,
          applicationServerKey: this.keyBytes( key.public_key ),
        } );
        const details = subscription.toJSON();
        await Api.post( "/api/push/subscribe" , { endpoint: details.endpoint , p256dh: details.keys.p256dh , auth: details.keys.auth } );
      } catch ( error ) {
        App.showError( error.message );
      }
    }
    await this.refresh();
  },

  keyBytes( value ) {
    const padded = value.replace( /-/g , "+" ).replace( /_/g , "/" ) + "=".repeat( ( 4 - value.length % 4 ) % 4 );
    return Uint8Array.from( window.atob( padded ) , ( character ) => character.charCodeAt( 0 ) );
  },

  async subscription() {
    if ( !this.worker ) return null;
    try {
      const registration = await this.worker;
      return await registration.pushManager.getSubscription();
    } catch ( error ) {
      return null;
    }
  },

  // Signing out on a device stops alerts to it (App.onLogout). A failure must
  // not stop the sign-out.
  async unsubscribe() {
    const subscription = await this.subscription();
    if ( !subscription ) return;
    try {
      await Api.post( "/api/push/unsubscribe" , { endpoint: subscription.endpoint } );
    } catch ( error ) { /* the devices list can still remove it */ }
    await subscription.unsubscribe().catch( () => false );
  },

  async disable() {
    await this.unsubscribe();
    await this.refresh();
  },

  async test() {
    const box = Dom.get( "notify-result" );
    try {
      const answer = await Api.post( "/api/notifications/test" );
      const lines = answer.outcomes.map( ( outcome ) => I18n.get( outcome.ok ? "notifications.test_ok" : "notifications.test_failed" )
        .replace( "{channel}" , I18n.get( "notifications.channel_" + outcome.channel ) )
        .replace( "{reason}" , () => outcome.reason || "" ) );
      Dom.swap( box , ...( lines.length > 0 ? lines : [ I18n.get( "notifications.test_none" ) ] ).map( ( line ) => Dom.el( "li" , { text: line } ) ) );
      Dom.show( box , true );
    } catch ( error ) {
      App.showError( error.message );
    }
  },

  statusKey( subscribed ) {
    if ( !this.supported() ) return this.onIOS() ? "notifications.status_install_first" : "notifications.status_unsupported";
    if ( Notification.permission === "denied" ) return "notifications.status_denied";
    return subscribed ? "notifications.status_on" : "notifications.status_off";
  },

  async refresh() {
    const mine = await Api.request( "/api/notifications" );
    Units.set( mine.units );
    Dom.get( "units-" + mine.units ).checked = true;
    const subscribed = ( await this.subscription() ) !== null;
    Dom.text( Dom.get( "notify-status" ) , I18n.get( this.statusKey( subscribed ) ) );
    Dom.show( Dom.get( "notify-enable" ) , this.supported() && Notification.permission !== "denied" && !subscribed );
    Dom.show( Dom.get( "notify-disable" ) , subscribed );

    this.ipbKeySet = mine.ipb_ready && mine.ipb_key_set;
    Dom.show( Dom.get( "ipb-form" ) , mine.ipb_ready );
    Dom.show( Dom.get( "ipb-remove" ) , mine.ipb_key_set );
    Dom.text( Dom.get( "ipb-status" ) , I18n.get( !mine.ipb_ready ? "notifications.ipb_unavailable" : mine.ipb_key_set ? "notifications.ipb_on" : "notifications.ipb_off" ) );
    this.renderDevices( mine.devices );
  },

  deviceName( userAgent ) {
    const names = [ "iPhone" , "iPad" , "Android" , "Macintosh" , "Windows" , "Linux" ];
    const found = names.find( ( name ) => userAgent.indexOf( name ) !== -1 );
    return found === "Macintosh" ? "Mac" : found || I18n.get( "notifications.device_unknown" );
  },

  renderDevices( devices ) {
    const table = Dom.get( "devices-table" );
    Dom.swap( table.querySelector( "tbody" ) , ...devices.map( ( device ) => Dom.el( "tr" , { attrs: { "data-key": "device-" + device.id } , children: [
      Dom.el( "td" , { text: this.deviceName( device.user_agent ) } ),
      Dom.el( "td" , { children: [ Dom.when( device.created_at ) ] } ),
      Dom.el( "td" , { children: [ Dom.el( "button" , {
        class: "btn btn-sm btn-outline-danger",
        text: I18n.get( "notifications.device_remove" ),
        attrs: { type: "button" , "data-write": "" },
        on: { click: () => this.removeDevice( device ) },
      } ) ] } ),
    ] } ) ) );
    if ( devices.length === 0 ) Pager.empty( table );
    Pager.label( "devices-table" );
  },

  // Not undoable: the browser would have to subscribe again.
  async removeDevice( device ) {
    if ( !await Dom.confirm( I18n.get( "notifications.device_remove_confirm" ) ) ) return;
    try {
      await Api.post( "/api/notifications/devices/" + device.id + "/delete" );
      await this.refresh();
    } catch ( error ) { App.showError( error.message ); }
  },

  // Not undoable: the key is never shown again, so there is nothing to put back.
  async saveIPBKey( key ) {
    try {
      await Api.post( "/api/notifications/ipb-key" , { key } );
      Dom.get( "ipb-key" ).value = "";
      await this.refresh();
      Dom.toast( I18n.get( "ui.saved" ) , "ok" );
    } catch ( error ) { App.showError( error.message ); }
  },

  async applyUnits( units ) {
    await Api.post( "/api/notifications/units" , { units } );
    await this.refresh();
    await Alerts.refresh();
    FlyoverMap.poll();
  },

  async changeUnits( units ) {
    const before = units === "us" ? "metric" : "us";
    try {
      await Undo.run( { label: I18n.get( "notifications.units_heading" ) , do: () => this.applyUnits( units ) , undo: () => this.applyUnits( before ) } );
    } catch ( error ) { App.showError( error.message ); }
  },
};
