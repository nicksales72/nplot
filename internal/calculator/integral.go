package calculator

import (
	"fmt"
	"math"
	"regexp"
	"strings"
)

var integralStart = regexp.MustCompile(`^(?:\\?int|∫)\s*_`)
var integralSyntax = regexp.MustCompile(`^(?:\\?int|∫)\s*_\s*\{([^{}]+)\}\s*\^\s*\{([^{}]+)\}\s*(.+?)\s*\bd([a-z]+)$`)

type integral struct {
	lo, hi *term
	body   *term
}

func (defs definitions) parseIntegral(input, parameter string) (formula, error) {
	m := integralSyntax.FindStringSubmatch(input)
	if m == nil {
		return formula{}, fmt.Errorf("use int_{lower}^{upper} f(t) dt")
	}
	lower, err := defs.parse(m[1], parameter)
	if err != nil {
		return formula{}, err
	}
	upper, err := defs.parse(m[2], parameter)
	if err != nil {
		return formula{}, err
	}
	body, err := defs.parse(m[3], m[4])
	if err != nil {
		return formula{}, err
	}
	in := &integral{lo: lower.term, hi: upper.term, body: body.term}
	cost := lower.cost + upper.cost + 15*body.cost
	if cost > maxCost {
		return formula{}, fmt.Errorf("integral is too large")
	}
	// Plotting and intersection detection often request exactly the same limits.
	// This cache and evaluation budget live only for this expression and request.
	cache := make(map[[2]float64]float64)
	budget := 2_000_000
	value := func(x, y float64) float64 {
		a, b := lower.eval(x, y), upper.eval(x, y)
		if !finite(a) || !finite(b) {
			return math.NaN()
		}
		key := [2]float64{a, b}
		if n, ok := cache[key]; ok {
			return n
		}
		n := quadrature(func(t float64) float64 { return body.eval(t, 0) }, a, b, &budget)
		if len(cache) < 65536 {
			cache[key] = n
		}
		return n
	}
	result := &term{eval: value, cost: cost, differentiate: func() *term {
		// Fundamental theorem of calculus with the chain rule for both bounds.
		return binary("-", product(call(body.term, upper.term), upper.slope()), product(call(body.term, lower.term), lower.slope()))
	}}
	return formula{term: result, usesX: lower.usesX || upper.usesX, usesY: lower.usesY || upper.usesY, integral: in}, nil
}

// Embedded Gauss (7) and Kronrod (15) rules. The Gauss nodes are the
// odd-indexed Kronrod nodes and the center, so both estimates share samples.
var nodes = [...]float64{.9914553711208126, .9491079123427585, .8648644233597691, .7415311855993945, .5860872354676911, .4058451513773972, .2077849550078985}
var kronrod = [...]float64{.02293532201052922, .06309209262997855, .1047900103222502, .1406532597155259, .1690047266392679, .1903505780647854, .2044329400752989, .2094821410847278}
var gauss = [...]float64{.1294849661688697, .2797053914892766, .3818300505051189, .4179591836734694}

func quadrature(f function, a, b float64, budget *int) float64 {
	if a == b {
		return 0
	}
	const tolerance = 1e-9
	remaining := 4095
	var integrate func(float64, float64, float64, int) float64
	integrate = func(lo, hi, absTol float64, depth int) float64 {
		if *budget < 15 || remaining < 15 {
			return math.NaN()
		}
		*budget -= 15
		remaining -= 15
		half, mid := (hi-lo)/2, lo+(hi-lo)/2
		center := f(mid)
		k, g := kronrod[7]*center, gauss[3]*center
		for i, node := range nodes {
			pair := f(mid-half*node) + f(mid+half*node)
			k += kronrod[i] * pair
			if i%2 == 1 {
				g += gauss[i/2] * pair
			}
		}
		result := half * k
		if !finite(result) {
			return math.NaN()
		}
		if math.Abs(half*(k-g)) <= absTol+tolerance*math.Abs(result) {
			return result
		}
		if depth == 0 || mid == lo || mid == hi {
			return math.NaN()
		}
		left := integrate(lo, mid, absTol/2, depth-1)
		if !finite(left) {
			return math.NaN()
		}
		return left + integrate(mid, hi, absTol/2, depth-1)
	}
	return integrate(a, b, tolerance, 36)
}

// Close the integrand's graph against y=0, including subpixel endpoints.
func (v viewport) areaPath(in *integral, a, b float64) string {
	if !finite(a) || !finite(b) || a == b {
		return ""
	}
	d := interval{lo: min(a, b), hi: max(a, b), leftClosed: true, rightClosed: true}
	var path strings.Builder
	baseline := float64(v.OriginY())
	var last float64
	for _, t := range v.parameters(false, &d) {
		value := in.body.eval(t, 0)
		// An open endpoint does not change the integral. Use its one-sided
		// sample for the fill without extending the integrand's domain.
		if !finite(value) && (t == d.lo || t == d.hi) {
			interior := d.hi
			if t == d.hi {
				interior = d.lo
			}
			value = in.body.eval(math.Nextafter(t, interior), 0)
		}
		if !finite(value) {
			return ""
		}
		x := float64(v.OriginX()) + t*v.scale()
		if path.Len() == 0 {
			fmt.Fprintf(&path, "M%.3f %.3f", x, baseline)
		}
		fmt.Fprintf(&path, "L%.3f %.3f", x, baseline-value*v.scale())
		last = x
	}
	if path.Len() > 0 {
		fmt.Fprintf(&path, "L%.3f %.3fZ", last, baseline)
	}
	return path.String()
}
