package flights

import (
	cmp "cmp"
	slices "slices"
	strings "strings"
)

// Named is the airport the list knows by that ident, nil when there is none.
// Helipads are left out: what lands on one cannot be told from what passes.
func ( airports *Airports ) Named( address string , ident string ) ( airport *Airport ) {
	if ident == "" { return }
	places := airports.Load( address )
	for index := range places {
		if places[ index ].pad || places[ index ].Ident != ident { continue }
		airport = &places[ index ].Airport
		return
	}
	return
}

// Search is the airports a few typed letters could mean, at most that many:
// the one with that code first, then those with the whole words, then larger
// before smaller. Every word has to begin a word of its name, its city or one
// of its codes.
func ( airports *Airports ) Search( address string , query string , most int ) ( found []Airport ) {
	words := plainWords( query )
	if len( words ) == 0 { return }
	type match struct { place *place; rank float64 }
	matches := []match{}
	places := airports.Load( address )
	for index := range places {
		each := &places[ index ]
		if each.pad { continue }
		text := plainWords( strings.Join( []string{ each.Name , each.City , each.IATA , each.Code , each.Ident } , " " ) )
		if slices.ContainsFunc( words , func( word string ) bool {
			return slices.ContainsFunc( text , func( part string ) bool { return strings.HasPrefix( part , word ) } ) == false
		} ) { continue }
		rank := each.closer
		if each.IATA != "" { rank++ }
		// "Dayton" is Dayton before it is Daytona Beach.
		if slices.ContainsFunc( words , func( word string ) bool { return slices.Contains( text , word ) == false } ) == false { rank += 2 * largerM }
		if len( words ) == 1 && slices.Contains( plainWords( each.IATA + " " + each.Code + " " + each.Ident ) , words[ 0 ] ) { rank += 10 * largerM }
		matches = append( matches , match{ each , rank } )
	}
	slices.SortStableFunc( matches , func( a match , b match ) int { return cmp.Or( cmp.Compare( b.rank , a.rank ) , cmp.Compare( a.place.Name , b.place.Name ) ) } )
	for _ , each := range matches[ :min( len( matches ) , most ) ] { found = append( found , each.place.Airport ) }
	return
}

// plainWords is the words of a text in small letters, without what stands
// between them. "O'Hare" is one word.
func plainWords( text string ) ( words []string ) {
	text = strings.NewReplacer( "'" , "" , "\u2019" , "" , "." , "" ).Replace( strings.ToLower( text ) )
	words = strings.FieldsFunc( text , func( letter rune ) bool { return strings.ContainsRune( " \t\n-/,()&" , letter ) } )
	return
}
