// How alerts reach a person: Web Push to their own devices, Pushover, iPB, and
// the units everything is written in. A subscription outlives a session, so
// the devices list is how a lost phone stops getting alerts.
const Notifications = {
  worker: null,
  // For each way to send: whether this server has it at all, and whether it
  // can reach this person now. See ways.js.
  offered: { push: true , pushover: false , ipb: false },
  ready: { push: false , pushover: false , ipb: false },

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
    Ways.names.forEach( ( way ) => {
      Dom.onPress( Dom.get( way + "-test" ) , () => this.test( way ) );
      Dom.onPress( Dom.get( way + "-offer-button" ) , () => this.useEverywhere( way ) );
    } );
    Dom.onSubmit( Dom.get( "pushover-form" ) , ( event ) => this.onPushover( event ) );
    Dom.onPress( Dom.get( "pushover-remove" ) , () => this.savePushover( { key: "" , token: "" } ) );
    Dom.onPress( Dom.get( "pushover-token-remove" ) , () => this.savePushover( { token: "" } ) );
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

  async test( channel ) {
    const box = Dom.get( channel + "-result" );
    try {
      const answer = await Api.post( "/api/notifications/test" , { channel } );
      const lines = answer.outcomes.map( ( outcome ) => I18n.get( outcome.ok ? "notifications.test_ok" : "notifications.test_failed" )
        .replace( "{channel}" , I18n.get( "ways." + outcome.channel ) )
        .replace( "{reason}" , () => outcome.reason || "" ) );
      Dom.swap( box , ...( lines.length > 0 ? lines : [ I18n.get( "notifications.test_none_" + channel ) ] ).map( ( line ) => Dom.el( "li" , { text: line } ) ) );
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
    Dom.text( Dom.get( "push-status" ) , I18n.get( this.statusKey( subscribed ) ) );
    Dom.show( Dom.get( "notify-enable" ) , this.supported() && Notification.permission !== "denied" && !subscribed );
    Dom.show( Dom.get( "notify-disable" ) , subscribed );

    this.offered = { push: true , pushover: mine.pushover_on , ipb: mine.ipb_ready };
    this.ready = { push: mine.devices.length > 0 , pushover: mine.pushover_ready , ipb: mine.ipb_ready && mine.ipb_key_set };
    Ways.names.forEach( ( way ) => {
      const badge = Dom.get( way + "-badge" );
      // For the device card it is this device that counts, not another one.
      const on = way === "push" ? subscribed : this.ready[ way ];
      badge.classList.toggle( "text-bg-success" , on );
      badge.classList.toggle( "text-bg-secondary" , !on );
      Dom.text( badge , I18n.get( on ? "notifications.badge_on" : "notifications.badge_off" ) );
      Dom.show( Dom.get( way + "-test" ) , this.ready[ way ] );
      if ( !this.ready[ way ] ) Dom.show( Dom.get( way + "-result" ) , false );
    } );

    const needsToken = !mine.pushover_server_token && !mine.pushover_token_set;
    Dom.show( Dom.get( "pushover-form" ) , mine.pushover_on );
    Dom.show( Dom.get( "pushover-remove" ) , mine.pushover_key_set || mine.pushover_token_set );
    Dom.show( Dom.get( "pushover-token-remove" ) , mine.pushover_token_set );
    if ( needsToken ) Dom.get( "pushover-own" ).open = true;
    Dom.text( Dom.get( "pushover-status" ) , I18n.get( "notifications.pushover_" + ( !mine.pushover_on ? "unavailable"
      : mine.pushover_ready ? ( mine.pushover_token_set ? "on_own" : "on" )
      : needsToken ? "need_token" : "off" ) ) );
    // The owner can fix what is missing further down this screen.
    Dom.show( Dom.get( "pushover-server-link" ) , ServerNotifications.owner && mine.pushover_on && needsToken );
    Dom.show( Dom.get( "ipb-server-link" ) , ServerNotifications.owner && !mine.ipb_ready );
    Dom.show( Dom.get( "ipb-form" ) , mine.ipb_ready );
    Dom.show( Dom.get( "ipb-remove" ) , mine.ipb_key_set );
    Dom.text( Dom.get( "ipb-status" ) , I18n.get( !mine.ipb_ready ? "notifications.ipb_unavailable" : mine.ipb_key_set ? "notifications.ipb_on" : "notifications.ipb_off" ) );
    this.renderDevices( mine.devices );
    this.paintOffers();
    // A form left open to come here and set one of them up.
    [ "zone" , "maps" ].forEach( ( prefix ) => Ways.paint( prefix ) );
  },

  // Zones made before a way was set up do not use it, which is easy to miss.
  paintOffers() {
    Ways.names.forEach( ( way ) => {
      const zones = Zones.rows.filter( ( zone ) => !zone[ way ] ).length;
      const maps = Maps.rows.filter( ( row ) => !row[ way ] ).length;
      Dom.show( Dom.get( way + "-offer" ) , this.ready[ way ] && zones + maps > 0 );
      Dom.text( Dom.get( way + "-offer-text" ) , I18n.get( "notifications.offer" ).replace( "{zones}" , String( zones ) ).replace( "{maps}" , String( maps ) ) );
    } );
  },

  async useEverywhere( channel ) {
    let changed = null;
    const send = async ( body ) => {
      const answer = await Api.post( "/api/notifications/use-everywhere" , Object.assign( { channel } , body ) );
      await Zones.refresh();
      return answer;
    };
    try {
      await Undo.run( {
        label: I18n.get( "undo.use_everywhere" ) , toast: true,
        do: async () => { changed = await send( Object.assign( { on: true } , changed ) ); },
        undo: () => send( { on: false , zone_ids: changed.zone_ids , map_ids: changed.map_ids } ),
      } );
    } catch ( error ) { App.showError( error.message ); }
  },

  async onPushover( event ) {
    event.preventDefault();
    const body = {};
    [ "key" , "token" ].forEach( ( field ) => {
      const value = Dom.get( "pushover-" + field ).value.trim();
      if ( value !== "" ) body[ field ] = value;
    } );
    if ( Object.keys( body ).length === 0 ) {
      Dom.get( "pushover-key" ).focus();
      return;
    }
    await this.savePushover( body );
  },

  // Not undoable, like the iPB key below.
  async savePushover( body ) {
    try {
      const answer = await Api.post( "/api/notifications/pushover" , body );
      [ "pushover-key" , "pushover-token" ].forEach( ( id ) => { Dom.get( id ).value = ""; } );
      await this.refresh();
      // An earlier refusal would read as if this one had failed too.
      Dom.show( Dom.get( "error-banner" ) , false );
      const setting = Boolean( body.key || body.token );
      Dom.toast( I18n.get( setting && !answer.checked ? "notifications.pushover_unchecked" : "ui.saved" ) , "ok" );
    } catch ( error ) { App.showError( error.message ); }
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
