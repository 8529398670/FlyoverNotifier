package logs

import (
	strings "strings"
	testing "testing"
)

func TestAMapsAddressIsNotWritten( t *testing.T ) {
	for _ , path := range []string{ "/maps/abc.def" , "/MAPS/abc.def" , "/api/map-tiles/google/3/abc/1" } {
		if result := Redact( path , "" ); strings.Contains( result , "abc" ) { t.Errorf( "%s was written as %s" , path , result ) }
	}
}
