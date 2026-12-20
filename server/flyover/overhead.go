package flyover

import (
	math "math"
	time "time"

	adsb "flyovernotifier/server/adsb"
	geo "flyovernotifier/server/geo"
	models "flyovernotifier/server/models"
)

// Near is how an aircraft stands to a zone at one moment.
type Near struct {
	// DistanceM is how far to the side of the zone it is, 0 for over it.
	DistanceM float64
	// BearingDeg is the direction to it from the middle of the zone.
	BearingDeg float64
	// AltitudeFt and Db, the estimated level at the zone's nearest edge, are
	// only known when HasAltitude.
	AltitudeFt  float64
	Db          float64
	HasAltitude bool
	// Counts is whether it is what the zone alerts about.
	Counts bool
}

// Over is whether it is over the zone itself.
func ( near *Near ) Over() ( result bool ) {
	result = near.DistanceM == 0
	return
}

// judge fills in Db and Counts from the rest, by the same rules as Predict.
func ( near *Near ) judge( aircraft *adsb.Aircraft , zone *models.Zone , wanted *Wanted ) {
	near.Counts = near.Over() && wanted.overheadCounts( aircraft.Military )
	if near.HasAltitude {
		kind := KindOf( aircraft )
		above := math.Max( 0 , ( near.AltitudeFt - wanted.ElevationFt ) * geo.MetersPerFt )
		near.Db = Loudness( kind , math.Hypot( near.DistanceM , above ) )
		if wanted.Overhead == false && wanted.level( kind , near.DistanceM , above ) >= wanted.HeardAboveDb { near.Counts = true }
		if wanted.MaxAltitudeFt > 0 && near.AltitudeFt > wanted.MaxAltitudeFt { near.Counts = false }
	}
	if zone.Mode == models.ModeMilitary && aircraft.Military == false { near.Counts = false }
}

// NearNow is where an aircraft is now, moved on from its last report when that
// says which way it was going. ok is false on the ground.
func NearNow( aircraft *adsb.Aircraft , zone *models.Zone , wanted *Wanted , now time.Time ) ( near Near , ok bool ) {
	if aircraft.OnGround { return }
	spot := wanted.Shape.Plane.Flatten( geo.Point{ Lat: aircraft.Lat , Lon: aircraft.Lon } )
	near.AltitudeFt , near.HasAltitude = aircraft.AltitudeFt , aircraft.HasAltitude
	if moving , known := takeOff( aircraft , wanted.Shape.Plane , now ); known { spot , near.AltitudeFt = moving.spot , moving.altitude }
	near.DistanceM = wanted.Shape.Distance( spot )
	near.BearingDeg = geo.Normalize( math.Atan2( spot.X , spot.Y ) * 180 / math.Pi )
	near.judge( aircraft , zone , wanted )
	ok = true
	return
}

// NearVisit is how a visit that is over stood to the zone at its closest, by
// the zone's settings now. BearingDeg is not known.
func NearVisit( visit *models.Visit , zone *models.Zone , wanted *Wanted ) ( near Near ) {
	near = Near{ DistanceM: zone.VisitDistance( visit ) , AltitudeFt: visit.AltitudeFt , HasAltitude: true }
	near.judge( VisitAircraft( visit ) , zone , wanted )
	return
}

// VisitAircraft is the aircraft of a visit, as far as KindOf and IconOf ask.
func VisitAircraft( visit *models.Visit ) ( aircraft *adsb.Aircraft ) {
	aircraft = &adsb.Aircraft{
		Hex: visit.Hex , Flight: visit.Flight , Registration: visit.Registration , Type: visit.Type,
		Description: visit.Description , Category: visit.Category , Military: visit.Military,
	}
	return
}

// Coming is the pass an aircraft is about to make: one the zone counts, or
// else any that crosses it within that long, with the reason (Skip...) it does
// not count. Reason is empty for one that does.
func Coming( aircraft *adsb.Aircraft , zone *models.Zone , wanted Wanted , within time.Duration , now time.Time ) ( pass Pass , reason string , found bool ) {
	if zone.Mode != models.ModeMilitary || aircraft.Military {
		if pass , found = Predict( aircraft , wanted , now ); found {
			if zone.AlertsAt( now.Add( pass.StartsIn ) ) == false { reason = SkipTimes }
			return
		}
	}
	skip , crosses := WhySkipped( aircraft , zone , wanted , within , now )
	if crosses == false { return }
	wanted.Overhead , wanted.MaxAltitudeFt , wanted.Lead , wanted.Steady = true , 0 , within , false
	pass , found = Predict( aircraft , wanted , now )
	reason = skip.Reason
	return
}

// Passed is the visits to a zone that are not written down yet, of aircraft
// already past their closest point. Any goroutine may ask.
func ( engine *Engine ) Passed( scope string , zone *models.Zone ) ( visits []models.Visit ) {
	visits = engine.traffic.passed( trafficZone{ scope , zone.ID , zone.TrafficPlace() } )
	return
}
