package calculator

import (
	"fmt"
	"math"
)

type segment [2]point
type plottedEquation struct {
	equation
	segments []segment // implicit contour, in SVG pixels
}
type marker struct {
	X, Y  float64
	Label string
}
type endpoint struct {
	X, Y   float64
	Closed bool
}

func (eq equation) at(t float64) point {
	if eq.sideways {
		return point{eq.explicit(t), t}
	}
	return point{t, eq.explicit(t)}
}

func (eq equation) residual(p point) float64 {
	if !finite(p.x) || !finite(p.y) {
		return math.NaN()
	}
	if eq.implicit != nil {
		return eq.implicit(p.x, p.y)
	}
	if eq.sideways {
		return p.x - eq.explicit(p.y)
	}
	return p.y - eq.explicit(p.x)
}

func (v viewport) pixel(p point) point {
	return point{float64(v.OriginX()) + p.x*v.scale(), float64(v.OriginY()) - p.y*v.scale()}
}
func (v viewport) world(p point) point {
	return point{(p.x - float64(v.OriginX())) / v.scale(), (float64(v.OriginY()) - p.y) / v.scale()}
}
func (v viewport) visible(p point) bool {
	return p.x >= 0 && p.y >= 0 && p.x <= float64(v.Width) && p.y <= float64(v.Height)
}

func (v viewport) endpoints(eq equation) []endpoint {
	d := eq.domain
	if d == nil {
		return nil
	}
	var ends []endpoint
	for i, t := range []float64{d.lo, d.hi} {
		closed, interior := d.leftClosed, d.hi
		if i == 1 {
			closed, interior = d.rightClosed, d.lo
		}
		if !finite(t) || i == 1 && d.lo == d.hi {
			continue
		}
		arg := t
		if !closed {
			arg = math.Nextafter(t, interior)
		}
		if !d.contains(arg) {
			continue
		}
		p := v.pixel(eq.at(arg))
		if v.visible(p) {
			ends = append(ends, endpoint{p.x, p.y, closed})
		}
	}
	return ends
}

func (v viewport) intersections(graphs []plottedEquation) []marker {
	var dots []marker
	seen := map[[2]int64]bool{}
	add := func(p point) {
		pos := v.pixel(p)
		if !v.visible(pos) {
			return
		}
		key := [2]int64{int64(math.Round(pos.x * 1000)), int64(math.Round(pos.y * 1000))}
		if seen[key] {
			return
		}
		seen[key] = true
		dots = append(dots, marker{pos.x, pos.y, fmt.Sprintf("(%.10g, %.10g)", p.x+0, p.y+0)})
	}
	for i, a := range graphs {
		for _, b := range graphs[:i] {
			switch {
			case b.explicit != nil && (a.explicit == nil || b.domain != nil && a.domain == nil):
				v.explicitIntersections(b.equation, a.equation, add)
			case a.explicit != nil:
				v.explicitIntersections(a.equation, b.equation, add)
			default:
				v.implicitIntersections(a, b, add)
			}
		}
	}
	return dots
}

// For an explicit curve the second equation becomes a scalar function along
// the first. Bracket crossings and also inspect local minima for tangencies.
func (v viewport) explicitIntersections(a, b equation, add func(point)) {
	var other *interval
	if b.explicit != nil && a.sideways == b.sideways {
		other = b.domain
	}
	ts := v.parameters(a.sideways, a.domain, other)
	res := func(t float64) float64 { return b.residual(a.at(t)) }
	values := make([]float64, len(ts))
	for i, t := range ts {
		values[i] = res(t)
	}
	for i, t := range ts {
		z := values[i]
		if !finite(z) {
			continue
		}
		if z == 0 {
			if a.domain.atOpenEdge(t) || other.atOpenEdge(t) {
				continue
			}
			// A run of zeros is an overlap, not a set of isolated dots.
			if (i == 0 || values[i-1] != 0) && (i+1 == len(ts) || values[i+1] != 0) {
				add(a.at(t))
			}
			continue
		}
		if i > 0 && finite(values[i-1]) && values[i-1] != 0 && math.Signbit(values[i-1]) != math.Signbit(z) {
			if root, ok := crossing(res, ts[i-1], t, values[i-1], z); ok {
				add(a.at(root))
			}
		}
		if i == 0 || i+1 == len(ts) {
			continue
		}
		l, r := values[i-1], values[i+1]
		if !finite(l) || !finite(r) || math.Signbit(l) != math.Signbit(z) || math.Signbit(r) != math.Signbit(z) {
			continue
		}
		if math.Abs(z) <= math.Abs(l) && math.Abs(z) < math.Abs(r) {
			lo, hi := ts[i-1], ts[i+1]
			for j := 0; j < 70; j++ {
				a, b := lo+(hi-lo)/3, hi-(hi-lo)/3
				if math.Abs(res(a)) < math.Abs(res(b)) {
					hi = b
				} else {
					lo = a
				}
			}
			root := (lo + hi) / 2
			if math.Abs(res(root)) < min(math.Abs(l), math.Abs(r))*1e-12 {
				add(a.at(root))
			}
		}
	}
}

func crossing(f function, lo, hi, left, right float64) (float64, bool) {
	for i := 0; i < 56; i++ {
		mid := (lo + hi) / 2
		if mid == lo || mid == hi {
			break
		}
		z := f(mid)
		if !finite(z) {
			return 0, false
		}
		if z == 0 {
			return mid, true
		}
		if math.Signbit(z) == math.Signbit(left) {
			lo = mid
		} else {
			hi = mid
		}
	}
	root := (lo + hi) / 2
	return root, math.Abs(f(root)) < max(math.Abs(left), math.Abs(right))*1e-8
}

// Locate crossings along an existing contour, then refine against both
// original equations rather than reporting an intersection of SVG chords.
func (v viewport) implicitIntersections(a, b plottedEquation, add func(point)) {
	for _, s := range a.segments {
		p, q := v.world(s[0]), v.world(s[1])
		l, r := b.implicit(p.x, p.y), b.implicit(q.x, q.y)
		if !finite(l) || !finite(r) || l == r || l*r > 0 {
			continue
		}
		t := l / (l - r)
		seed := point{p.x + t*(q.x-p.x), p.y + t*(q.y-p.y)}
		h := 0.001 / v.scale()
		cur := seed
		for i := 0; i < 12; i++ {
			f, g := a.implicit, b.implicit
			fv, gv := f(cur.x, cur.y), g(cur.x, cur.y)
			fx := (f(cur.x+h, cur.y) - f(cur.x-h, cur.y)) / (2 * h)
			fy := (f(cur.x, cur.y+h) - f(cur.x, cur.y-h)) / (2 * h)
			gx := (g(cur.x+h, cur.y) - g(cur.x-h, cur.y)) / (2 * h)
			gy := (g(cur.x, cur.y+h) - g(cur.x, cur.y-h)) / (2 * h)
			det := fx*gy - fy*gx
			if det == 0 || !finite(det) {
				break
			}
			dx, dy := (gy*fv-fy*gv)/det, (fx*gv-gx*fv)/det
			cur.x -= dx
			cur.y -= dy
			if !finite(cur.x) || !finite(cur.y) || math.Hypot(cur.x-seed.x, cur.y-seed.y)*v.scale() > 4 {
				break
			}
			if math.Hypot(dx, dy)*v.scale() < 1e-8 {
				add(cur)
				break
			}
		}
	}
}
