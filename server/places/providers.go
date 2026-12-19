package places

import (
	time "time"

	config "flyovernotifier/server/config"
)

// The providers' names, as they are stored and shown.
const (
	Photon    = "photon"
	Geoapify  = "geoapify"
	Nominatim = "nominatim"
	Google    = "google"
)

type asker func( finder *Finder , base string , question Question ) ( places []Place , err error )

// Provider is one service that finds places.
type Provider struct {
	Name    string
	Label   string
	Website string
	// NeedsKey providers are not asked without one.
	NeedsKey bool
	// Daily is the most searches with one key in a UTC day, 0 for no limit of
	// ours, DailySuggest and DailyTiles the same for suggestions and for
	// pieces of the base map. DailySuggest is 0 when Daily counts those too.
	Daily        int
	DailySuggest int
	DailyTiles   int
	// Private answers are never shared between people, and Keep is how long
	// one person's may be kept, 0 for as long as they like.
	Private bool
	Keep    time.Duration
	// Near is whether it is told where the map is.
	Near bool

	every   time.Duration
	base    func( settings config.FlyoverSection ) string
	// suggestBase is base for suggestions, nil when they are the same.
	suggestBase func( settings config.FlyoverSection ) string
	search  asker
	suggest asker
	resolve asker
}

// Providers is every one, in the order they are shown. The first that is on
// and needs no key is used for anyone who has not chosen.
//
//   - Photon: no key. Its public server asks for fair use and promises
//     nothing.
//   - Geoapify: 3,000 credits a day on a free key, one a request. Results may
//     be kept.
//   - Nominatim: one request a second from everyone here together, and never
//     while someone types: https://operations.osmfoundation.org/policies/nominatim/
//   - Google: 10,000 searches, 10,000 suggestions and 100,000 tiles a month
//     are free, on a key with billing. Its results may only be shown on its
//     own map, coordinates kept for 30 days, and only for the person who
//     searched: https://cloud.google.com/maps-platform/terms/maps-service-terms
var Providers = []*Provider{
	{
		Name: Photon , Label: "Photon" , Website: "https://photon.komoot.io",
		Near: true , every: 200 * time.Millisecond,
		base: func( settings config.FlyoverSection ) string { return settings.PhotonURL },
		search: askPhoton , suggest: askPhoton,
	},
	{
		Name: Geoapify , Label: "Geoapify" , Website: "https://www.geoapify.com",
		NeedsKey: true , Daily: 2500 , Near: true , every: 200 * time.Millisecond,
		base: func( settings config.FlyoverSection ) string { return settings.GeoapifyURL },
		search: askGeoapify( "/search" ) , suggest: askGeoapify( "/autocomplete" ),
	},
	{
		Name: Nominatim , Label: "Nominatim" , Website: "https://nominatim.openstreetmap.org",
		Near: true , every: time.Second,
		base: func( settings config.FlyoverSection ) string { return settings.PlacesURL },
		search: askNominatim,
	},
	{
		Name: Google , Label: "Google" , Website: "https://developers.google.com/maps",
		NeedsKey: true , Daily: 300 , DailySuggest: 300 , DailyTiles: 3000 , Private: true , Keep: 30 * 24 * time.Hour,
		base: func( settings config.FlyoverSection ) string { return settings.GoogleGeocodeURL },
		suggestBase: func( settings config.FlyoverSection ) string { return settings.GooglePlacesURL },
		search: geocodeGoogle , suggest: suggestGoogle , resolve: geocodeGoogle,
	},
}

// FindProvider is the one with that name, nil for none.
func FindProvider( name string ) ( provider *Provider ) {
	for _ , each := range Providers {
		if each.Name == name { provider = each }
	}
	return
}

// On is whether the config has an address for it. Google also needs its map.
func ( provider *Provider ) On( settings config.FlyoverSection ) ( on bool ) {
	on = provider.base( settings ) != ""
	if provider.Name == Google { on = on && settings.GoogleTilesURL != "" }
	return
}

// Suggests is whether it answers while someone types.
func ( provider *Provider ) Suggests( settings config.FlyoverSection ) ( result bool ) {
	result = provider.suggest != nil && ( provider.suggestBase == nil || provider.suggestBase( settings ) != "" )
	return
}

// Default is the provider for someone who has not chosen, nil when every one
// that needs no key is off.
func Default( settings config.FlyoverSection ) ( provider *Provider ) {
	for _ , each := range Providers {
		if each.NeedsKey == false && each.On( settings ) {
			provider = each
			return
		}
	}
	return
}
