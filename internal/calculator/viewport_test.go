package calculator

import (
	"fmt"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
)

func TestZoomedCoordinates(t *testing.T) {
	for _, tc := range []struct {
		zoom          string
		oneUnitPixels int64
		nextLabel     float64
	}{{"1", 64, 2.5}, {"-1", 16, 10}, {"0.125", 35, 5}} {
		req := httptest.NewRequest("POST", "/", nil)
		req.PostForm = url.Values{"zoom": {tc.zoom}}
		v := readViewport(req)
		nextTick := v.OriginX() + int64(tc.nextLabel*float64(tc.oneUnitPixels))
		if !slices.Contains(v.XTicks(), tick{nextTick, tc.nextLabel}) {
			t.Errorf("zoom %s: incorrect x-axis labels", tc.zoom)
		}
		// A horizontal line y=1 should be one scaled unit above the x-axis.
		path := v.pathFor(func(float64) float64 { return 1 }, false)
		want := fmt.Sprintf("M0 %d.00L", v.OriginY()-tc.oneUnitPixels)
		if !strings.HasPrefix(path, want) {
			t.Errorf("zoom %s: expected curve to start with %q", tc.zoom, want)
		}
	}
}

func TestFarFromOrigin(t *testing.T) {
	// Center on (1000000, 1000000), where y=x should cross the screen center.
	req := httptest.NewRequest("POST", "/", nil)
	req.PostForm = url.Values{
		"cx": {"32000000"}, "cy": {"-32000000"},
		"width": {"800"}, "height": {"600"},
	}
	v := readViewport(req)
	path := v.pathFor(func(x float64) float64 { return x }, false)
	if !strings.Contains(path, "L656 556.00") {
		t.Error("panned diagonal does not cross the center of the padded viewport")
	}
	if !slices.Contains(v.XTicks(), tick{656, 1000000}) ||
		!slices.Contains(v.YTicks(), tick{556, 1000000}) {
		t.Error("axis labels do not match the new coordinates")
	}
}
