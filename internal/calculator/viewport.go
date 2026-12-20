package calculator

import (
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
)

// Sample beyond the screen so the next drag has curves ready to display.
const padding = 256
const gridPixels = 32
const zoomLimit = 10

type viewport struct {
	CenterX, CenterY int64
	Width, Height    int
	Zoom             float64
}

func readViewport(r *http.Request) viewport {
	center := func(key string) int64 {
		n, _ := strconv.ParseInt(r.PostForm.Get(key), 10, 64)
		return max(-1<<48, min(1<<48, n))
	}
	dimension := func(key string, fallback int) int {
		n, err := strconv.Atoi(r.PostForm.Get(key))
		if err != nil || n < 1 {
			n = fallback
		}
		return min(16384, n) + 2*padding
	}
	zoom, err := strconv.ParseFloat(r.PostForm.Get("zoom"), 64)
	if err != nil || math.IsNaN(zoom) || math.IsInf(zoom, 0) {
		zoom = 0
	}
	return viewport{
		CenterX: center("cx"), CenterY: center("cy"),
		Width: dimension("width", 960), Height: dimension("height", 640),
		Zoom: max(-zoomLimit, min(zoomLimit, zoom)),
	}
}

// Use whole-pixel grid tiles between powers of two so labels, curves and
// the repeating CSS background stay aligned across the viewport.
func (v viewport) gridSpacing() int64 {
	return int64(math.Round(gridPixels * math.Exp2(v.Zoom-math.Floor(v.Zoom))))
}

func (v viewport) scale() float64 {
	return math.Ldexp(float64(v.gridSpacing()), int(math.Floor(v.Zoom)))
}

func (v viewport) OriginX() int64 { return int64(v.Width/2) - v.CenterX }
func (v viewport) OriginY() int64 { return int64(v.Height/2) - v.CenterY }

type tick struct {
	Position int64
	Value    float64
}

func (v viewport) ticks(origin int64, length int, direction int64) []tick {
	step := 5 * v.gridSpacing()
	var result []tick
	for p := (origin%step + step) % step; p < int64(length); p += step {
		result = append(result, tick{p, float64(direction*(p-origin)) / v.scale()})
	}
	return result
}

func (v viewport) XTicks() []tick { return v.ticks(v.OriginX(), v.Width, 1) }
func (v viewport) YTicks() []tick { return v.ticks(v.OriginY(), v.Height, -1) }

// Keep coordinate labels in view even when the corresponding axis is offscreen.
func (v viewport) LabelX() int64 {
	return max(padding+8, min(int64(v.Width)-padding-56, v.OriginX()+6))
}
func (v viewport) LabelY() int64 {
	return max(padding+16, min(int64(v.Height)-padding-8, v.OriginY()+16))
}

// Sample on the pixel grid, including the precise interval endpoints even if
// the whole interval fits between two pixels.
func (v viewport) parameters(sideways bool, domains ...*interval) []float64 {
	scale := v.scale()
	lo, hi := -float64(v.OriginX())/scale, float64(int64(v.Width)-v.OriginX())/scale
	if sideways {
		lo, hi = float64(v.OriginY()-int64(v.Height))/scale, float64(v.OriginY())/scale
	}
	for _, d := range domains {
		if d == nil {
			continue
		}
		a, b := d.lo, d.hi
		if !d.leftClosed {
			a = math.Nextafter(a, math.Inf(1))
		}
		if !d.rightClosed {
			b = math.Nextafter(b, math.Inf(-1))
		}
		lo, hi = max(lo, a), min(hi, b)
	}
	if lo > hi {
		return nil
	}
	ts := []float64{lo}
	for i := math.Floor(lo*scale) + 1; i < hi*scale; i++ {
		ts = append(ts, i/scale)
	}
	if lo < hi {
		ts = append(ts, hi)
	}
	return ts
}

func (v viewport) pathFor(f function, sideways bool, domains ...*interval) string {
	scale := v.scale()
	limit, inputOrigin, outputOrigin := v.Height, v.OriginX(), v.OriginY()
	if sideways {
		limit, inputOrigin, outputOrigin, scale = v.Width, v.OriginY(), v.OriginX(), -scale
	}
	var path strings.Builder
	previous := math.NaN()
	var previousX float64
	for _, x := range v.parameters(sideways, domains...) {
		i := math.Round((float64(inputOrigin)+scale*x)*100) / 100
		y := float64(outputOrigin) - scale*f(x)
		// Keep a small margin for clipping at the edges of the viewport.
		if math.IsNaN(y) || y < -1024 || y > float64(limit)+1024 {
			previous = math.NaN()
			continue
		}
		cmd := "M"
		if !math.IsNaN(previous) {
			// A sharp nonlinear jump often indicates a pole between samples.
			mid := float64(outputOrigin) - scale*f((x+previousX)/2)
			if math.Abs(mid-(previous+y)/2) < 8 {
				cmd = "L"
			}
		}
		if sideways {
			fmt.Fprintf(&path, "%s%.2f %g", cmd, y, i)
		} else {
			fmt.Fprintf(&path, "%s%g %.2f", cmd, i, y)
		}
		previous = y
		previousX = x
	}
	return path.String()
}
