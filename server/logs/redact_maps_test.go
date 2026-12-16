package logs

import (
	strings "strings"
	testing "testing"
)

func TestAMapsAddressIsNotWritten( t *testing.T ) {
	for _ , path := range []string{ "/maps/abc.def" , "/MAPS/abc.def" , "/api/shared-maps/abc.def" , "/api/shared-maps/abc.def/import" , "/api/map-tiles/google/3/abc/1" } {
		if result := Redact( path , "" ); strings.Contains( result , "abc" ) { t.Errorf( "%s was written as %s" , path , result ) }
	}
	if result := Redact( "/api/maps" , "" ); result != "/api/maps" { t.Errorf( "%s" , result ) }
}
