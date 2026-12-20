package calculator

import (
	"fmt"
	"math"
	"strings"
)

type interval struct {
	lo, hi                  float64
	leftClosed, rightClosed bool
}

func (d interval) contains(t float64) bool {
	return (t > d.lo || d.leftClosed && t == d.lo) && (t < d.hi || d.rightClosed && t == d.hi)
}

// Samples just inside an open endpoint draw the one-sided limit. A rounded
// zero there (for example the square of the smallest positive float) is not
// evidence for an intersection at the excluded endpoint.
func (d *interval) atOpenEdge(t float64) bool {
	return d != nil && (!d.leftClosed && t == math.Nextafter(d.lo, math.Inf(1)) ||
		!d.rightClosed && t == math.Nextafter(d.hi, math.Inf(-1)))
}

func realSet(s string) bool {
	return s == `\mathbb{R}` || s == "ℝ"
}

func bound(s string) (float64, error) {
	switch strings.TrimSpace(s) {
	case "-∞", `-\infty`:
		return math.Inf(-1), nil
	case "∞", "+∞", `\infty`, `+\infty`:
		return math.Inf(1), nil
	}
	f, err := definitions(nil).parse(strings.ToLower(s), "")
	if err == nil && !f.usesX && !f.usesY {
		if n := f.eval(0, 0); finite(n) {
			return n, nil
		}
	}
	return 0, fmt.Errorf("invalid interval bound %q", strings.TrimSpace(s))
}

func parseDomain(s string) (*interval, error) {
	s = strings.TrimSpace(s)
	if realSet(s) {
		return nil, nil
	}
	if len(s) < 3 || !strings.ContainsAny(s[:1], "[(") || !strings.ContainsAny(s[len(s)-1:], "])") {
		return nil, fmt.Errorf(`use an interval such as [0,1) or \mathbb{R}`)
	}
	left, right, ok := strings.Cut(s[1:len(s)-1], ",")
	if !ok {
		return nil, fmt.Errorf("an interval needs two bounds")
	}
	lo, err := bound(left)
	if err != nil {
		return nil, err
	}
	hi, err := bound(right)
	if err != nil {
		return nil, err
	}
	d := &interval{lo, hi, s[0] == '[', s[len(s)-1] == ']'}
	if lo > hi || math.IsInf(lo, 1) || math.IsInf(hi, -1) {
		return nil, fmt.Errorf("interval bounds are out of order")
	}
	if math.IsInf(lo, -1) && d.leftClosed || math.IsInf(hi, 1) && d.rightClosed {
		return nil, fmt.Errorf("use an open endpoint at infinity")
	}
	return d, nil
}

func finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
