package security

import (
	testing "testing"
	unsafe "unsafe"
)

// Fiber hands out strings in memory it writes the next request over.
func TestAScopeOutlivesItsRequest( t *testing.T ) {
	memory := []byte( "HFg2w8wFc57e.id.secret" )
	scope , ok := ScopeOf( unsafe.String( &memory[ 0 ] , len( memory ) ) )
	if ok == false || scope != "HFg2w8wFc57e" { t.Fatalf( "%q %v" , scope , ok ) }
	for index := range memory { memory[ index ] = 'x' }
	if scope != "HFg2w8wFc57e" { t.Fatalf( "it became %q" , scope ) }
}
