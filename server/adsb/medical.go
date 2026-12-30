package adsb

import (
	regexp "regexp"
	strings "strings"
)

// Nothing an aircraft sends says that it carries patients, so it is judged by
// who owns it, and by the callsign where that says so. An air ambulance that
// is registered to a trust, a bank or a leasing company cannot be told apart
// that way: medicalRegistrations has the known ones, and hiddenOwner is for
// the zones that would rather assume it.
var (
	// medicalOwner is names that are about care, and the companies that fly
	// for hospitals under a name that is not.
	medicalOwner = regexp.MustCompile( `\b(HOSPITALS?|MEDICAL|MEDICINE|AEROMEDICAL|HEALTH ?CARE|HEALTH SYSTEMS?|AMBULANCES?|MEDEVAC|MEDIVAC|MED-?FLIGHT|MED-?TRANS|MEDCENTER|TRANSMEDICS|LIFE ?FLIGHT|LIFE ?GUARD|LIFE ?NET|LIFE ?STAR|LIFE LINK|AIR ?LIFE|CARE ?FLIGHT|MERCY FLIGHT|SURVIVAL FLIGHT|GUARDIAN FLIGHT|AIRLIFT NORTHWEST|AIR EVAC|AIR METHODS|PHI HEALTH|PHI AIR MEDICAL|OSF AVIATION|METRO AVIATION|SEVEN BAR|TRUSTEES OF THE UNIVERSITY OF PENNSYLVANIA)\b` )
	// notMedicalOwner is businesses that only sell to medicine.
	notMedicalOwner = regexp.MustCompile( `\b(SUPPLY|SUPPLIES|EQUIPMENT|DEVICES?|PRODUCTS|SALES|STAFFING|BILLING|SOFTWARE|REAL ESTATE)\b` )
	// medicalCallsign is the words, the old prefix LN before a registration's
	// number, and the air ambulances of Britain (HLE) and Germany (CHX).
	medicalCallsign = regexp.MustCompile( `^(MEDEVAC|MEDEVC|MEDVAC|LIFEGRD|LIFEGARD|LIFEFLT|LIFELN|(LN|HLE|CHX)[0-9])` )
	// hiddenOwner is names of those that hold aircraft for whoever flies them.
	hiddenOwner = regexp.MustCompile( `\b(TRUST|TRUSTEE|TVPX|BANK|BANC|LEASING|LEASE|LESSOR|FINANCE|FINANCIAL|FINANCING)\b` )
	// medicalRegistrations is air ambulances whose owner does not say so.
	medicalRegistrations = map[ string ]bool{
		// CareFlight, Dayton: registered to TVPX Aircraft Solutions, trustee.
		"N693CF": true,
		// MedFlight, Ohio: registered to Buckeye Leasing.
		"N130NB": true,
	}
)

// medical is whether an aircraft is an air ambulance, a hospital's or one that
// carries organs. A military one never is.
func ( aircraft *Aircraft ) medical() ( result bool ) {
	if aircraft.Military { return }
	owner := aircraft.firstOwner()
	result = medicalRegistrations[ strings.ToUpper( aircraft.Registration ) ] || medicalCallsign.MatchString( strings.ToUpper( aircraft.Flight ) ) ||
		( medicalOwner.MatchString( owner ) && notMedicalOwner.MatchString( owner ) == false )
	return
}

// hiddenOwner is whether it is registered to a trust, a bank or a leasing
// company, which says nothing about who flies it.
func ( aircraft *Aircraft ) hiddenOwner() ( result bool ) {
	result = hiddenOwner.MatchString( aircraft.firstOwner() )
	return
}

// firstOwner is the one that runs it: shared jets list every owner of a part.
func ( aircraft *Aircraft ) firstOwner() ( owner string ) {
	owner , _ , _ = strings.Cut( strings.ToUpper( aircraft.Owner ) , "," )
	return
}
