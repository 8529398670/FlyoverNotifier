package flyover

import (
	time "time"

	adsb "flyovernotifier/server/adsb"
	models "flyovernotifier/server/models"
)

// Why an aircraft whose path crosses a zone is not due an alert there.
const (
	// SkipQuiet: too far up to be loud enough.
	SkipQuiet = "quiet"
	// SkipTooHigh: above the zone's height limit.
	SkipTooHigh = "too_high"
	// SkipCivilian: the zone is for military aircraft only.
	SkipCivilian = "civilian"
	// SkipMedical: the zone leaves out air ambulances.
	SkipMedical = "medical"
	// SkipHiddenOwner: the zone takes helicopters with a hidden owner for air
	// ambulances.
	SkipHiddenOwner = "hidden_owner"
	// SkipFilter: the zone's filter leaves it out.
	SkipFilter = "filter"
	// SkipTimes: the zone does not alert when it gets there.
	SkipTimes = "times"
	// SkipTurning: it is turning, and may not come after all.
	SkipTurning = "turning"
	// SkipLater: it is further off than the warning time.
	SkipLater = "later"
)

// Skip is why, and what the zone went by. The last two can still turn into an
// alert.
type Skip struct {
	Reason string
	// LoudestDb is the estimated peak while it is over the zone, and
	// AltitudeFt its height as it is nearest the middle.
	LoudestDb  float64
	AltitudeFt float64
}

// WhySkipped is why Predict, or the zone's own rules, leave out an aircraft
// whose path crosses the zone within that long. found is false when it does
// not cross.
func WhySkipped( aircraft *adsb.Aircraft , zone *models.Zone , wanted Wanted , within time.Duration , now time.Time ) ( skip Skip , found bool ) {
	crossing := wanted
	crossing.Overhead , crossing.MaxAltitudeFt , crossing.Lead , crossing.Steady = true , 0 , within , false
	over , found := Predict( aircraft , crossing , now )
	if found == false { return }
	skip = Skip{ LoudestDb: over.LoudestDb , AltitudeFt: over.AltitudeFt }
	if skip.Reason = Unwanted( zone , aircraft ); skip.Reason != "" { return }
	// Straight on, with all the time there is, it may count after all.
	counting := wanted
	counting.Lead , counting.Steady = within , false
	pass , counts := Predict( aircraft , counting , now )
	switch {
	case counts == false && wanted.MaxAltitudeFt > 0 && over.AltitudeFt > wanted.MaxAltitudeFt:
		skip.Reason = SkipTooHigh
	case counts == false:
		skip.Reason = SkipQuiet
	case zone.AlertsAt( now.Add( pass.StartsIn ) ) == false:
		skip.Reason = SkipTimes
	case pass.StartsIn > wanted.Lead:
		skip.Reason = SkipLater
	default:
		skip.Reason = SkipTurning
	}
	return
}
