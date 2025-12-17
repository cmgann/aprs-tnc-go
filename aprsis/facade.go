package aprsis

import (
	"github.com/cmgann/aprs-tnc-go/aprsis/tnc/filter"
)

// --- Exposing the FilterBuilder Type ---

// FilterBuilder is the type used to construct complex APRS-IS filter strings.
// By declaring it here, the user sees aprsis.FilterBuilder.
type FilterBuilder filter.FilterBuilder

// --- Exposing the Constructor Function ---

// NewFilter creates a new FilterBuilder instance.
// This is the function the user will call: aprsis.NewFilter()...
func Filter() *FilterBuilder {
	// Delegate the construction call to the internal tnc package.
	return (*FilterBuilder)(filter.Filter())
}

// --- Exposing FilterBuilder Methods (Crucial Step) ---

// To make the chaining methods (FromCallsign, And, Or, etc.) available directly
// on the aprsis.FilterBuilder type, you MUST implement them here as well.

func (b *FilterBuilder) And() *FilterBuilder {
	// Call the underlying tnc method and cast the result back
	return (*FilterBuilder)((*filter.FilterBuilder)(b).And())
}

func (b *FilterBuilder) Or() *FilterBuilder {
	// Call the underlying tnc method and cast the result back
	return (*FilterBuilder)((*filter.FilterBuilder)(b).Or())
}

func (b *FilterBuilder) Build() string {
	return ((*filter.FilterBuilder)(b)).Build()
}

// --- Specialized Filter Methods ---

func (b *FilterBuilder) FromCallsign(callsign string) *FilterBuilder {
	return (*FilterBuilder)((*filter.FilterBuilder)(b).FromCallsign(callsign))
}

func (b *FilterBuilder) ToCallsign(callsign string) *FilterBuilder {
	return (*FilterBuilder)((*filter.FilterBuilder)(b).ToCallsign(callsign))
}

func (b *FilterBuilder) InRadius(lat, lon float64, distKm int) *FilterBuilder {
	return (*FilterBuilder)((*filter.FilterBuilder)(b).InRadius(lat, lon, distKm))
}

func (b *FilterBuilder) OfType(types string) *FilterBuilder {
	return (*FilterBuilder)((*filter.FilterBuilder)(b).OfType(types))
}

func (b *FilterBuilder) NotOfType(types string) *FilterBuilder {
	return (*FilterBuilder)((*filter.FilterBuilder)(b).NotOfType(types))
}
