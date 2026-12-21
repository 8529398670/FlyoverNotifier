package flights

import (
	testing "testing"
	time "time"

	adsb "flyovernotifier/server/adsb"
)

func TestOnlyAClimbIsATakeoff( t *testing.T ) {
	for name , each := range map[ string ]struct {
		feet []float64
		want bool
	}{
		"nothing heard":     { nil , false },
		"heard once":        { []float64{ 1100 } , false },
		"climbing":          { []float64{ 1100 , 1500 , 2300 } , true },
		"passing by":        { []float64{ 1100 , 1200 , 1100 , 1000 } , false },
		"landing":           { []float64{ 2200 , 1700 , 1100 } , false },
		"landed, then left": { []float64{ 1800 , 1100 , 2900 } , false },
		"climbing later":    { []float64{ 1100 , 1100 , 1100 , 1100 , 1100 , 1100 , 3000 } , false },
	} {
		heard := []adsb.Heard{}
		for index , feet := range each.feet {
			one := adsb.Heard{ AltitudeFt: feet , HasAltitude: true }
			one.At = now.Add( time.Duration( index ) * time.Minute )
			heard = append( heard , one )
		}
		if got := climbedAway( heard ); got != each.want { t.Errorf( "%s: %v" , name , got ) }
	}
}
