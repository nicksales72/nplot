package calculator

import (
	"fmt"
	"regexp"
	"strings"
)

var signature = regexp.MustCompile(`^([a-z]+)\s*\(\s*([a-z]+)\s*\)$`)

type definition struct {
	parameter, body string
	compiling       bool
	result          formula
	err             error
	domain          *interval
}

type definitions map[string]*definition

func (defs definitions) resolve(name string) (formula, error) {
	d := defs[name]
	if d == nil {
		return formula{}, fmt.Errorf("undefined function %s(...)", name)
	}
	if d.compiling {
		return formula{}, fmt.Errorf("circular definition of %s(...)", name)
	}
	if d.result.term == nil && d.err == nil {
		d.compiling = true
		d.result, d.err = defs.parse(d.body, d.parameter)
		if d.err == nil && d.domain != nil {
			d.result.term = guarded(d.result.term, func(t, y float64) bool { return d.domain.contains(t) }, 1)
		}
		d.compiling = false
	}
	return d.result, d.err
}

type statement struct {
	left, right string
	equality    bool
	name        string
	err         error
}

// Register signatures first so a function can be called above its definition.
func (defs definitions) register(line string) statement {
	if len(line) > 256 {
		return statement{err: fmt.Errorf("Use at most 256 bytes per expression.")}
	}
	var declared string
	var domain *interval
	if n, spec, ok := strings.Cut(line, ":"); ok {
		declared = strings.ToLower(strings.TrimSpace(n))
		input, rest, arrow := strings.Cut(strings.Replace(spec, "→", "->", 1), "->")
		output, body, comma := strings.Cut(rest, ",")
		if declared == "" || !arrow || !comma || !realSet(strings.TrimSpace(output)) {
			return statement{err: fmt.Errorf(`use f : [a,b] -> \mathbb{R}, f(x) = ...`)}
		}
		var err error
		domain, err = parseDomain(input)
		if err != nil {
			return statement{err: err}
		}
		line = body
	}
	left, right, eq := strings.Cut(strings.ToLower(line), "=")
	s := statement{left: strings.TrimSpace(left), right: strings.TrimSpace(right), equality: eq}
	if eq {
		match := signature.FindStringSubmatch(s.left)
		if match != nil && builtin[match[1]] == nil {
			s.name = match[1]
			if declared != "" && declared != s.name {
				return statement{err: fmt.Errorf("domain declaration must name %s", s.name)}
			}
			if d := defs[s.name]; d != nil {
				d.err = fmt.Errorf("multiple definitions of %s(...)", s.name)
			} else {
				defs[s.name] = &definition{parameter: match[2], body: s.right, domain: domain}
			}
		}
	}
	if declared != "" && s.name == "" {
		s.err = fmt.Errorf("expected a function definition after the declaration")
	}
	return s
}

type equation struct {
	explicit function
	sideways bool
	implicit field
	domain   *interval
	integral *integral
}

func explicit(f formula, sideways bool) equation {
	if sideways {
		return equation{sideways: true, integral: f.integral, explicit: func(y float64) float64 { return f.eval(0, y) }}
	}
	return equation{integral: f.integral, explicit: func(x float64) float64 { return f.eval(x, 0) }}
}

func (s statement) compile(defs definitions) (equation, error) {
	if s.err != nil {
		return equation{}, s.err
	}
	if s.name != "" {
		body, err := defs.resolve(s.name)
		if err != nil {
			return equation{}, err
		}
		// A definition's bound argument always occupies the first evaluator slot.
		d := defs[s.name]
		return equation{explicit: func(t float64) float64 { return body.eval(t, 0) }, sideways: d.parameter == "y", domain: d.domain, integral: body.integral}, nil
	}
	left, err := defs.parse(s.left, "")
	if err != nil {
		return equation{}, err
	}
	if !s.equality {
		if left.usesX && left.usesY {
			return equation{}, fmt.Errorf("use an equation for expressions containing both x and y")
		}
		return explicit(left, left.usesY), nil
	}
	right, err := defs.parse(s.right, "")
	if err != nil {
		return equation{}, err
	}
	switch {
	case s.left == "y" && !right.usesY:
		return explicit(right, false), nil
	case s.left == "x" && !right.usesX:
		return explicit(right, true), nil
	case s.right == "y" && !left.usesY:
		return explicit(left, false), nil
	case s.right == "x" && !left.usesX:
		return explicit(left, true), nil
	default:
		return equation{implicit: combine("-", left.eval, right.eval)}, nil
	}
}
