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

The **Alerts** page lists every zone and plane alert you have, on any screen
size, with a filter for each kind and for a word in the name. **Alert settings**
on a zone opens its settings in the list, and **Show on map** goes to it.
**History** is the page's other tab.

On a computer the **Map** screen has the same settings in the bar above the map:
which zone, whether it is on, and a menu for each group. What you change is drawn
on the map at once and saves itself a moment later, with **Undo** beside it. A
saved zone moves only after **Place**, **Move on map**, so a click on the map
never moves one by accident.

On a phone, or in a window narrower than 992 pixels, the Map screen shows the
aircraft with all your zones drawn on it, and **Change** on a zone shows its
settings beside the map, with where it is.

**Add a zone** starts a new one, which is kept once you press **Save zone**. On a
phone it asks in three steps:

1. **Where**: use your location, find an address or tap the map, then set the
   size. You can draw a shape instead, or have the zone go where you go.
2. **What to tell you about**, and how far ahead.
3. **A name, how to notify you, when, quiet hours and limits.**

| Setting | Meaning |
|---|---|
| Anything I could hear | Probably loud enough to hear at the zone's nearest edge, judged by kind of aircraft and distance |
| Only directly overhead | The predicted path crosses the zone |
| Only military | Like the first, for military aircraft only |
| How much to count as hearable | The quietest aircraft that counts, as a loudness from 20 to 90 dB. Any number works, such as 47.5, and a lower one counts more aircraft |
| Warn me | 0.5 to 20 minutes ahead, when it can be seen coming that early. Any number works, such as 3.5, and long warnings are less certain |

Over the API these are `heard_above_db` and `lead_minutes`. The older
`sensitivity`, 1 to 5, still works and stands for 60, 54, 48, 42 and 36 dB; when
both are sent, `heard_above_db` is used.

Two switches under the hearing level make exceptions to it. A height limit still
leaves out whatever is above it.

| Switch | Meaning |
|---|---|
| Always include military aircraft that cross the zone | On for every zone until you switch it off. One whose path crosses the zone counts however high or quiet it is. Over the API: `military_overhead` |
| Ignore height when judging loudness | Off at first. Loudness goes only by how far to the side an aircraft passes, so everything that crosses the zone counts, and much that passes near it. Over the API: `ignore_height` |

**Only these aircraft** (**Aircraft** in the bar) narrows a zone to the aircraft
you choose. One that matches any one entry of any field is enough, so
**Military aircraft** with the class **Helicopter** alerts about both. Leave every
field empty for all aircraft, which is how a zone starts.

| Field | Over the API, in `filter` |
|---|---|
| Military aircraft | `military` |
| Class of aircraft | `classes`, such as `helicopter`. `GET /api/zones` lists them all |
| Aircraft type | `types`, such as `C17` or `B74*` |
| Callsign | `callsigns`, such as `JIA*` for an airline |
| Registration or address | `registrations`, such as `N*PD` |

**Medical aircraft**, in the same place, is on until you switch it off. With it off
the zone sends nothing about air ambulances, hospital aircraft and organ flights,
even ones that match a field above. Over the API, off is `skip_medical: true` in `filter`.
Aircraft do not say that they are medical, so they are recognized by their
registered owner, their callsign, or a short list of known registrations in
`server/adsb/medical.go`. One registered to a trust, a bank or a leasing company
can still alert. **Assume helicopters with a hidden owner are medical**, which
appears while medical aircraft are off, leaves out every civilian helicopter
registered that way, private ones too. Over the API it is
`skip_hidden_owner: true` beside `skip_medical`. Military aircraft are never counted as medical, and plane alerts do
not have this switch.

The rest of the zone's settings still apply: an aircraft that matches also has to
be heard there, or cross it. For military aircraft and others, choose **Anything I
could hear** or **Only directly overhead**, because **Only military** leaves out
the others. A change over the API that leaves out `filter` keeps it, and an empty
one (`{}`) removes it.

**Wait for turning aircraft to straighten out** is on for every zone until you
switch it off. An aircraft in a turn points at many places
it never goes to, so it only counts when it would pass whether the turn ended now
or went on for up to another 90 seconds. Far away that means waiting until it flies
straight. Close in, every way leads past the zone, so it alerts at once. Off, a
turn is assumed to go on for a minute and then straighten. Over the API this is
`steady_only`. While it is on, two numbers tune it:

| Setting | Meaning |
|---|---|
| How long a turn might go on | 5 to 180 seconds, usually 90. Lower alerts earlier, with more false alarms. Over the API: `steady_turn_seconds` |
| Alert anyway when it is this close | 0 to 300 seconds. An aircraft that looks to be this far away or less alerts while still turning. 0, the usual, always waits. Over the API: `steady_anyway_seconds` |

**When to alert** is each zone's own choice:

| Choice | Meaning |
|---|---|
| Any time (24/7) | Always |
| At set times | Only aircraft that reach it in those times, on the days you tick. Up to 10, and one can run past midnight |
| Only for a while | For the next minutes or hours you type, up to 24 hours. It starts when you press **Start**, or on a phone when you save. Then it is off until you start it again |
| When I'm there | Only while you are at the zone: see below |

While a zone is started this way it alerts in quiet hours too. **Stop** ends it
early. The server does the watching, so you can close the page. Over the API:
`POST /api/zones/{zone_id}/watch` with `minutes`, 0 to stop.

**Turn on for** and **Turn off for**, on each zone's row or in the bar's **On**
or **Off** menu, switch it for the days,
hours and minutes typed beside them, up to 365 days. Then it goes back to what it
would have been: a zone that is on until five and is turned off for half an hour
comes back on, and still goes off at five. Turned on this way, a zone with set
times, or only for a while, alerts about everything, in quiet hours too. **Turn
on** and **Turn off** are for good. Over the API: `POST
/api/zones/{zone_id}/switch` with `enabled` and `minutes`.

**When I'm there** turns a zone on when you get to it. It is for circles and
drawn shapes. The phone only has to show the server that you are there: from
then on the server watches, and the page can be closed.

| Setting | Meaning |
|---|---|
| Turn on when | **I cross into the zone**, or **I arrive near the center** and stay there. Over the API: `there_on`, `enter` or `arrive` |
| How near | For arriving: 200 feet from the center unless you change it, 10 to 5000 meters. `there_distance_m` |
| Stay for | For arriving: 10 seconds unless you change it, 0 to 600. `there_seconds` |
| Meanwhile, the zone that goes where I go | **Pauses**, or **Stays on too**. Only the zone of the phone that arrived pauses, and one that goes around any device. `there_keep_gps` |

- Opening the page when you are already there counts as arriving. It checks where
  you are while it is in front, even with **Follow my location** off. The check
  moves no zone, and the position is not kept.
- If the browser would ask for your location first, a **Check my location**
  button shows over the map instead.
- Arriving at another such zone switches to it. Where two overlap, the one you
  reached last is on.
- It turns off once a position shows you at least 50 meters outside. If the page
  was closed when you left, that is the next time you open it somewhere else, or
  press **I've left** on the zone's row under Alerts, or in the **On** menu over
  the map.
- Quiet hours apply. That you are there is saved with the zone, and where you
  are is not.
- A phone's own automation can do the same with an API key: `POST /api/location`
  with `check_only`, and `POST /api/zones/{zone_id}/leave`.

Outside its alert times a zone sends nothing, but keeps learning for the
Analysis screen. Switching it off stops that too.

A zone that goes where you go (**Go where I go instead**) follows a phone while
the page is open and **Follow my location** is on. Every other zone is watched
with the page closed. The position is kept in memory only, and forgotten after 10
minutes. An API key can send it too: `POST /api/location`.

Every device that is allowed to use its location gets a zone of its own, named
after the device and listed with your other zones. It goes around that device only.

- The device is recognized by an id its browser keeps, so it keeps its one zone.
  Clearing the site's data makes it a new device, and so does another browser or
  the Home Screen app on the same phone.
- It waits for a position until **Follow my location** is on there.
- Deleting it stops the device following. Pressing **Follow my location** there
  makes a new one.
- If the browser would ask for the location again after a reload, following
  pauses until you press the button.

Every device signed in to your account shows the same zones.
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
- Click an aircraft for what is known about it, and links to its live track
  at adsb.fi and at ADS-B Exchange, its page at FlightAware and photos. A link
  opens in a new tab. Cmd-click, or Ctrl-click on Windows and Linux, opens that
  tab behind the map: browsers leave that choice to you, not to the page.
- It also says where the flight is from and to, when it left, about when it
  lands, and the time to impact for each of your zones it is on its way to.
  Times are in your own time zone. Only airline flights have a published route,
  and one that does not match where the aircraft is gets left out. The takeoff
  comes from OpenSky, or from adsb.lol when OpenSky does not know it, each while
  at least half of its requests for the day are left, and is otherwise worked out from the distance flown ("about"). The landing is always
  an estimate, not the airline's schedule.
- A takeoff nobody received cannot be known: the plane was too low for any
  receiver nearby, or is military and does not say where it is. It then says when
  and near which town it was first heard.
- On a phone the details are a card at the bottom of the map. The arrow shows
  more, and the X or a tap on the map closes it.
- While an aircraft is open, a teal line behind it shows where it has been on
  this flight. It comes from OpenSky or adsb.lol, as the takeoff does, and
  from the positions this server has heard. Without their part it starts
  where the server first heard the aircraft.
- Each moving aircraft has a line for where it is expected to go in the next 4
  minutes. A thick red line is due an alert. A dashed purple one crosses a zone or
  comes near you but is not due an alert, or not yet: it turns red once it is.
  **Show every path**, under the map, switches between every line and only
  those two.
- The orange area around each zone is where an aircraft counts as hearable from
  it. It depends on the kind of aircraft and its height, so it is for the
  aircraft you clicked, or else for an airliner at 5,000 ft, or at the zone's
  height limit if that is lower; the line under the map says which. It follows
  along while you change a zone. **Show where planes are hearable** switches it
  off. Zones that alert only for aircraft directly overhead have none, and
  neither do zones that are off or waiting to be started, which are outlined in
  gray. With the toolbar, one that is off shows its area while you move it or
  have one of its menus open.
- An aircraft that crosses a zone without being due an alert says why in its
  details and on its dots: too quiet, with the estimate and what the zone needs,
  too high, not military, not one of the zone's aircraft, outside the alert times, still turning, or not yet
  within the warning time. While the page stays open, its details keep saying so
  for 15 minutes after it has passed.
- A dot marks each place a line crosses a zone's edge: filled going in, hollow
  coming out. Every crossing is marked, even one that would not alert, such as
  an aircraft above the zone's height limit.
- A blue ring marks where an aircraft comes nearest to you, within 5 km.

### Several maps, and sharing one

The menu at the top of the Map screen picks a map. **Everything** has all your
zones and is always there. **New map** makes one of your own, at the place you
are looking at. A map only picks what to show: the zones and plane alerts belong
to your account, can be on any number of maps, and alert the same whatever map
they are on. Deleting a map deletes none of them.

**Edit map** has its name, a tick for each zone and plane alert, where it opens,
who can open it and its link. A zone you add while a map is open goes on that
map. An aircraft that a plane alert on the map is for has an orange ring,
wherever it is, and the alert's airport is marked. On the **Alerts** page each
zone and plane alert names the maps it is on, with a menu to change them, and
the list can be narrowed to one map.

A map can be opened by you alone, which is how each one starts, by people signed
in on this server, or by anyone with its link. Others can only look:

- They see the map's name, its zones with their names and places, the aircraft
  around, and which ones have a ring. They see your zones as if all were on.
- They are never sent whose map it is, your alert settings, whether a zone is
  on, what a plane alert looks for, or a zone that goes where you go.
- The server looks where the map opens, however far a visitor scrolls, and once
  for all of them together. It uses your aircraft sources.
- Someone signed in can copy the map. They get zones of their own in the same
  places, switched off, and none of your plane alerts.

A link ends in random characters, which nobody can guess. You can choose your
own ending, which people can. The old link stops working as soon as the ending
is changed, and the map as soon as it is made private.

### Finding a place

Type a country, city or address in the box above the map. Places you searched
for before show at once, marked with a clock, and nothing is asked again for
them. After 3 letters, suggestions follow. Pick one to go there, or press Enter
for a full search, which finds more street addresses. Places near the middle of
the map come first when it is zoomed in, except with Google.

**Address search** is where each person picks who finds places for them:

| Service | Key | While typing | Map |
|---|---|---|---|
| [Photon](https://photon.komoot.io), used at first | None | Yes. Enter also asks Nominatim for a street address, or when Photon finds nothing | OpenStreetMap |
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
- While **Follow my location** is on, the map stays on you until you move it
  elsewhere, and a button brings it back. The **N** button switches between north
  up and the way you are going up, and its arrow always points north. The map
  turns only once you are moving, and its names stay upright. On Google's map
  they turn with it. Your choice is kept in that browser.
- The full screen button makes the map fill the screen. Press it again, or
  Escape, to go back. An iPhone lets it fill only the page.

## Alerts

Set these up under **Notifications**, each with its own **Send a test**, then
choose in each zone which ones it uses:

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

Each zone also has an urgency for Pushover and iPB:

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

Alerts stay in Pushover until you delete them. iPB removes them once the
aircraft has passed.

`flyover.pushover_url` in `config/config.yaml` is where Pushover messages go.
Empty switches Pushover off.

An aircraft alerts once per zone, and again only after 15 minutes away.

An alert is sent only once the pass is confirmed: at least three position
reports in a row, over 20 seconds or more, all have to predict it. This starts
before the warning time, so it does not shorten the warning. Two exceptions:

- Light aircraft and helicopters turn often, so they alert only when they are
  30 seconds or less from crossing the zone's edge or being heard there.
- An aircraft first heard less than 15 seconds away needs two reports.

Tapping an alert opens the map at that aircraft, with its details open. Once it
is out of range, the alert's replay opens instead.

### Alerts for chosen aircraft

**Alerts** tells you when an aircraft you choose comes near your zones,
whether or not you could hear it or it is heading there. Choose by any of these:

| Field | Examples |
| --- | --- |
| Callsign | `JIA5420`, or `JIA*` for an airline |
| Aircraft type | `C17`, `B74*`, `CRJ?` |
| Registration or address | `N123AB`, `N*PD` |
| Class of aircraft | Helicopter, fighter, refueling tanker and the others on the map |
| Only military | On its own, every military aircraft |

An aircraft has to match every field you fill in, and any one entry of a field
is enough. `*` stands for anything and `?` for one character.

**Alert me about this**, in the details of any aircraft on the map, opens the
form filled in with its callsign, airline, registration, type or class.

- It alerts within the distance you set, up to 250 miles from the edge of one
  zone or of any that is on. It does not find aircraft farther away than that.
- It alerts once for each aircraft, and again only after 15 minutes away. Those
  already there when you save it are not alerted about.
- Each has its own ways to notify you, urgency, sound, quiet hours and switch. A
  zone's alert times and quiet hours do not apply to it.
- Large distances cover more sky, which can make positions update less often.
- The alerts are listed under **Alerts → History** with the others, with **Replay**
  and **Live**.

### Alerts for an airport

Under **Where**, choose **An airport** and type its code, name or city. Then
tick what to be told about:

| Tick | You are told |
| --- | --- |
| Landing there | When an aircraft within 10 nautical miles is low, coming down and lined up with it |
| Taking off from there | When one that was first heard at the airport has climbed 700 feet |
| Coming near it | Within the distance you set |
| On their way there | When an airline flight's published route ends there, once it is within about 280 miles or is being watched for something else |

The same fields choose the aircraft. Leave them all empty for every one: at a
busy airport that can be hundreds of alerts a day.

- Each alerts once for each aircraft. One that practices landings, staying near
  the airport, is told about once.
- Landings and takeoffs are only seen where a receiver hears aircraft close to
  the ground, so small airports miss some.
- An aircraft that comes in low and then does not land still counts as landing.
- A route that was changed, or is not published, is not known to
  **On their way there**.
- Helipads cannot be chosen.

### Replaying an alert

**Replay**, beside each alert under **Alerts → History**, plays the flight on a map:
the path predicted when you were alerted (dashed red), where it really flew
(teal), and how near it came, and when.

- **Where it counts as hearable** is shaded around the zone, for the height the
  aircraft had at that moment: the lower it flies, the wider it is. While the
  aircraft is inside it, the zone counts it. A line above the map says what was
  expected when you were alerted and what the zone counts. The levels are
  estimates from the kind of aircraft, its distance and its height.
- Each alert's flight is recorded from up to 5 minutes before it, as far as the
  aircraft was already being heard, and on for as long as it is heard, up to an
  hour after the expected pass.
- A zone that goes where you go is left out of the replay, because where you
  were is never saved. The flight still shows.
- Alerts from before this was recorded have **Show path** instead: a straight,
  approximate line, worked out from the direction it came from and, when the
  zone has it, what **Analysis** learned. Some have too little for that.
- **Live** shows beside an alert, and in its replay, while the aircraft is still in
  the air on that flight. It follows the aircraft on the map wherever it goes,
  with where it is expected to go next (dashed purple). Dragging the time, or
  **Play**, goes back to the replay. It is offered for 12 hours after the alert.
  Aircraft far from your zones are looked up at adsb.fi, so not if you have that
  source switched off.
- A replay is deleted with its alert, after `flyover.history_days`.

## Asking what is up there

Two routes answer in a few lines, for a script or an agent:

| Question | API | MCP tool |
|---|---|---|
| What is over me now, and what is about to be? | `GET /api/overhead` | `overhead` |
| What just flew over? | `GET /api/passes` | `passes_list` |

Both take `zone`, a zone's name or part of one, and otherwise answer about every
zone that is on. They list what goes over the zone or can probably be heard
there; `within_m` adds anything that near. `GET /api/passes` looks back an hour
unless `minutes` says otherwise, and has every aircraft, not only those you were
alerted about. A zone that goes where you go has only those.

Each zone comes with a `status`. Unless that is `watching`, an empty list does
not mean an empty sky.

## Analysis

The **Analysis** screen shows what usually flies near each zone: the busy hours
and days, the most seen types, callsigns and aircraft, which way they fly, and
**Expected next**, the flights that keep coming at about the same time.

- Every aircraft that comes within 10 miles of a zone's edge is kept, not only
  those you were alerted about. **How close** picks which of them count.
- It learns all the time a zone is on, also at times it is not alerting. Rates
  are for the time watched, so hours it was off do not count as quiet.
- Outside alert times it asks only the main sources, and alerts go first. With
  only reserve sources ticked, it learns only while the zone alerts.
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
from this server, while they type if it suggests places, and for Photon to
Nominatim too on a full search. All but Google are also told the middle of the
map, rounded to about 10 km, unless it is zoomed far out. Each has a setting,
empty to switch it off: `flyover.photon_url`, `geoapify_url`, `places_url`
(Nominatim), and `google_geocode_url` with `google_tiles_url`.
Opening an aircraft asks
OpenSky for its track by its address, adsb.lol for its last day by the same
(`flyover.adsblol_trace_url`, empty to switch it off) when OpenSky did not see it take off, and GitHub for its
airline's list of routes and the airports on it, from the
[Virtual Radar Server standing data](https://github.com/vradarserver/standing-data)
(`flyover.routes_url`, empty to switch it off). When those do not
know, it also asks [adsbdb](https://www.adsbdb.com) for the route of its callsign
(`flyover.routes_backup_url`). For an aircraft with no published route, such as
a private plane, the origin is the airport it was seen to take off from, and the
destination the one it is coming in to land at, once it is close. An alert that
is sent asks the same, to say where its aircraft took off. An alert for
what is **On their way there** asks GitHub for the same lists, for the airlines
it sees. The airports it could have left from, and those you can choose for an
alert, are in the [OurAirports](https://ourairports.com/data/) list, read whole
once a week
(`flyover.airports_url`). Empty switches either off. The map
is drawn by the browser from [OpenFreeMap](https://openfreemap.org)'s copy of
OpenStreetMap. An alert's replay, and a browser that cannot draw that, load
finished tiles from OpenStreetMap. Google's are fetched by this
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
