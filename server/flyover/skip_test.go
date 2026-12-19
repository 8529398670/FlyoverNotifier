package flyover

import (
	testing "testing"
	time "time"

	adsb "flyovernotifier/server/adsb"
	geo "flyovernotifier/server/geo"
	models "flyovernotifier/server/models"
)

// cruising is a 767 at 33,000 feet, 5 km west of home and coming.
func cruising( now time.Time , military bool ) ( aircraft *adsb.Aircraft ) {
	aircraft = flying( now , 270 , 5000 , 90 )
	aircraft.Type , aircraft.Category , aircraft.AltitudeFt , aircraft.Military = "B763" , "A5" , 33000 , military
	return
}

func hearingZone() ( zone *models.Zone ) {
	zone = &models.Zone{ ID: "z" , ZoneSettings: models.ZoneSettings{ Shape: models.ShapeCircle , Center: home , RadiusM: 1000 , Mode: models.ModeHearing , HeardAboveDb: 54 , LeadMinutes: 1 } }
	return
}

func TestWhatCountsHighOverhead( t *testing.T ) {
	now := time.Now()
	counts := func( military bool , aside float64 , change func( settings *models.ZoneSettings ) ) ( found bool ) {
		zone := hearingZone()
		change( &zone.ZoneSettings )
		wanted , _ := WantedFor( zone , Spot{} , false )
		aircraft := cruising( now , military )
		at := geo.Move( geo.Point{ Lat: aircraft.Lat , Lon: aircraft.Lon } , 0 , aside )
		aircraft.Lat , aircraft.Lon = at.Lat , at.Lon
		pass , found := Predict( aircraft , wanted , now )
		if found && aside == 0 && ( pass.Overhead() == false || pass.LoudestDb > 40 ) { t.Errorf( "%+v" , pass ) }
		return
	}
	for name , each := range map[ string ]struct {
		military bool
		aside    float64
		change   func( settings *models.ZoneSettings )
		want     bool
	}{
		"an airliner": { false , 0 , func( settings *models.ZoneSettings ) {} , false },
		"a military one": { true , 0 , func( settings *models.ZoneSettings ) {} , true },
		"a military one, beside the zone": { true , 3000 , func( settings *models.ZoneSettings ) {} , false },
		"a military one, for military only": { true , 0 , func( settings *models.ZoneSettings ) { settings.Mode = models.ModeMilitary } , true },
		"a military one, switched off": { true , 0 , func( settings *models.ZoneSettings ) { settings.MilitaryByEar = true } , false },
		"a military one, over the height limit": { true , 0 , func( settings *models.ZoneSettings ) { settings.MaxAltitudeFt = 20000 } , false },
		"an airliner, ignoring height": { false , 0 , func( settings *models.ZoneSettings ) { settings.IgnoreHeight = true } , true },
		"an airliner beside it, ignoring height": { false , 3000 , func( settings *models.ZoneSettings ) { settings.IgnoreHeight = true } , true },
		"an airliner, ignoring height, over the limit": { false , 0 , func( settings *models.ZoneSettings ) { settings.IgnoreHeight , settings.MaxAltitudeFt = true , 20000 } , false },
	} {
		if got := counts( each.military , each.aside , each.change ); got != each.want { t.Errorf( "%s: %v" , name , got ) }
	}
}

func TestWhyAnAircraftIsSkipped( t *testing.T ) {
	now := time.Now()
	why := func( aircraft *adsb.Aircraft , change func( settings *models.ZoneSettings ) ) ( skip Skip , found bool ) {
		zone := hearingZone()
		change( &zone.ZoneSettings )
		wanted , _ := WantedFor( zone , Spot{} , false )
		skip , found = WhySkipped( aircraft , zone , wanted , 4 * time.Minute , now )
		return
	}
	low := func( meters float64 , turn float64 ) ( aircraft *adsb.Aircraft ) {
		aircraft = flying( now , 270 , meters , 90 )
		aircraft.Type , aircraft.AltitudeFt , aircraft.TurnDps = "B763" , 3000 , turn
		return
	}
	same := func( settings *models.ZoneSettings ) {}
	tomorrow := now.UTC().AddDate( 0 , 0 , 2 ).Weekday()
	for reason , each := range map[ string ]struct {
		aircraft *adsb.Aircraft
		change   func( settings *models.ZoneSettings )
	}{
		SkipQuiet:    { cruising( now , false ) , same },
		SkipTooHigh:  { cruising( now , true ) , func( settings *models.ZoneSettings ) { settings.MaxAltitudeFt = 20000 } },
		SkipCivilian: { cruising( now , false ) , func( settings *models.ZoneSettings ) { settings.Mode = models.ModeMilitary } },
		SkipLater:    { low( 18000 , 0 ) , same },
		SkipTurning:  { low( 5000 , 0.2 ) , same },
		SkipTimes: { low( 5000 , 0 ) , func( settings *models.ZoneSettings ) {
			settings.AlertWhen , settings.TimeZone = models.WhenTimes , "UTC"
			settings.Windows = []models.AlertWindow{ { Days: []int{ int( tomorrow ) } , From: "07:00" , To: "09:00" } }
		} },
	} {
		skip , found := why( each.aircraft , each.change )
		if found == false || skip.Reason != reason { t.Errorf( "%s: %+v %v" , reason , skip , found ) }
		if reason == SkipQuiet && ( skip.LoudestDb < 28 || skip.LoudestDb > 33 || skip.AltitudeFt != 33000 ) { t.Errorf( "%+v" , skip ) }
	}
	away := cruising( now , false )
	away.TrackDeg = 0
	if skip , found := why( away , same ); found { t.Errorf( "it does not cross: %+v" , skip ) }
}

func TestAReplayKnowsWhatElseCounted( t *testing.T ) {
	settings := hearingZone().ZoneSettings
	feet := 33000.0
	fix := models.ReplayFix{ Point: home , AltitudeFt: &feet }
	judged := func( military bool ) ( heard Hearing ) {
		heard , _ = Judge( models.ReplayZoneOf( &settings ) , RuleOf( &models.FlyoverAlert{ Type: "B763" , Military: military } , &settings ) , fix )
		return
	}
	if heard := judged( false ); heard.Counts || heard.Audible { t.Errorf( "%+v" , heard ) }
	if heard := judged( true ); heard.Counts == false || heard.Db > 40 { t.Errorf( "%+v" , heard ) }
	settings.IgnoreHeight = true
	if heard := judged( false ); heard.Counts == false || heard.Audible == false || heard.Db > 40 { t.Errorf( "%+v" , heard ) }
}
