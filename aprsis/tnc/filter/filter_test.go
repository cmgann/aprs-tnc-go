package filter

import (
	"testing"
)

// TestFilterBuilder_Empty checks that building an empty filter returns an empty string.
func TestFilterBuilder_Empty(t *testing.T) {
	builder := Filter()
	expected := ""
	actual := builder.Build()

	if actual != expected {
		t.Errorf("Empty filter failed. Expected: %q, Got: %q", expected, actual)
	}
}

// TestFilterBuilder_SingleClause checks that a single clause is correctly formatted.
func TestFilterBuilder_SingleClause(t *testing.T) {
	builder := Filter()
	expected := " filter b/N0CALL-1"

	// Test FromCallsign
	actual := builder.FromCallsign("n0call-1").Build()

	if actual != expected {
		t.Errorf("Single clause failed. Expected: %q, Got: %q", expected, actual)
	}
}

// TestFilterBuilder_SimpleOR checks the basic OR chain logic (comma separator).
func TestFilterBuilder_SimpleOR(t *testing.T) {
	builder := Filter()
	expected := " filter b/KJ5EHH,d/W5XJ"

	actual := builder.FromCallsign("kj5ehh").
		Or().
		ToCallsign("w5xj").
		Build()

	if actual != expected {
		t.Errorf("Simple OR chain failed. Expected: %q, Got: %q", expected, actual)
	}
}

// TestFilterBuilder_SimpleAND checks the basic AND chain logic (semicolon separator).
func TestFilterBuilder_SimpleAND(t *testing.T) {
	builder := Filter()
	expected := " filter t/p;r/32.7700/-96.7900/50"

	actual := builder.OfType("p").
		And().
		InRadius(32.77, -96.79, 50).
		Build()

	if actual != expected {
		t.Errorf("Simple AND chain failed. Expected: %q, Got: %q", expected, actual)
	}
}

// TestFilterBuilder_ComplexChaining checks a mix of AND and OR logic.
// Goal: (Source=KC9TUF AND Type=Position) OR (Type=Weather)
// Expected: " filter b/KC9TUF;t/P,t/M"
func TestFilterBuilder_ComplexChaining(t *testing.T) {
	builder := Filter()
	expected := " filter b/KC9TUF;t/P,t/M"

	actual := builder.FromCallsign("KC9TUF").
		And().
		OfType("P").
		Or(). // The Or() finalizes the 'b/KC9TUF;t/P' group
		OfType("M").
		Build()

	if actual != expected {
		t.Errorf("Complex chain failed. Expected: %q, Got: %q", expected, actual)
	}
}

// TestFilterBuilder_ComplexPrefixFilter checks a filter where the OR group is first.
// Goal: (Type != Position) OR (Source=KC9TUF AND Destination=W1ABC)
// Expected: " filter n/P,b/KC9TUF;d/W1ABC"
func TestFilterBuilder_ComplexPrefixFilter(t *testing.T) {
	builder := Filter()
	expected := " filter n/P,b/KC9TUF;d/W1ABC"

	actual := builder.NotOfType("P"). // Group 1: n/P
						Or().
						FromCallsign("KC9TUF"). // Group 2 start: b/KC9TUF
						And().
						ToCallsign("W1ABC"). // Group 2 end: ;d/W1ABC
						Build()

	if actual != expected {
		t.Errorf("Complex prefix filter failed. Expected: %q, Got: %q", expected, actual)
	}
}

// TestFilterBuilder_ConsecutiveOperators checks that subsequent filters after an
// un-used And()/Or() correctly append using the last specified operator.
// Goal: A AND B AND C
// Expected: " filter t/P;r/32.7700/-96.7900/50;n/M"
func TestFilterBuilder_ConsecutiveAND(t *testing.T) {
	builder := Filter()
	expected := " filter t/P;r/32.7700/-96.7900/50;n/M"

	// Note: The second 'And()' is technically redundant but the logic should handle it gracefully
	actual := builder.OfType("P").
		And().
		InRadius(32.77, -96.79, 50).
		And().
		NotOfType("M").
		Build()

	if actual != expected {
		t.Errorf("Consecutive AND failed. Expected: %q, Got: %q", expected, actual)
	}
}

// TestFilterBuilder_AllMethods checks that all filter methods correctly format their strings.
func TestFilterBuilder_AllMethods(t *testing.T) {
	builder := Filter()
	expected := " filter b/W1ABC;d/W2DEF,r/10.0000/20.0000/100,t/Q;n/T"

	actual := builder.FromCallsign("W1ABC").
		And().
		ToCallsign("W2DEF").
		Or().
		InRadius(10.0, 20.0, 100).
		Or().
		OfType("Q").
		And().
		NotOfType("T").
		Build()

	if actual != expected {
		t.Errorf("All methods check failed. Expected: %q, Got: %q", expected, actual)
	}
}
