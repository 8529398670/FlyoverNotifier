// The service worker: shows alerts and opens the map when one is tapped. It
// caches nothing, so a new build is never hidden behind an old one.
//
// iOS 18.4 and later show a push by themselves from its JSON. Older iOS and
// other browsers need this to show anything at all. iOS takes away the
// permission of a web app that receives a push and shows nothing, so the push
// handler always ends in a notification.
self.addEventListener( "install" , () => self.skipWaiting() );
self.addEventListener( "activate" , ( event ) => event.waitUntil( self.clients.claim() ) );

self.addEventListener( "push" , ( event ) => {
  // A declarative push already carries a notification the browser will show.
  if ( event.notification ) return;

  let message = {};
  try {
    message = event.data ? event.data.json() : {};
  } catch ( error ) {
    message = {};
  }
  const notification = message.notification || {};
  event.waitUntil( self.registration.showNotification( notification.title || "Flyover" , {
    body: notification.body || "",
    tag: notification.tag || undefined,
    icon: "/apple-touch-icon.png",
    data: { navigate: notification.navigate || "/map" },
  } ) );
} );

self.addEventListener( "notificationclick" , ( event ) => {
  event.notification.close();
  const target = ( event.notification.data && event.notification.data.navigate ) || "/map";
  event.waitUntil( ( async () => {
    const open = await self.clients.matchAll( { type: "window" , includeUncontrolled: true } );
    for ( const client of open ) {
      if ( "focus" in client ) {
        await client.navigate( target );
        return client.focus();
      }
    }
    return self.clients.openWindow( target );
  } )() );
} );
