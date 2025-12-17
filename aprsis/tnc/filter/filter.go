package filter

import (
	"fmt"
	"strings"
)

// FilterBuilder is a type used to construct complex APRS-IS filter strings
// using method chaining.
type FilterBuilder struct {
	// filters stores all filter clauses, ready to be joined by the last specified operator.
	// Example: ["b/KC9TUF", "r/34/-97/50", "d/W5XYZ"]
	filters []string

	// pendingOperator holds the logical separator ("," for OR, ";" for AND)
	// that will precede the NEXT filter clause added.
	pendingOperator string
}

// NewFilter initializes and returns a new builder instance.
// Note: Changed the name from NewFilterBuilder to match your desired API style.
func Filter() *FilterBuilder {
	return &FilterBuilder{
		// Default operator is OR (",") since the APRS-IS syntax is inherently OR-heavy.
		// However, we start with an empty string so the first filter isn't prefixed.
		pendingOperator: "",
	}
}

// And sets the operator for the next filter clause to be AND (semicolon ';').
func (b *FilterBuilder) And() *FilterBuilder {
	b.pendingOperator = ";"
	return b
}

// Build finalizes the filter and returns the formatted string required for the login line.
// Returns an empty string if no filters were added.
func (b *FilterBuilder) Build() string {
	if len(b.filters) == 0 {
		return ""
	}

	// Join all filter parts together
	rawFilter := strings.Join(b.filters, "")

	// APRS-IS requires " filter " prefix
	return " filter " + rawFilter
}

// Or sets the operator for the next filter clause to be OR (comma ',').
func (b *FilterBuilder) Or() *FilterBuilder {
	b.pendingOperator = ","
	return b
}

// --- Specialized Filter Methods ---

// addClause is the internal method that handles prefixing the filter string
// with the pending operator before appending it to the list.
func (b *FilterBuilder) addClause(clause string) *FilterBuilder {
	if len(b.filters) > 0 {
		// Append the pending operator (e.g., ";" or ",") before the new clause
		b.filters = append(b.filters, b.pendingOperator)
		// Reset operator for the next method call to enforce explicit .And() or .Or()
		b.pendingOperator = ""
	}
	b.filters = append(b.filters, clause)
	return b
}

// FromCallsign implements the Budlist (b/) filter for source callsigns.
// This is equivalent to your desired .source() method.
func (b *FilterBuilder) FromCallsign(callsign string) *FilterBuilder {
	filter := fmt.Sprintf("b/%s", strings.ToUpper(callsign))
	return b.addClause(filter)
}

// ToCallsign implements the Destination (d/) filter.
// This is equivalent to your desired .destination() method.
func (b *FilterBuilder) ToCallsign(callsign string) *FilterBuilder {
	filter := fmt.Sprintf("d/%s", strings.ToUpper(callsign))
	return b.addClause(filter)
}

// InRadius implements the Radius (r/) filter. Lat/Lon are float64, dist is in kilometers.
func (b *FilterBuilder) InRadius(lat, lon float64, distKm int) *FilterBuilder {
	filter := fmt.Sprintf("r/%.4f/%.4f/%d", lat, lon, distKm)
	return b.addClause(filter)
}

// OfType implements the Type (t/) filter (e.g., "p" for position, "m" for weather).
func (b *FilterBuilder) OfType(types string) *FilterBuilder {
	filter := fmt.Sprintf("t/%s", types)
	return b.addClause(filter)
}

// NotOfType implements the No Type (n/) filter.
func (b *FilterBuilder) NotOfType(types string) *FilterBuilder {
	filter := fmt.Sprintf("n/%s", types)
	return b.addClause(filter)
}

// Example usage:
// 	filter1 := aprsis.NewFilter().
// 		FromCallsign("kj5ehh"). // The first clause is added without an operator
// 		Or().                   // Set the next operator to ","
// 		ToCallsign("w5xj").     // The "," is prepended here
// 		Build()

// 	// Result: " filter b/KJ5EHH,d/W5XJ"
// 	fmt.Println("Filter 1:", filter1)
