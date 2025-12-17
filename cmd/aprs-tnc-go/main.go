package main

import (
	"github.com/cmgann/aprs-tnc-go/aprsis"
	"github.com/cmgann/aprs-tnc-go/aprsis/tnc"
)

func main() {
	filter := aprsis.Filter().
		FromCallsign("KJ5EHH"). // The first clause is added without an operator
		Or().                   // Set the next operator to ","
		ToCallsign("W5XJ").     // The "," is prepended here
		Build()

	tnc.Start("N0CALL-0", filter) // REPLACE WITH YOUR CALLSIGN-SSID
}
