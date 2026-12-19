# FlyoverNotifier

A warning before an aircraft flies over, or close enough to hear. Watch a
circle, a drawn shape, or wherever your phone is. Everyone has their own zones,
and nobody else can see them.

**This is a convenience, not a safety system.** See [Limits](#limits).

## Run it

```bash
scripts/run.sh
```

```bash
scripts/login.sh
```

The second command, in another terminal, prints the owner's login link. Over
plain http on your own machine, first set `server.secure_cookies: false` in
`config/config.yaml`.

The owner signs in to the server itself, not to a place with zones:

1. **Aircraft sources**: add keys.
2. **Notifications**: add a Pushover app token or your iPB server, if you use
   them. Every instance uses these.
3. **Instances**: open the instance, then **Users**: make an account for
   yourself and for each person, and send them their login links.

For a real deployment use `docker/run.sh`, with `server.public_url` set to a
public **https** address. Browsers allow push notifications and location only
over https.

## Zones

The **Maps & zones** screen has a card for each saved map, with its zones in it,
then one for the zones in no map. **Show on map** goes to a zone. The Map screen
lists only the zones of the map that is open.

**Add a zone**, on either screen, asks three things:

1. **Where**: use your location, find an address or tap the map, then set the
   size. You can draw a shape instead, or have the zone go where you go.
2. **What to tell you about**, and how far ahead.
3. **A name, how to notify you, and when.** The height limit, ground height, quiet
   hours and which map it belongs to are under **More options**.

**Change** on a zone shows all three at once.

| Setting | Meaning |
|---|---|
| Anything I could hear | Probably loud enough to hear at the zone's nearest edge, judged by kind of aircraft and distance |
| Only directly overhead | The predicted path crosses the zone |
| Only military | Like the first, for military aircraft only |
| Warn me | 1 to 10 minutes ahead, when it can be seen coming that early |

**When to alert** is each zone's own choice:

| Choice | Meaning |
|---|---|
| Same as its map | Only for a zone in a saved map, and what it starts with: see [When a map alerts](#when-a-map-alerts) |
| Any time (24/7) | Always, even when its map is off |
| At set times | Only aircraft that reach it in those times, on the days you tick. Up to 10, and one can run past midnight |
| Only for a while | For the next minutes or hours you type, up to 24 hours, starting when you save. Then it is off until you press **Go** on the zone |

While a zone is started this way it alerts in quiet hours too. **Stop** ends it
early. Over the API: `POST /api/zones/{zone_id}/watch` with `minutes`, 0 to stop.

A zone that goes where you go (**Go where I go instead**) follows a phone while
the page is open and **Follow my location** is on. Every other zone is watched
with the page closed. The position is kept in memory only, and forgotten after 10
minutes. An API key can send it too: `POST /api/location`.

Every device that is allowed to use its location gets a zone of its own, named
after the device and listed under **Maps & zones**. It goes around that device only.

- The device is recognized by an id its browser keeps, so it keeps its one zone.
  Clearing the site's data makes it a new device, and so does another browser or
  the Home Screen app on the same phone.
- It waits for a position until **Follow my location** is on there.
- Deleting it stops the device following. Pressing **Follow my location** there
  makes a new one.
- If the browser would ask for the location again after a reload, following
  pauses until you press the button.

The map you choose is kept with your account, so every device signed in to it
shows the same zones. Choosing another on one device moves the others to it.
Accounts in different instances are separate, even with the same name.

## The map

Aircraft show wherever the map is scrolled, with or without a zone there. A
place nobody is looking at yet takes a few seconds to fill in. Zoomed out past
about 1,000 miles across, only aircraft around the middle of the map are found,
and the line below it says so.

- Each aircraft is drawn as what it is: airliner, small propeller plane,
  helicopter, fighter, tanker and so on, 30 in all. **What the icons mean**,
  under the map, lists them. Green is military, red is on its way to a zone and
  blue is Air Force One. One that reports neither its type nor its class is a
  plain arrowhead.
- Click an aircraft for what is known about it, and links to its live track,
  flight details and photos. A link opens in a new tab. Cmd-click, or Ctrl-click
  on Windows and Linux, opens that tab behind the map: browsers leave that
  choice to you, not to the page.
- It also says where the flight is from and to, when it left, about when it
  lands, and the time to impact for each of your zones it is on its way to.
  Times are in your own time zone. Only airline flights have a published route,
  and one that does not match where the aircraft is gets left out. The takeoff
  comes from OpenSky while at least half of its day's credits are left, and is
  otherwise worked out from the distance flown ("about"). The landing is always
  an estimate, not the airline's schedule.
- While an aircraft is open, a teal line behind it shows where it has been on
  this flight. It comes from OpenSky, under the same limit as the takeoff, and
  from the positions this server has heard. Without OpenSky's part it starts
  where the server first heard the aircraft.
- Each moving aircraft has a line for where it is expected to go in the next 4
  minutes. A thick red line is due an alert. A dashed purple one crosses a zone or
  comes near you but is not due an alert, or not yet: it turns red once it is.
  **Show every path**, in the **⋯** menu, switches between every line and only
  those two.
- A dot marks each place a line crosses a zone's edge: filled going in, hollow
  coming out. Every crossing is marked, even one that would not alert, such as
  an aircraft above the zone's height limit.
- A blue ring marks where an aircraft comes nearest to you, within 5 km.

### Finding a place

Type a country, city or address in the box above the map. Places you searched
for before show at once, marked with a clock, and nothing is asked again for
them. After 3 letters, suggestions follow. Pick one to go there, or press Enter
for a full search. From there, **Save as a map**, in the **⋯** menu, starts a map
of it, with the name filled in. A chosen map that does not cover the place is let go, so a new
zone does not end up in it.

**Address search** is where each person picks who finds places for them:

| Service | Key | While typing | Map |
|---|---|---|---|
| [Photon](https://photon.komoot.io), used at first | None | Yes | OpenStreetMap |
| [Geoapify](https://www.geoapify.com) | Free | Yes. Not tested | OpenStreetMap |
| [Nominatim](https://nominatim.org) | None | No, Enter only: its rules | OpenStreetMap |
| [Google](https://developers.google.com/maps) | With billing | Yes. Not tested with a real key | Google's |

- Keys work at the same three levels as for aircraft sources, below: your own,
  your instance's (both on **Address search**), then the server's (under
  **Aircraft sources**, for the owner).
- Google's results may only be shown on Google's map, so choosing it changes
  your map too. Its key needs the Places API (New), Geocoding API and Map Tiles
  API.
- Each Google key is held to 300 searches, 300 suggestions and 3,000 map pieces
  a day, and each Geoapify key to 2,500 searches, to stay within what is free.
  They start again at midnight UTC.
- Up to 200 past searches are kept per person, and only they can see them.
  Google's are deleted after 30 days. **Clear past searches** deletes them all.
- The full screen button makes the map fill the screen. Press it again, or
  Escape, to go back. An iPhone lets it fill only the page.

### Saved maps

**Save as a map** keeps the place and zoom under a name, with zones and
notifications of its own. Pick one from the list above the map, or **All my
zones** for everything. **Maps & zones** lists every map, empty ones too, where
you can open, edit, share or delete it, add a zone to it, or press **Go**.
**New map** there saves the place the map is showing.

- Zones added while a map is open go in it. A zone can be moved to another
  map from its own form.
- A map's notifications apply to its zones: which ways to notify you,
  how urgently, and quiet hours. A zone can keep its own instead.
- Its zones alert whether or not the map is open, when the map says: see below.
- Deleting a map deletes its zones too. Undo brings both back, for 10 minutes.
- Each map has its own address, which the address bar shows while it is open.

### When a map alerts

**When to alert**, in a map's form, applies to every zone in it that does not
have a choice of its own:

| Choice | Meaning |
|---|---|
| Any time | Always watched |
| At set times | Only aircraft that reach a zone in those times, on the days you tick. Up to 10, and one can run past midnight |
| Only when I press Go | Off until you start it |

For the last two, **Go** over the map watches it for as long as you choose, from
15 minutes to 24 hours, starting now, and then it goes back to its settings. The
server does the watching, so you can press Go, close the page and drive. Go also
overrides the map's and its zones' quiet hours. A zone that goes where you go
still needs the page open, to know where you are.

Outside those times the map's zones send nothing, but keep learning for the
Analysis screen. Switching a zone off stops that too.

Over the API: `POST /api/maps/{map_id}/watch` with `minutes`, 0 to stop.

### Sharing a map

**Share**, in an open map's **⋯** menu, gives a link to it. Until then, only you can open the
address.

- Anyone signed in on this server who has the link can open it, in any instance.
  They see the map's name and its zones with their settings, which can show
  where you live. They do not see whose it is, your notifications, or where you
  are.
- They see it as it is now. **Import** makes a copy of their own that alerts
  them, and later changes to either one do not reach the other.
- **Stop sharing** closes the link at once. Copies already made stay.

## Alerts

Set these up under **Notifications**, each with its own **Send a test**, then
choose in each zone or map which ones it uses:

- **My devices**: turned on from each device. On an iPhone or iPad, add the site
  to the Home Screen first.
- **Pushover**: each person adds their user key. Alerts are sent with the
  server's app token, which the owner sets under **For every instance** on the
  same screen, or with the person's own if they add one. If their own stops working, the server's is
  not used in its place.
- **iPB**: the owner sets its address and app token under **For every
  instance**, and each person adds their own iPB user key. The address has to be one this
  server can reach.

A zone made before one of these was set up does not use it. **Use for all of
them**, beside it under Notifications, switches it on everywhere.

Each zone or map also has an urgency for Pushover and iPB:

| Urgency | Pushover priority | What it does |
|---|---|---|
| Quiet | -1 | Shows up without a sound |
| Normal | 0 | Like any other notification |
| High, used at first | 1 | Gets through quiet hours set in Pushover |
| Emergency | 2 | Repeats every 30 seconds until acknowledged, or the aircraft has passed |

Each one can also have its own Pushover sound, with **Try it** beside it to hear
it. The list is Pushover's own sounds and any uploaded at pushover.net by the
account the app token belongs to. Left alone, it is the sound chosen in the
Pushover app. Quiet alerts have none.

`flyover.pushover_url` in `config/config.yaml` is where Pushover messages go.
Empty switches Pushover off.

An aircraft alerts once per zone, and again only after 15 minutes away.

### Replaying an alert

**Replay**, beside each alert under **Past alerts**, plays the flight on a map:
the path predicted when you were alerted (dashed red), where it really flew
(teal), and how near it came, and when.

- Each alert's flight is recorded from up to 5 minutes before it, as far as the
  aircraft was already being heard, to 2 minutes after the expected pass.
- A zone that goes where you go is left out of the replay, because where you
  were is never saved. The flight still shows.
- Alerts from before this was recorded have **Show path** instead: a straight,
  approximate line, worked out from the direction it came from and, when the
  zone has it, what **Analysis** learned. Some have too little for that.
- A replay is deleted with its alert, after `flyover.history_days`.

## Analysis

The **Analysis** screen shows what usually flies near each zone: the busy hours
and days, the most seen types, callsigns and aircraft, which way they fly, and
**Expected next**, the flights that keep coming at about the same time.

- Every aircraft that comes within 10 miles of a zone's edge is kept, not only
  those you were alerted about. **How close** picks which of them count.
- It learns all the time a zone is on, also when its map is not alerting. Rates
  are for the time watched, so hours it was off do not count as quiet.
- Outside alert times it asks only the main sources, and alerts go first. With
  only reserve sources ticked, it learns only while the map alerts.
- A flight is expected once it has come at about the same time on 3 days. Its
  chance comes from how often it did, with recent weeks and the same weekday
  counting for more, so it adapts when a schedule changes.
- Resizing a circle keeps what it learned. Moving a zone, or changing a drawn
  one, starts over; putting it back finds it again.
- A zone that goes where you go is left out: nothing about where you have been
  is kept.
- `flyover.traffic_days` is how long it is kept, 90 days at first.

Over the API: `GET /api/zones/{zone_id}/analysis`.

## Where aircraft come from

| Source | Key | Use |
|---|---|---|
| [adsb.fi](https://adsb.fi) | None | Main |
| [FlyItalyADSB](https://flyitalyadsb.com) | Free | Main, once a key is added |
| [airplanes.live](https://airplanes.live) | For people who feed it | Main, once a key is added. Not tested |
| [adsb.lol](https://adsb.lol) | Optional, free on request | Reserve: 500 requests a day, 1,000 with a key |
| [OpenSky Network](https://opensky-network.org) | Optional, free account | Reserve: 400 credits a day, 4,000 with a key. No aircraft types or military flag |
| [AvioADSB](https://avioadsb.org) | Optional, for people who feed it | Reserve: 100 requests a day, 10,000 a month with a key. Places up to 100 NM |
| [ADS-B Exchange](https://www.adsbexchange.com) | Paid, RapidAPI | Reserve: 10,000 requests a month. Not tested |

An OpenSky key is the client id and secret from its account page, entered as
`id:secret`.

**Aircraft sources** is also a screen of your own, where you tick the ones you
want, as many as you like. The newest position of each aircraft is used. With
**Use shared positions** on, as it is at first, you also see what other sources
found for someone else on the server. With it off, your map and your alerts use
only the sources you ticked. A reserve source on its own updates about every 30
seconds, and can run out of its day's requests within hours.

Keys can be set at three levels, and the nearest one is used:

1. **Your own**, under **Aircraft sources**. Used only for your zones.
2. **Your instance's**, set there by its admin for everyone in it.
3. **The server's**, set by the owner under **Aircraft sources**.

Each key has its own daily limit and its own errors. A key that fails is shown
as failing; the next level is used only once it is removed. Positions are shared
between everyone on the server who has not turned that off, whichever key they
came from. The owner switching a source off stops it for every key.

Reserve sources are asked only when no main source has answered for 30 seconds.
These services are for personal, non-commercial use and ask for credit, which
the map shows. Map data is from
[OpenStreetMap](https://www.openstreetmap.org/copyright).

What leaves the server: the middle of each area, rounded to about 5 km, goes to
the sources: around your zones, around you while your location is followed, and
of the part of the map you are looking at. A zone's middle, rounded to about 1 km, goes to Open-Meteo for the
ground height (`flyover.elevation_url`, empty to switch it off).
What is typed in the map's search box goes to the service each person chose,
from this server, while they type if it suggests places. Each has a setting,
empty to switch it off: `flyover.photon_url`, `geoapify_url`, `places_url`
(Nominatim), and `google_geocode_url` with `google_tiles_url`.
Opening an aircraft asks
OpenSky for its track by its address, and GitHub for its
airline's list of routes and the airports on it, from the
[Virtual Radar Server standing data](https://github.com/vradarserver/standing-data)
(`flyover.routes_url`, empty to switch it off). The map's
tiles are loaded by the browser from OpenStreetMap. Google's are fetched by this
server, so Google sees which part of the map is asked for but not by whom.

## Limits

- It is a prediction from the aircraft's last report. A turn, or a late report,
  means a missed or a false alert.
- Aircraft that send no position cannot be seen. That includes some military
  flights.
- Loudness is an estimate. Wind, terrain and buildings are not known.

## More

- `TODO.md`: what is next.
- `config/api.md` and `config/mcp.md`: every API route and MCP tool.
- `config/config.example.yaml`: every setting.
