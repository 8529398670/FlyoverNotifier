package models

import (
	slices "slices"
	testing "testing"
	time "time"
)

func TestAZoneSwitchesBack( t *testing.T ) {
	start := time.Date( 2026 , 3 , 2 , 15 , 0 , 0 , 0 , time.UTC )
	at := func( hours float64 ) ( result time.Time ) {
		result = start.Add( time.Duration( hours * float64( time.Hour ) ) )
		return
	}
	for _ , each := range []struct {
		name     string
		enabled  bool
		switches []time.Time
		to       bool
		hours    float64
		want     []time.Time
	} {
		{ "on for a while" , false , nil , true , 1 , []time.Time{ at( 1 ) } },
		{ "off for a while" , true , nil , false , 1 , []time.Time{ at( 1 ) } },
		{ "off inside a while on" , true , []time.Time{ at( 2 ) } , false , 0.5 , []time.Time{ at( 0.5 ) , at( 2 ) } },
		{ "off past the end of a while on" , true , []time.Time{ at( 2 ) } , false , 3 , nil },
		{ "on past the end of a while off" , false , []time.Time{ at( 2 ) } , true , 3 , nil },
		{ "a longer while on" , true , []time.Time{ at( 2 ) } , true , 3 , []time.Time{ at( 3 ) } },
	} {
		zone := &Zone{ ZoneSettings: ZoneSettings{ Enabled: each.enabled } , Switches: each.switches }
		zone.switchFor( each.to , at( each.hours ) )
		if zone.Enabled != each.to || slices.Equal( zone.Switches , each.want ) == false { t.Errorf( "%s: %v %v" , each.name , zone.Enabled , zone.Switches ) }
	}
	zone := &Zone{ Switches: []time.Time{ at( 1 ) , at( 2 ) } }
	for hours , want := range []bool{ false , true , false } {
		zone.settle( at( float64( hours ) ) )
		if zone.Enabled != want { t.Errorf( "after %d hours: not %v" , hours , want ) }
	}
	if zone.SwitchAt() != nil { t.Error( "it is never done" ) }
}
