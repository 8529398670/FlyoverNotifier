package flights

import (
	math "math"
	time "time"

	adsb "flyovernotifier/server/adsb"
	geo "flyovernotifier/server/geo"
)

const (
	// A first report this near the airport and this little above it was a
	// takeoff there.
	takeoffWithinM  = 25000
	takeoffWithinFt = 3500
	// A first report lower than this above the sea, of one that went up from
	// there, was a takeoff somewhere, whichever airport it was.
	takeoffBelowFt = 3000
	// A leg fits when going by way of the aircraft is no further than this
	// much more than flying it straight.
	detourM     = 150000
	detourShare = 0.2
	// Within this of either airport an aircraft may point any way.
	turningM = 80000

	// The last approachM are flown at no more than approachKt, with
	// patternFor on top for lining up with the runway.
	approachM  = 40 * geo.MetersPerNm
	approachKt = 220
	patternFor = 3 * time.Minute
	// climbingFpm: faster than this it has not reached its speed yet.
	climbingFpm = 500
	// slowestKt: slower than this says nothing about when it will arrive.
	slowestKt = 50
)

// Flight is what could be worked out. Every part may be missing.
type Flight struct {
	Origin      *Airport
	Destination *Airport
	// DepartedAt is when it took off, and zero when not known.
	// DepartedEstimated is worked back from the distance, not seen.
	DepartedAt        time.Time
	DepartedEstimated bool
	// HeardAt is when it was first heard on this flight and HeardNear the
	// airport nearest to there, only for one whose takeoff is not known.
	HeardAt   time.Time
	HeardNear *Airport
	// LandsAt is always an estimate, and zero when there is none.
	LandsAt time.Time
}

// Work puts together the published airports and the first report of the
// flight, seen being false for neither. Published routes go out of date, so
// one the aircraft is plainly not flying is left out.
func Work( aircraft *adsb.Aircraft , airports []Airport , first adsb.Departure , seen bool , now time.Time ) ( flight Flight ) {
	for index := 0; index + 1 < len( airports ); index++ {
		from , to := airports[ index ] , airports[ index + 1 ]
		if fits( aircraft , from , to , first , seen ) == false { continue }
		flight.Origin , flight.Destination = &from , &to
		break
	}
	if aircraft.OnGround { return }
	here := geo.Point{ Lat: aircraft.Lat , Lon: aircraft.Lon }
	switch {
	case seen && ( ( first.Climbed && first.AltitudeFt < takeoffBelowFt ) || ( flight.Origin != nil && tookOffFrom( first , *flight.Origin ) ) ):
		flight.DepartedAt = first.At
	case flight.Origin != nil:
		if flown := flyingTime( aircraft , geo.Distance( flight.Origin.Point , here ) , 0 , 0 ); flown > 0 {
			flight.DepartedAt , flight.DepartedEstimated = now.Add( -flown ).Round( time.Second ) , true
		}
	}
	if flight.Destination != nil {
		whole := geo.Distance( flight.Origin.Point , flight.Destination.Point )
		if left := flyingTime( aircraft , geo.Distance( here , flight.Destination.Point ) , approachM , whole ); left > 0 { flight.LandsAt = now.Add( left ).Round( time.Second ) }
	}
	return
}

func tookOffFrom( first adsb.Departure , airport Airport ) ( result bool ) {
	result = geo.Distance( first.Point , airport.Point ) <= takeoffWithinM && first.AltitudeFt <= airport.ElevationFt + takeoffWithinFt
	return
}

// fits is whether the aircraft could be on its way between the two.
func fits( aircraft *adsb.Aircraft , from Airport , to Airport , first adsb.Departure , seen bool ) ( result bool ) {
	if from.Code == to.Code { return }
	if seen && first.Climbed && first.AltitudeFt < takeoffBelowFt && tookOffFrom( first , from ) == false { return }
	here := geo.Point{ Lat: aircraft.Lat , Lon: aircraft.Lon }
	straight , behind , ahead := geo.Distance( from.Point , to.Point ) , geo.Distance( from.Point , here ) , geo.Distance( here , to.Point )
	if behind + ahead - straight > math.Max( detourM , straight * detourShare ) { return }
	if aircraft.OnGround == false && aircraft.HasVector && behind > turningM && ahead > turningM {
		if math.Abs( geo.Turn( aircraft.TrackDeg , geo.Bearing( here , to.Point ) ) ) > 90 { return }
	}
	result = true
	return
}

// flyingTime is how long that distance takes, the last slow_m of it at
// approach speed. whole_m is the length of the flight, which says how fast an
// aircraft still climbing will go. 0 is no answer.
func flyingTime( aircraft *adsb.Aircraft , meters float64 , slow_m float64 , whole_m float64 ) ( length time.Duration ) {
	if aircraft.HasVector == false || aircraft.SpeedKt < slowestKt { return }
	speed := aircraft.SpeedKt
	// Jets on longer flights; a propeller plane on a short one stays as it is.
	if aircraft.RateFpm > climbingFpm { speed = math.Max( speed , math.Min( 450 , 200 + whole_m / geo.MetersPerNm * 0.5 ) ) }
	slow := math.Min( meters , slow_m )
	hours := ( meters - slow ) / geo.MetersPerNm / speed + slow / geo.MetersPerNm / math.Min( speed , approachKt )
	length = time.Duration( hours * float64( time.Hour ) )
	if slow_m > 0 { length += patternFor }
	return
}
