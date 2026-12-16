# TODO

## Local receiver

An RTL-SDR stick ($30-40), a 1090 MHz antenna, and readsb/tar1090 (for example
the `sdr-enthusiasts/docker-adsb-ultrafeeder` container). It gives local
`aircraft.json` at about 1 Hz, with no rate limit and no filter. Feeding also
unlocks the better feeder tiers on adsb.fi, adsb.lol and airplanes.live.

- Add a source in `server/adsb/sources.go` that reads `aircraft.json` from an
  address the owner sets, every second or two.
- It covers only what the antenna can hear, so the online sources stay on for
  zones outside its range.

## Native iOS app

A web page stops when the phone locks, so "Around me" zones only follow while
the page is open. An app with background location can send the position to
`POST /api/location` with an API key; the server side is already there.

## Check once there are keys

- airplanes.live: the name of its key header is a guess (`X-Api-Key`). Since
  August 2026 its keys are reportedly only for people who feed it.
- adsb.lol, OpenSky and AvioADSB work without a key. Their keys follow the
  published documentation and have not been tried.
- ADS-B Exchange through RapidAPI: the host and path are not confirmed.

All are in `server/adsb/sources.go`.

## Tune by ear

The loudness levels in `server/flyover/hearing.go` are starting estimates.
Compare Past alerts with what was really heard, and adjust the table.
