package analysis

import (
	math "math"
	sort "sort"
	time "time"

	models "flyovernotifier/server/models"
)

const (
	// regularDays is on how many days a flight must have come at about the
	// same time before it is called regular.
	regularDays = 3
	// apart is the gap, in minutes, between two of a flight's times of day
	// that makes them two separate regulars.
	apart = 60
	// widest is how far spread, in minutes, the middle 80% of its times may
	// be. An aircraft that comes at any hour has no usual time.
	widest = 120
	// fades is how long ago a day must be to count half: schedules change.
	fades = 21 * 24 * time.Hour
	// lean is how many days' worth the chance on any day weighs in the chance
	// on one weekday. With weeks of that weekday seen, they outweigh it.
	lean = 2
	// expected is the chance from which a flight is expected on a day.
	expected = 0.5
	// ahead is how many days the next one is looked for.
	ahead = 8
	// dayMinutes is the minutes on a clock.
	dayMinutes = 24 * 60
)

// Regular is a flight that keeps coming at about the same time of day.
type Regular struct {
	Name string
	// Minute is the usual time, in minutes after local midnight, and most
	// come between Early and Late, which may be on the other side of midnight.
	Minute int
	Early  int
	Late   int
	// SeenDays is on how many days it came, of WatchedDays on which anyone was
	// looking at that time, since it first came.
	SeenDays    int
	WatchedDays int
	// NextAt is when it is expected next, and Chance how likely it is to come
	// that day.
	NextAt  time.Time
	Chance  float64
	Example *models.Visit
}

// watchedHours is how much of each hour, counted from 1970, was watched.
type watchedHours map[ int64 ]float64

func ( watched watchedHours ) at( when time.Time ) ( result bool ) {
	result = watched[ when.Unix() / 3600 ] >= 0.5
	return
}

// regulars is every flight with a usual time that is expected again, the
// soonest first. visits are in order of time.
func regulars( visits []seen , watched watchedHours , since time.Time , options Options ) ( list []Regular ) {
	list = []Regular{}
	by_name := map[ string ][]seen{}
	for _ , each := range visits {
		// With only an address there is nothing to call it.
		if each.visit.Flight == "" && each.visit.Registration == "" { continue }
		by_name[ each.visit.Name() ] = append( by_name[ each.visit.Name() ] , each )
	}
	for name , all := range by_name {
		if len( all ) < regularDays { continue }
		for _ , group := range byTime( all ) {
			if regular , found := group.regular( watched , since , options ); found {
				regular.Name = name
				list = append( list , regular )
			}
		}
	}
	sort.Slice( list , func( i int , j int ) bool {
		a , b := &list[ i ] , &list[ j ]
		return a.NextAt.Before( b.NextAt ) || ( a.NextAt.Equal( b.NextAt ) && a.Name < b.Name )
	} )
	return
}

// timed is a visit by the clock. minute runs on past midnight for the later
// part of a group that crosses it.
type timed struct {
	seen
	minute float64
}

type group []timed

// byTime splits a flight's visits at the gaps in its times of day. The clock
// is a circle, cut open at its widest gap.
func byTime( all []seen ) ( groups []group ) {
	ordered := group{}
	for _ , each := range all { ordered = append( ordered , timed{ each , float64( each.local.Hour() * 60 + each.local.Minute() ) + float64( each.local.Second() ) / 60 } ) }
	sort.SliceStable( ordered , func( i int , j int ) bool { return ordered[ i ].minute < ordered[ j ].minute } )
	last := len( ordered ) - 1
	first , most := 0 , ordered[ 0 ].minute + dayMinutes - ordered[ last ].minute
	for index := 1; index <= last; index++ {
		if gap := ordered[ index ].minute - ordered[ index - 1 ].minute; gap > most { first , most = index , gap }
	}
	opened := append( group{} , ordered[ first: ]... )
	for _ , each := range ordered[ :first ] {
		each.minute += dayMinutes
		opened = append( opened , each )
	}
	start := 0
	for index := 1; index <= len( opened ); index++ {
		if index < len( opened ) && opened[ index ].minute - opened[ index - 1 ].minute <= apart { continue }
		groups = append( groups , opened[ start:index ] )
		start = index
	}
	return
}

// midnight is the start of the local day that many days after the one when is
// on. Through time.Date, so that a day with 23 or 25 hours is one day.
func midnight( when time.Time , days int ) ( start time.Time ) {
	start = time.Date( when.Year() , when.Month() , when.Day() + days , 0 , 0 , 0 , 0 , when.Location() )
	return
}

// clock is that many minutes into a day, by the clock on the wall.
func clock( day time.Time , minute float64 ) ( when time.Time ) {
	when = time.Date( day.Year() , day.Month() , day.Day() , 0 , int( minute ) , 0 , 0 , day.Location() )
	return
}

// regular is what a group says. found is false when it is too few days, too
// spread out, or on no day likely enough to expect again.
func ( visits group ) regular( watched watchedHours , since time.Time , options Options ) ( regular Regular , found bool ) {
	came := map[ string ]bool{}
	minutes := []float64{}
	newest := &visits[ 0 ]
	for index := range visits {
		each := &visits[ index ]
		// The day the group's clock began, which is the day before for a
		// visit after midnight.
		came[ dayOf( midnight( each.local , -int( each.minute ) / dayMinutes ) ) ] = true
		minutes = append( minutes , each.minute )
		if each.local.After( newest.local ) { newest = each }
	}
	if len( came ) < regularDays { return }
	early , usual , late := at( minutes , 0.1 ) , at( minutes , 0.5 ) , at( minutes , 0.9 )
	if late - early > widest { return }

	// Every day since the first one watched, weighed by how long ago it was.
	var came_on , watched_on [ 7 ]float64
	came_all , watched_all := 0.0 , 0.0
	now := options.Now.In( options.Location )
	first_day := ""
	for day := midnight( since.In( options.Location ) , -1 ); ; day = midnight( day , 1 ) {
		if clock( day , late ).After( now ) && came[ dayOf( day ) ] == false {
			if day.After( now ) { break }
			continue
		}
		here := came[ dayOf( day ) ]
		if here && first_day == "" { first_day = dayOf( day ) }
		if here == false && watched.at( clock( day , usual ) ) == false { continue }
		weight := math.Pow( 0.5 , float64( now.Sub( day ) ) / float64( fades ) )
		weekday := day.Weekday()
		watched_on[ weekday ] += weight
		watched_all += weight
		if first_day != "" { regular.WatchedDays++ }
		if here {
			came_on[ weekday ] += weight
			came_all += weight
			regular.SeenDays++
		}
	}
	if watched_all == 0 { return }
	// One more day seen and one more missed than there were, so that three out
	// of three is likely and not certain.
	any_day := ( came_all + 1 ) / ( watched_all + 2 )
	for days := -1; days < ahead && found == false; days++ {
		day := midnight( now , days )
		next := clock( day , usual )
		if came[ dayOf( day ) ] || clock( day , late ).Before( now ) { continue }
		weekday := day.Weekday()
		chance := ( came_on[ weekday ] + lean * any_day ) / ( watched_on[ weekday ] + lean )
		if chance < expected { continue }
		regular.NextAt , regular.Chance , found = next , chance , true
	}
	wrap := func( minute float64 ) ( result int ) { result = int( minute ) % dayMinutes; return }
	regular.Minute , regular.Early , regular.Late , regular.Example = wrap( usual ) , wrap( early ) , wrap( late ) , newest.visit
	return
}
