package calculator

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestCellForm(t *testing.T) {
	form := url.Values{
		"declaration": {`g : [0,1) -> \mathbb{R}`, "", ""},
		"binding":     {"g(x) = x^2", "", "f(x) = x"},
	}
	req := httptest.NewRequest("POST", "/", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	calculator(w, req)
	page := w.Body.String()
	if w.Code != 200 || strings.Count(page, `<fieldset class="cell">`) != 3 ||
		strings.Count(page, `class="intersection"`) != 1 || !strings.Contains(page, `Intersection (0, 0)`) {
		t.Fatal("expected three editable cells and one domain-restricted intersection")
	}
}

func TestLegacyExpressionToCell(t *testing.T) {
	for _, input := range []string{`f : [0,1) -> \mathbb{R}, f(x) = x`, `f : [0,1) → ℝ, f(x) = x`, "x^2 + y^2 = 1"} {
		cells := legacyCells(input)
		if len(cells) != 1 || cells[0].expression() != input {
			t.Fatalf("did not preserve %q", input)
		}
	}
}

func TestHiddenCellKeepsDefinition(t *testing.T) {
	cells := []cell{
		{Binding: "g(x) = f'(x)"},
		{},
		{Declaration: "f : [0,2] -> ℝ", Binding: "f(x) = x^2", Hidden: true},
	}
	bounds := viewport{Width: 256, Height: 256}
	v := plotCells(cells, bounds)
	if len(v.Curves) != 2 || v.Curves[0].Path == "" || v.Curves[1].Path != "" ||
		len(v.Curves[1].Ends) != 0 || len(v.Intersections) != 0 {
		t.Fatal("expected only the dependent derivative to be drawn")
	}
	cells[2].Hidden = false
	v = plotCells(cells, bounds)
	if len(v.Intersections) != 2 || len(v.Curves[1].Ends) != 2 {
		t.Fatal("showing the definition should restore its endpoints and intersections")
	}
}
