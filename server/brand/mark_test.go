package brand

import (
	bytes "bytes"
	testing "testing"
)

// The mark has to stay inside the icon, clear of the edge a phone rounds off.
func TestMarkFitsTheIcon( t *testing.T ) {
	const margin = 60
	for _ , small := range []bool{ false , true } {
		for _ , piece := range mark( small ) {
			for _ , value := range piece.points {
				if value < margin || value > canvas - margin { t.Errorf( "small %v: %c reaches %.0f" , small , piece.op , value ) }
			}
		}
	}
}

// app.initials puts letters on the icon, even the ones the name would give.
func TestInitialsReplaceTheMark( t *testing.T ) {
	plane := From( "FlyoverNotifier" , "" , "" , "" )
	lettered := From( "FlyoverNotifier" , "" , "FN" , "" )
	if plane.Initials != lettered.Initials { t.Fatalf( "initials %q and %q" , plane.Initials , lettered.Initials ) }
	if bytes.Equal( plane.SVG() , lettered.SVG() ) { t.Error( "app.initials did not change the icon" ) }
	if bytes.Contains( plane.SVG() , []byte( mark( false ).d() ) ) == false { t.Error( "the icon is not the mark" ) }
}

// The colors used when app.accent is empty have to carry their own ink.
func TestEveryAccentIsReadable( t *testing.T ) {
	for look := range DefaultAccents {
		brand := From( "FlyoverNotifier" , "" , "" , look )
		if found := contrast( brand.Ink , brand.Accent ); found < 4.5 { t.Errorf( "%s: the mark has %.1f contrast" , look , found ) }
	}
}
