package flyover

import (
	adsb "flyovernotifier/server/adsb"
	models "flyovernotifier/server/models"
)

// Matches is whether an aircraft is one a zone's filter asks for: any one entry
// of any field is enough, and a filter without any asks for everything.
func Matches( filter *models.ZoneFilter , aircraft *adsb.Aircraft ) ( result bool ) {
	result = filter.Empty() || ( filter.Military && aircraft.Military ) ||
		matchesClass( aircraft , filter.Classes ) || matchesAny( aircraft.Type , filter.Types ) ||
		matchesAny( aircraft.Flight , filter.Callsigns ) || matchesRegistration( aircraft , filter.Registrations )
	return
}

// Unwanted is why a zone is not for an aircraft wherever it flies, SkipCivilian,
// SkipMedical or SkipFilter, and empty for one it is for.
func Unwanted( zone *models.Zone , aircraft *adsb.Aircraft ) ( reason string ) {
	switch {
	case zone.Mode == models.ModeMilitary && aircraft.Military == false:
		reason = SkipCivilian
	case zone.Filter.SkipMedical && aircraft.Medical:
		reason = SkipMedical
	case Matches( &zone.Filter , aircraft ) == false:
		reason = SkipFilter
	}
	return
}
