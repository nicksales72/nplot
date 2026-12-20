package calculator

import (
	"math"
	"testing"
)

func TestExpression(t *testing.T) {
	for input, want := range map[string]float64{
		"y = -x^2":        -4,
		"2^-x":            0.25,
		"2^3^2":           512,
		"(x+1)(x-1) + 2x": 7,
		"2sin(pi/2)":      2,
		"12/3*2":          8,
	} {
		defs := definitions{}
		eq, err := defs.register(input).compile(defs)
		if err != nil {
			t.Errorf("%s: %v", input, err)
		} else if got := eq.explicit(2); math.Abs(got-want) > 1e-12 || math.IsNaN(got) {
			t.Errorf("%s at x=2: got %g, want %g", input, got, want)
		}
	}
}

func TestInvalidExpression(t *testing.T) {
	for _, input := range []string{"sin(", "x +", "x..1", "foo(x)", "x(x)", "2 3", "x)"} {
		defs := definitions{}
		if _, err := defs.register(input).compile(defs); err == nil {
			t.Errorf("accepted %q", input)
		}
	}
}
