package adsb

import (
	fmt "fmt"
	io "io"
	math "math"
	http "net/http"
	url "net/url"
	strings "strings"
	time "time"

	config "flyovernotifier/server/config"
)

// The services' names, as they are stored and shown.
const (
	SourceADSBFi        = "adsbfi"
	SourceFlyItaly      = "flyitaly"
	SourceAirplanesLive = "airplaneslive"
	SourceADSBLol       = "adsblol"
	SourceOpenSky       = "opensky"
	SourceAvioADSB      = "avioadsb"
	SourceADSBExchange  = "adsbexchange"
)

const kmPerNm = 1.852

// Source is one service.
type Source struct {
	Name string
	// Label and Website are for the credit every one of them asks for.
	Label   string
	Website string
	License string
	// Reserve sources have small quotas: they are asked only about an area
	// no other source has answered for lately.
	Reserve bool
	// NeedsKey sources are not asked without a key. OptionalKey ones are
	// asked either way, and allow more with one.
	NeedsKey    bool
	OptionalKey bool
	// KeyPair is a key made of two parts, written id:secret.
	KeyPair bool
	// Every is how often one area is asked about, Gap the least time between
	// two requests whatever the number of areas, and Daily the most requests
	// in one UTC day (0 for no limit of ours), DailyWithKey the same for a
	// source whose key is optional.
	Every        time.Duration
	Gap          time.Duration
	Daily        int
	DailyWithKey int
	// MaxRadiusNm is the largest circle it answers for, 0 for MaxRadiusNm.
	// A place that needs more is left to the other sources.
	MaxRadiusNm int

	base  func( settings config.FlyoverSection ) string
	path  func( area Area ) string
	apply func( header http.Header , base *url.URL , key string )
	// cost is how much of the day one request uses, nil for 1.
	cost func( area Area ) int
	// token exchanges a key for what apply sends, nil when the key is sent
	// as it is.
	token func( settings config.FlyoverSection ) ( address string )
	// parse reads an answer, nil for the shape most of them share (Parse).
	parse func( body io.Reader , source string , received time.Time ) ( list []*Aircraft , err error )
}

// TakesKey is whether a key can be set for it at all.
func ( source *Source ) TakesKey() ( result bool ) {
	result = source.NeedsKey || source.OptionalKey
	return
}

// DailyLimit is the most that can be used in one UTC day, 0 for no limit of
// ours.
func ( source *Source ) DailyLimit( with_key bool ) ( limit int ) {
	limit = source.Daily
	if with_key && source.DailyWithKey > 0 { limit = source.DailyWithKey }
	return
}

// plan is the areas this source is asked about to cover the wanted circles.
func ( source *Source ) plan( wanted []Area ) ( areas []Area ) {
	if source.MaxRadiusNm == 0 {
		areas = Plan( wanted )
		return
	}
	fits := []Area{}
	for _ , each := range wanted {
		if coarse( each ).RadiusNm <= source.MaxRadiusNm { fits = append( fits , each ) }
	}
	areas = planWithin( fits , source.MaxRadiusNm )
	return
}

func pointPath( area Area ) ( path string ) {
	path = fmt.Sprintf( "/point/%.4f/%.4f/%d" , area.Lat , area.Lon , area.RadiusNm )
	return
}

func distPath( area Area ) ( path string ) {
	path = fmt.Sprintf( "/lat/%.4f/lon/%.4f/dist/%d" , area.Lat , area.Lon , area.RadiusNm )
	return
}

// Sources is every service, in the order they are shown. The limits are what
// each one answered or documented in December 2026:
//
//   - adsb.fi: 1 request a second, 250 NM, no key, personal use.
//   - FlyItalyADSB: 30 a minute and 300,000 a month on a free key. Its
//     distances are kilometres.
//   - airplanes.live: needs a key; 8,640 a day.
//   - adsb.lol: 500 a day without a key, 1,000 with the free one it gives on
//     request. Its X-RateLimit headers say when a key allows less.
//   - OpenSky: 400 credits a day without a key, 4,000 with a free account; a
//     request costs 1 to 4 by the size of its box. It gives no aircraft type
//     and no military flag.
//   - AvioADSB: 100 a day, one every 10 seconds and 100 NM without a key;
//     10,000 a month with the key of someone who feeds it.
//   - ADS-B Exchange: 10,000 a month through RapidAPI.
var Sources = []*Source{
	{
		Name: SourceADSBFi , Label: "adsb.fi" , Website: "https://adsb.fi" , License: "Personal, non-commercial use",
		Every: 10 * time.Second , Gap: 2 * time.Second,
		base: func( settings config.FlyoverSection ) string { return settings.ADSBFiURL },
		path: distPath,
	},
	{
		Name: SourceFlyItaly , Label: "FlyItalyADSB" , Website: "https://flyitalyadsb.com" , License: "CC BY-SA 4.0",
		NeedsKey: true , Every: 15 * time.Second , Gap: 10 * time.Second,
		base: func( settings config.FlyoverSection ) string { return settings.FlyItalyURL },
		path: func( area Area ) string {
			area.RadiusNm = int( math.Min( math.Ceil( float64( area.RadiusNm ) * kmPerNm ) , 500 ) )
			return distPath( area )
		},
		apply: func( header http.Header , _ *url.URL , key string ) { header.Set( "X-Api-Key" , key ) },
	},
	{
		Name: SourceAirplanesLive , Label: "airplanes.live" , Website: "https://airplanes.live" , License: "Non-commercial use",
		NeedsKey: true , Every: 15 * time.Second , Gap: 11 * time.Second,
		base: func( settings config.FlyoverSection ) string { return settings.AirplanesLiveURL },
		path: pointPath,
		// The header name is not confirmed: their API pages refuse automated
		// readers. Checked the first time someone has a key.
		apply: func( header http.Header , _ *url.URL , key string ) { header.Set( "X-Api-Key" , key ) },
	},
	{
		Name: SourceADSBLol , Label: "adsb.lol" , Website: "https://adsb.lol" , License: "ODbL 1.0",
		Reserve: true , OptionalKey: true , Every: 15 * time.Second , Gap: 15 * time.Second , Daily: 480 , DailyWithKey: 960,
		base: func( settings config.FlyoverSection ) string { return settings.ADSBLolURL },
		path: pointPath,
		apply: func( header http.Header , _ *url.URL , key string ) { header.Set( "X-Api-Key" , key ) },
	},
	{
		Name: SourceOpenSky , Label: "OpenSky Network" , Website: "https://opensky-network.org" , License: "Non-commercial use",
		Reserve: true , OptionalKey: true , KeyPair: true , Every: 15 * time.Second , Gap: 15 * time.Second , Daily: 380 , DailyWithKey: 3800,
		base: func( settings config.FlyoverSection ) string { return settings.OpenSkyURL },
		path: openSkyPath,
		apply: func( header http.Header , _ *url.URL , key string ) { header.Set( "Authorization" , "Bearer " + key ) },
		cost: openSkyCost,
		token: func( settings config.FlyoverSection ) string { return settings.OpenSkyTokenURL },
		parse: parseOpenSky,
	},
	{
		Name: SourceAvioADSB , Label: "AvioADSB" , Website: "https://avioadsb.org" , License: "CC BY-NC 4.0",
		Reserve: true , OptionalKey: true , Every: 15 * time.Second , Gap: 15 * time.Second , Daily: 95 , DailyWithKey: 320 , MaxRadiusNm: 100,
		base: func( settings config.FlyoverSection ) string { return settings.AvioADSBURL },
		path: pointPath,
		apply: func( header http.Header , _ *url.URL , key string ) { header.Set( "X-Api-Key" , key ) },
	},
	{
		Name: SourceADSBExchange , Label: "ADS-B Exchange" , Website: "https://www.adsbexchange.com" , License: "Personal use, no redistribution",
		Reserve: true , NeedsKey: true , Every: 15 * time.Second , Gap: 15 * time.Second , Daily: 320,
		base: func( settings config.FlyoverSection ) string { return settings.ADSBExchangeURL },
		path: func( area Area ) string { return distPath( area ) + "/" },
		apply: func( header http.Header , base *url.URL , key string ) {
			header.Set( "X-RapidAPI-Key" , key )
			header.Set( "X-RapidAPI-Host" , base.Host )
		},
	},
}

// FindSource is the service of that name, or nil.
func FindSource( name string ) ( source *Source ) {
	for _ , each := range Sources {
		if each.Name == name { source = each }
	}
	return
}

// request builds the question for one area.
func ( source *Source ) request( settings config.FlyoverSection , key string , area Area ) ( request *http.Request , err error ) {
	base := strings.TrimRight( source.base( settings ) , "/" )
	request , err = http.NewRequest( http.MethodGet , base + source.path( area ) , nil )
	if err != nil { return }
	request.Header.Set( "Accept" , "application/json" )
	request.Header.Set( "User-Agent" , "flyover-notifier" )
	if source.apply != nil && key != "" { source.apply( request.Header , request.URL , key ) }
	return
}

// gap is the time between two requests to this service with that many areas.
func ( source *Source ) gap( areas int ) ( wait time.Duration ) {
	wait = source.Every / time.Duration( max( areas , 1 ) )
	if wait < source.Gap { wait = source.Gap }
	return
}
