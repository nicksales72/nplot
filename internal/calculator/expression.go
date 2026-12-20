package calculator

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

type function func(float64) float64
type field func(x, y float64) float64

type formula struct {
	*term
	usesX, usesY bool
	integral     *integral
}

var builtin = map[string]function{
	"sin": math.Sin, "cos": math.Cos, "tan": math.Tan,
	"abs": math.Abs, "sqrt": math.Sqrt, "exp": math.Exp,
	"ln": math.Log, "log": math.Log10,
}

var number = regexp.MustCompile(`^(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:[eE][+-]?[0-9]+)?`)
var name = regexp.MustCompile(`^[a-z]+`)
var differential = regexp.MustCompile(`^d([a-z]+)\s*/\s*d([a-z]+)`)

type parser struct {
	rest      string
	parameter string
	defs      definitions
	formula
}

func (defs definitions) parse(input, parameter string) (formula, error) {
	if integralStart.MatchString(strings.TrimSpace(input)) {
		return defs.parseIntegral(strings.TrimSpace(input), parameter)
	}
	p := parser{rest: strings.TrimSpace(input), parameter: parameter, defs: defs}
	var err error
	p.term, err = p.expression(1)
	if err == nil && p.rest != "" {
		err = fmt.Errorf("unexpected %q", p.rest)
	}
	if err == nil && p.cost > maxCost {
		err = fmt.Errorf("function composition is too large")
	}
	return p.formula, err
}

func (p *parser) take(token string) bool {
	if !strings.HasPrefix(p.rest, token) {
		return false
	}
	p.rest = strings.TrimSpace(p.rest[len(token):])
	return true
}

func (p *parser) expression(minPrecedence int) (*term, error) {
	left, err := p.atom()
	if err != nil {
		return nil, err
	}
	for p.rest != "" {
		op := p.rest[:1]
		precedence := 0
		implicit := false
		switch op {
		case "+", "-":
			precedence = 1
		case "*", "/":
			precedence = 2
		case "^":
			precedence = 3
		default:
			// Juxtaposition: 2x, 2sin(x), (x+1)(x-1).
			if op == "(" || name.MatchString(p.rest) {
				op, precedence, implicit = "*", 2, true
			}
		}
		if precedence < minPrecedence {
			break
		}
		if !implicit {
			p.take(op)
		}
		next := precedence + 1
		if op == "^" {
			next = precedence // Exponents associate to the right.
		}
		right, err := p.expression(next)
		if err != nil {
			return nil, err
		}
		left = binary(op, left, right)
	}
	return left, nil
}

func combine(op string, a, b field) field {
	switch op {
	case "+":
		return func(x, y float64) float64 { return a(x, y) + b(x, y) }
	case "-":
		return func(x, y float64) float64 { return a(x, y) - b(x, y) }
	case "*":
		return func(x, y float64) float64 { return a(x, y) * b(x, y) }
	case "/":
		return func(x, y float64) float64 { return a(x, y) / b(x, y) }
	default:
		return func(x, y float64) float64 {
			base, exponent := a(x, y), b(x, y)
			if math.IsNaN(base) || math.IsNaN(exponent) {
				return math.NaN()
			}
			return math.Pow(base, exponent)
		}
	}
}

func (p *parser) atom() (*term, error) {
	if p.take("-") {
		f, err := p.expression(3)
		if err != nil {
			return nil, err
		}
		return binary("*", constant(-1), f), nil
	}
	if p.take("+") {
		return p.expression(3)
	}
	if p.take("(") {
		return p.parenthesized()
	}
	if token := number.FindString(p.rest); token != "" {
		p.take(token)
		n, err := strconv.ParseFloat(token, 64)
		return constant(n), err
	}
	if match := differential.FindStringSubmatch(p.rest); match != nil {
		p.take(match[0])
		arg := p.variable(match[2])
		if arg == nil {
			return nil, fmt.Errorf("unknown differentiation variable %q", match[2])
		}
		return p.apply(match[1], 1, arg)
	}
	token := name.FindString(p.rest)
	if token == "" {
		return nil, fmt.Errorf("expected a number, variable, or parenthesized expression")
	}
	p.take(token)
	order := 0
	for p.take("'") || p.take("′") || p.take("’") {
		order++
	}
	if p.take("(") {
		arg, err := p.parenthesized()
		if err != nil {
			return nil, err
		}
		return p.apply(token, order, arg)
	}
	if order > 0 {
		return nil, fmt.Errorf("give the derivative an argument, such as %s'(x)", token)
	}
	if v := p.variable(token); v != nil {
		return v, nil
	}
	switch token {
	case "pi":
		return constant(math.Pi), nil
	case "e":
		return constant(math.E), nil
	}
	if builtin[token] != nil || p.defs[token] != nil {
		return nil, fmt.Errorf("use %s(...)", token)
	}
	return nil, fmt.Errorf("unknown name %q", token)
}

func argument() *term {
	return &term{eval: func(x, y float64) float64 { return x }, cost: 1, differentiate: func() *term { return constant(1) }}
}

func (p *parser) variable(token string) *term {
	if token == p.parameter || (p.parameter == "" && token == "x") {
		p.usesX = true
		return argument()
	}
	if token == "y" && p.parameter == "" {
		p.usesY = true
		return &term{eval: func(x, y float64) float64 { return y }, cost: 1}
	}
	return nil
}

func (p *parser) apply(name string, order int, arg *term) (*term, error) {
	var body *term
	if builtin[name] != nil {
		if order == 0 {
			return builtinCall(name, arg), nil
		}
		body = builtinCall(name, argument())
	} else {
		f, err := p.defs.resolve(name)
		if err != nil {
			return nil, err
		}
		body = f.term
	}
	for i := 0; i < order; i++ {
		source := body
		body = guarded(source.slope(), func(x, y float64) bool { return finite(source.eval(x, y)) }, source.cost)
		if body.cost > maxCost {
			return nil, fmt.Errorf("derivative is too large")
		}
	}
	return call(body, arg), nil
}

func (p *parser) parenthesized() (*term, error) {
	f, err := p.expression(1)
	if err == nil && !p.take(")") {
		return nil, fmt.Errorf("missing closing parenthesis")
	}
	return f, err
}
