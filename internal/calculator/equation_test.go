package calculator

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestFunctionBindings(t *testing.T) {
	defs := definitions{}
	call := defs.register("x(x) + x")
	named := defs.register("x(t) = g(t + 1)")
	defs.register("g(x) = x^2")
	for _, tc := range []struct {
		s    statement
		want float64
	}{{call, 11}, {named, 9}, {defs.register("x"), 2}} {
		eq, err := tc.s.compile(defs)
		if err != nil || eq.sideways || eq.explicit(2) != tc.want {
			t.Fatalf("incorrect binding for %s: %v", tc.s.left, err)
		}
	}
}

func TestInvalidDefinitionsStayLocal(t *testing.T) {
	for _, input := range []string{
		"x(x)", "g(x)=f(x)\nf(x)=g(x)", "f(x)=x\nf(t)=2t", "f(t)=x",
	} {
		v := plot(input+"\nx+1", viewport{Width: 128, Height: 128})
		for _, c := range v.Curves[:len(v.Curves)-1] {
			if c.Error == "" {
				t.Errorf("missing error for %s", c.Input)
			}
		}
		if v.Curves[len(v.Curves)-1].Path == "" {
			t.Errorf("invalid definition hid unrelated curve: %s", input)
		}
	}
}

func TestSidewaysAndImplicitPlots(t *testing.T) {
	bounds := viewport{Width: 160, Height: 160, CenterX: 8, CenterY: -4, Zoom: 1}
	v := plot("x = y^2\nh(y) = y^2\ny^2\nx^2 + y^2 = 1", bounds)
	// At y=1 (screen row 20), the sideways parabola has x=1 (column 136).
	for _, c := range v.Curves[:3] {
		if !strings.Contains(c.Path, "L136.00 20") {
			t.Errorf("missing (1,1) on %s", c.Input)
		}
	}
	for _, point := range []string{"136.00 84.00", "8.00 84.00", "72.00 20.00", "72.00 148.00"} {
		if !strings.Contains(v.Curves[3].Path, point) {
			t.Errorf("missing circle intercept %s", point)
		}
	}
}

func TestEquationFragment(t *testing.T) {
	values := url.Values{"expressions": {"g(x)=x^2\ng(x)+y^2=1\nx(x)"}}
	req := httptest.NewRequest("POST", "/", strings.NewReader(values.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("HX-Request", "true")
	w := httptest.NewRecorder()
	calculator(w, req)
	html := w.Body.String()
	if w.Code != 200 || strings.Count(html, `stroke-width="2.4"`) != 2 || !strings.Contains(html, "undefined function x(...)") {
		t.Fatal("expected two plotted curves and an undefined-call error in the fragment")
	}
}
