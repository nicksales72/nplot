package calculator

import (
	"math"
	"slices"
	"testing"
)

func TestIntersectionMarkers(t *testing.T) {
	vp := viewport{Width: 320, Height: 256, CenterX: 7, CenterY: -5, Zoom: .125}
	for _, tc := range []struct {
		input string
		want  []string
	}{
		{"g(x)=x^2\nf(x)=x", []string{"(0, 0)", "(1, 1)"}},
		{"g(x)=x^2\nf(x)=x\nx=y", []string{"(0, 0)", "(1, 1)"}},
		{`f : [0,1) -> \mathbb{R}, f(x)=x` + "\ng(x)=x^2", []string{"(0, 0)"}},
		{"f : (0,1] → ℝ, f(x)=x\ng(x)=x^2", []string{"(1, 1)"}},
		{"f : (0,1] → ℝ, f(x)=x^2\n0", nil},
		{"f : [0.001,0.002] → ℝ, f(x)=x\n0.0015", []string{"(0.0015, 0.0015)"}},
		{"f : [0.001,0.001] → ℝ, f(y)=y\nx", []string{"(0.001, 0.001)"}},
		{"x^2+y^2=1\nx=0", []string{"(0, -1)", "(0, 1)"}},
		{"x^2+y^2=1\ny^2+x^2=1", nil},
		{"y=x^2\ny=x*x", nil},
		{"1/(x-0.012)\n0", nil},
		{"(x-0.013)^2\n0", []string{"(0.013, 0)"}},
	} {
		v := plot(tc.input, vp)
		var got []string
		for _, p := range v.Intersections {
			got = append(got, p.Label)
		}
		slices.Sort(got)
		slices.Sort(tc.want)
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: got %v, want %v", tc.input, got, tc.want)
		}
	}
}

func TestImplicitPair(t *testing.T) {
	v := plot("x^2 + y^2 = 1\n(x-1)^2 + y^2 = 1", viewport{Width: 320, Height: 256})
	if len(v.Intersections) != 2 {
		t.Fatalf("got %v", v.Intersections)
	}
	for _, m := range v.Intersections {
		p := v.world(point{m.X, m.Y})
		if math.Abs(p.x-0.5) > 1e-8 || math.Abs(math.Abs(p.y)-math.Sqrt(.75)) > 1e-8 {
			t.Fatal(p)
		}
	}
}

func TestDeclaredDomains(t *testing.T) {
	defs := definitions{}
	call := defs.register("f(x+1)")
	defs.register(`f : (-pi, 1] -> \mathbb{R}, f(t)=t`)
	eq, err := call.compile(defs)
	if err != nil || eq.explicit(0) != 1 || !math.IsNaN(eq.explicit(.1)) || !math.IsNaN(eq.explicit(-math.Pi-1)) {
		t.Fatalf("forward call lost its domain: %v", err)
	}
	for _, s := range []string{`f : [2,1] -> ℝ, f(x)=x`, `f : [0,1] -> R, f(x)=x`, `f : [0,1] -> ℝ, g(x)=x`, `f : [0,x] -> ℝ, f(x)=x`} {
		d := definitions{}
		if _, err := d.register(s).compile(d); err == nil {
			t.Errorf("accepted %s", s)
		}
	}
	for _, s := range []string{`R : \mathbb{R} -> ℝ, R(x)=x`, `f : (-∞, 0] -> ℝ, f(y)=y`, `f(x)=x`} {
		d := definitions{}
		if _, err := d.register(s).compile(d); err != nil {
			t.Errorf("%s: %v", s, err)
		}
	}
}
