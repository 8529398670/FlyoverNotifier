package flyover

import (
	adsb "flyovernotifier/server/adsb"
	models "flyovernotifier/server/models"
)

// Matches is whether a zone's filter lets an aircraft through: any one entry
// of any field is enough, and an empty filter lets everything through.
func Matches( filter *models.ZoneFilter , aircraft *adsb.Aircraft ) ( result bool ) {
	result = filter.Empty() || ( filter.Military && aircraft.Military ) ||
		matchesClass( aircraft , filter.Classes ) || matchesAny( aircraft.Type , filter.Types ) ||
		matchesAny( aircraft.Flight , filter.Callsigns ) || matchesRegistration( aircraft , filter.Registrations )
	return
}

// Unwanted is why a zone is not for an aircraft wherever it flies, SkipCivilian
// or SkipFilter, and empty for one it is for.
func Unwanted( zone *models.Zone , aircraft *adsb.Aircraft ) ( reason string ) {
	switch {
	case zone.Mode == models.ModeMilitary && aircraft.Military == false:
		reason = SkipCivilian
	case Matches( &zone.Filter , aircraft ) == false:
		reason = SkipFilter
	}
	return
}
