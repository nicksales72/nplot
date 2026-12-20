package calculator

import (
	"math"
	"testing"
)

func TestDerivativeBindings(t *testing.T) {
	for _, binding := range []string{"f'(x)", "g(x) = f'(x)", "df/dx", "g(x) = df/dx"} {
		defs := definitions{}
		s := defs.register(binding)
		defs.register("f(x) = x^2")
		eq, err := s.compile(defs)
		if err != nil {
			t.Fatalf("%s: %v", binding, err)
		}
		for _, x := range []float64{-4, 0, 1.5} {
			if got := eq.explicit(x); got != 2*x {
				t.Errorf("%s at %g = %g; want %g", binding, x, got, 2*x)
			}
		}
	}
}

func TestDerivativeRules(t *testing.T) {
	for _, tc := range []struct {
		body    string
		x, want float64
	}{
		{"1e20 + x", 1, 1},
		{"sin(x^2)", 2, 4 * math.Cos(4)},
		{"exp(x) / cos(x)", 0, 1},
		{"tan(x) * sqrt(x)", 1, 1/math.Pow(math.Cos(1), 2) + math.Tan(1)/2},
		{"x^x", 2, 4 * (1 + math.Log(2))},
		{"x^0", 0, 0},
		{"ln(x) + log(x)", 1, 1 + 1/math.Ln10},
		{"abs(x)", -2, -1},
	} {
		defs := definitions{}
		defs.register("h(x) = " + tc.body)
		eq, err := defs.register("h′(x)").compile(defs)
		if err != nil {
			t.Fatal(err)
		}
		if got := eq.explicit(tc.x); !finite(got) || math.Abs(got-tc.want) > 1e-12 {
			t.Errorf("derivative of %s at %g = %g; want %g", tc.body, tc.x, got, tc.want)
		}
	}
}

func TestDerivativeCompositionAndDomain(t *testing.T) {
	defs := definitions{}
	defs.register("f : (0,2] -> ℝ, f(t)=t^3")
	defs.register("g(s)=df/ds")
	eq, err := defs.register("g'(y)").compile(defs)
	if err != nil || !eq.sideways {
		t.Fatalf("expected a sideways derivative: %v", err)
	}
	if eq.explicit(2) != 12 || !math.IsNaN(eq.explicit(0)) || !math.IsNaN(eq.explicit(3)) {
		t.Fatal("incorrect derivative or domain")
	}
	defs.register("h(x)=abs(x)")
	for _, input := range []string{"h'(0)", "ln'(-1)"} {
		eq, err := defs.register(input).compile(defs)
		if err != nil || !math.IsNaN(eq.explicit(0)) {
			t.Fatalf("expected undefined value for %s: %v", input, err)
		}
	}
	for _, input := range []string{"missing'(x)", "df/dz", "c(x)=c'(x)"} {
		if _, err := defs.register(input).compile(defs); err == nil {
			t.Errorf("accepted %s", input)
		}
	}
}
