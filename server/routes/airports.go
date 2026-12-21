package routes

import (
	fiber "github.com/gofiber/fiber/v3"

	flights "flyovernotifier/server/flights"
	geo "flyovernotifier/server/geo"
	models "flyovernotifier/server/models"
)

// The airports an alert can be about, from the server's own list
// (server/flights): nobody else hears what is searched for.

// airportsMost is how many airports a search answers with.
const airportsMost = 8

type alertAirportRow struct {
	geo.Point
	ID   string `json:"id" jsonschema_description:"What an alert is made with: airport_id in POST /api/plane-alerts (plane_alerts_create over MCP)."`
	Code string `json:"code" jsonschema_description:"The three letters on a ticket, else the ICAO or local code."`
	Name string `json:"name"`
	City string `json:"city"`
}

func ( alertAirportRow ) APIName() ( name string ) { name = "AlertAirport"; return }

func newAlertAirportRow( airport *models.AlertAirport ) ( row *alertAirportRow ) {
	if airport != nil { row = &alertAirportRow{ Point: airport.Center , ID: airport.ID , Code: airport.Code , Name: airport.Name , City: airport.City } }
	return
}

func alertAirport( from *flights.Airport ) ( airport *models.AlertAirport ) {
	airport = &models.AlertAirport{ ID: from.Ident , Code: from.IATA , ICAO: from.Code , Name: from.Name , City: from.City , Center: from.Point , ElevationFt: from.ElevationFt }
	if airport.Code == "" { airport.Code = from.Code }
	return
}

// airportsReady refuses when there is no list of airports to look in.
func ( handlers *Handlers ) airportsReady() ( err error ) {
	address := handlers.cfg().Flyover.AirportsURL
	switch {
	case address == "":
		err = refuse( fiber.StatusConflict , "the list of airports is switched off on this server" )
	case len( handlers.Airports.Load( address ) ) == 0:
		err = refuse( fiber.StatusServiceUnavailable , "the list of airports could not be read just now, try again in a few minutes" )
	}
	return
}

type airportsRequest struct {
	Q string `json:"q" query:"q" jsonschema:"minLength=2,maxLength=100" jsonschema_description:"A code, or part of a name or city." error:"type at least 2 characters"`
}

type airportsReply struct {
	Airports []alertAirportRow `json:"airports"`
}

// @route("GET /api/airports", summary="Find an airport",
//     tag="Flyovers", errors=(409,503,),
//     description="The airports a code, name or city could mean, the best match first, to make an alert about one. Up to 8. Helipads are left out.",
//     mcp="airports_search", read_only=True,
// )
func ( handlers *Handlers ) searchAirports( c fiber.Ctx , in *airportsRequest ) ( reply *airportsReply , err error ) {
	if err = handlers.airportsReady(); err != nil { return }
	reply = &airportsReply{ Airports: []alertAirportRow{} }
	for _ , each := range handlers.Airports.Search( handlers.cfg().Flyover.AirportsURL , in.Q , airportsMost ) {
		reply.Airports = append( reply.Airports , *newAlertAirportRow( alertAirport( &each ) ) )
	}
	return
}
