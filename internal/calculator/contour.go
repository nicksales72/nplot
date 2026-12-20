package calculator

import (
	"fmt"
	"math"
	"strings"
)

type point struct{ x, y float64 }

// Marching squares traces the zero set of left(x,y) - right(x,y). Cache two
// sample rows and limit the number of cells for unusually large viewports.
func (v viewport) contour(f field, segments *[]segment) string {
	step := max(4, int(math.Ceil(math.Sqrt(float64(v.Width*v.Height)/180000))))
	cols := (v.Width+step-1)/step + 1
	scale := v.scale()
	ox, oy := float64(v.OriginX()), float64(v.OriginY())
	value := func(p point) float64 { return f((p.x-ox)/scale, (oy-p.y)/scale) }
	sample := func(row []float64, y int) {
		for i := range row {
			row[i] = value(point{float64(i * step), float64(y)})
		}
	}
	top, bottom := make([]float64, cols), make([]float64, cols)
	sample(top, 0)
	var path strings.Builder
	drawSegment := func(a, b point) {
		*segments = append(*segments, segment{a, b})
		fmt.Fprintf(&path, "M%.2f %.2fL%.2f %.2f", a.x, a.y, b.x, b.y)
	}
	for y := 0; y < v.Height; y += step {
		sample(bottom, y+step)
		for i := 0; i < cols-1; i++ {
			z := [4]float64{top[i], top[i+1], bottom[i+1], bottom[i]}
			if (z[0] < 0) == (z[1] < 0) && (z[0] < 0) == (z[2] < 0) && (z[0] < 0) == (z[3] < 0) {
				continue
			}
			x := i * step
			corners := [4]point{
				{float64(x), float64(y)}, {float64(x + step), float64(y)},
				{float64(x + step), float64(y + step)}, {float64(x), float64(y + step)},
			}
			var hits [4]point
			n := 0
			valid := true
			for a, za := range z {
				b := (a + 1) % 4
				zb := z[b]
				if math.IsNaN(za) || math.IsInf(za, 0) {
					valid = false
					break
				}
				if (za < 0) == (zb < 0) {
					continue
				}
				t := za / (za - zb)
				p, q := corners[a], corners[b]
				hit := point{p.x + t*(q.x-p.x), p.y + t*(q.y-p.y)}
				// A pole can also change sign. Require the interpolated sample
				// to move closer to zero before accepting this crossing.
				residual := math.Abs(value(hit))
				if residual != 0 && !(residual < min(math.Abs(za), math.Abs(zb))) {
					valid = false
					break
				}
				hits[n] = hit
				n++
			}
			if !valid {
				continue
			}
			switch n {
			case 2:
				drawSegment(hits[0], hits[1])
			case 4:
				// In a saddle cell the center selects which corners to connect around.
				center := point{float64(x) + float64(step)/2, float64(y) + float64(step)/2}
				if (value(center) < 0) == (z[0] < 0) {
					drawSegment(hits[0], hits[1])
					drawSegment(hits[2], hits[3])
				} else {
					drawSegment(hits[0], hits[3])
					drawSegment(hits[1], hits[2])
				}
			}
		}
		top, bottom = bottom, top
	}
	return path.String()
}
