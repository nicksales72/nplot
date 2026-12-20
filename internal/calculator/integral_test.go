package calculator

import (
	"math"
	"strings"
	"testing"
)

func TestIntegralBinding(t *testing.T) {
	defs := definitions{}
	g := defs.register(`g(x) = int_{0}^{x} f(t) dt`)
	defs.register(`f(x) = sin(x)`)
	for _, tc := range []struct {
		s       statement
		x, want float64
	}{
		{g, math.Pi, 2}, {g, -1, 1 - math.Cos(1)}, {g, 0, 0},
		{defs.register(`g'(x)`), 0.7, math.Sin(.7)},
		{defs.register(`h(s) = \int_{s}^{2*s} t^2 dt`), 2, 56. / 3},
		{defs.register(`h'(x)`), 2, 28},
		{defs.register(`∫_{pi}^{0} sin(u) du`), 0, -2},
		{defs.register(`int_{0}^{1} abs(t-0.3) dt`), 0, .29},
	} {
		eq, err := tc.s.compile(defs)
		if err != nil {
			t.Fatal(err)
		}
		if got := eq.explicit(tc.x); !finite(got) || math.Abs(got-tc.want) > 1e-8 {
			t.Errorf("%v: got %g, want %g", tc.s, got, tc.want)
		}
	}
	for _, line := range []string{"int_{0}^{x} f(s) dt", "int_{0}^{x} missing(t) dt", "int_{0}^{x} f(t)"} {
		if _, err := defs.register(line).compile(defs); err == nil {
			t.Errorf("accepted %q", line)
		}
	}
}

func TestAreaUnderIntegrand(t *testing.T) {
	cells := []cell{{Binding: "f(x)=2", Hidden: true}, {Binding: "g(x)=int_{0}^{x} f(t) dt", AreaAt: "-1"}}
	v := viewport{Width: 128, Height: 160}
	if area := plotCells(cells, v).Curves[1].AreaPath; area != "" {
		t.Fatal("area enabled by default")
	}
	cells[1].ShowArea = true
	c := plotCells(cells, v).Curves[1]
	if !strings.HasPrefix(c.AreaPath, "M32.000 80.000L32.000 16.000") || !strings.HasSuffix(c.AreaPath, "L64.000 16.000L64.000 80.000Z") {
		t.Errorf("expected rectangle under f(t)=2 between -1 and 0: %s", c.AreaPath)
	}
	cells[1].Hidden = true
	if plotCells(cells, v).Curves[1].AreaPath != "" {
		t.Fatal("hidden integral still shaded")
	}
}
