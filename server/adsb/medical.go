package adsb

import (
	regexp "regexp"
	strings "strings"
)

// Nothing an aircraft sends says that it carries patients, so it is judged by
// who owns it, and by the callsign where that says so. An air ambulance that
// is registered to a bank or a leasing company cannot be told apart.
var (
	// medicalOwner is names that are about care, and the companies that fly
	// for hospitals under a name that is not.
	medicalOwner = regexp.MustCompile( `\b(HOSPITALS?|MEDICAL|MEDICINE|AEROMEDICAL|HEALTH ?CARE|HEALTH SYSTEMS?|AMBULANCES?|MEDEVAC|MEDIVAC|MED-?FLIGHT|MED-?TRANS|MEDCENTER|TRANSMEDICS|LIFE ?FLIGHT|LIFE ?GUARD|LIFE ?NET|LIFE ?STAR|LIFE LINK|AIR ?LIFE|CARE ?FLIGHT|MERCY FLIGHT|SURVIVAL FLIGHT|GUARDIAN FLIGHT|AIRLIFT NORTHWEST|AIR EVAC|AIR METHODS|PHI HEALTH|PHI AIR MEDICAL|OSF AVIATION|METRO AVIATION|SEVEN BAR|TRUSTEES OF THE UNIVERSITY OF PENNSYLVANIA)\b` )
	// notMedicalOwner is businesses that only sell to medicine.
	notMedicalOwner = regexp.MustCompile( `\b(SUPPLY|SUPPLIES|EQUIPMENT|DEVICES?|PRODUCTS|SALES|STAFFING|BILLING|SOFTWARE|REAL ESTATE)\b` )
	// medicalCallsign is the words, the old prefix LN before a registration's
	// number, and the air ambulances of Britain (HLE) and Germany (CHX).
	medicalCallsign = regexp.MustCompile( `^(MEDEVAC|MEDEVC|MEDVAC|LIFEGRD|LIFEGARD|LIFEFLT|LIFELN|(LN|HLE|CHX)[0-9])` )
)

// medical is whether an aircraft is an air ambulance, a hospital's or one that
// carries organs. A military one never is.
func ( aircraft *Aircraft ) medical() ( result bool ) {
	if aircraft.Military { return }
	// Shared jets list every owner of a part. The first one runs it.
	owner , _ , _ := strings.Cut( strings.ToUpper( aircraft.Owner ) , "," )
	result = medicalCallsign.MatchString( strings.ToUpper( aircraft.Flight ) ) ||
		( medicalOwner.MatchString( owner ) && notMedicalOwner.MatchString( owner ) == false )
	return
}
