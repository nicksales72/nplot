package calculator

import "math"

// Keep the fast value evaluator for plotting, and build a derivative evaluator
// only when a cell requests one. Nodes are shared within a single plot request.
type term struct {
	eval          field
	cost          int
	literal       bool
	differentiate func() *term
	derivative    *term
}

const maxCost = 1024

func constant(n float64) *term {
	return &term{eval: func(float64, float64) float64 { return n }, cost: 1, literal: true}
}

func (t *term) is(n float64) bool { return t.literal && t.eval(0, 0) == n }

func (t *term) slope() *term {
	if t.derivative == nil {
		if t.differentiate == nil {
			t.derivative = constant(0)
		} else {
			t.derivative = t.differentiate()
		}
	}
	return t.derivative
}

func binary(op string, a, b *term) *term {
	eval := combine(op, a.eval, b.eval)
	if a.literal && b.literal {
		return constant(eval(0, 0))
	}
	return &term{eval: eval, cost: min(maxCost+1, 1+a.cost+b.cost), differentiate: func() *term {
		da, db := a.slope(), b.slope()
		switch op {
		case "+", "-":
			return binary(op, da, db)
		case "*":
			return binary("+", product(da, b), product(a, db))
		case "/":
			if db.is(0) {
				return binary("/", da, b)
			}
			return binary("/", binary("-", product(da, b), product(a, db)), binary("^", b, constant(2)))
		default: // a^b; avoid log(a) for constant exponents and negative bases.
			if db.is(0) {
				if b.is(0) {
					return constant(0)
				}
				if b.is(1) {
					return da
				}
				return product(product(b, binary("^", a, binary("-", b, constant(1)))), da)
			}
			return product(binary("^", a, b), binary("+", product(db, builtinCall("ln", a)), binary("/", product(b, da), a)))
		}
	}}
}

// Simplify products in the generated derivative, not in the input expression.
func product(a, b *term) *term {
	if a.is(0) || b.is(0) {
		return constant(0)
	}
	if a.is(1) {
		return b
	}
	if b.is(1) {
		return a
	}
	return binary("*", a, b)
}

func builtinCall(name string, a *term) *term {
	fn := builtin[name]
	if a.literal {
		return constant(fn(a.eval(0, 0)))
	}
	return &term{eval: func(x, y float64) float64 { return fn(a.eval(x, y)) }, cost: 1 + a.cost, differentiate: func() *term {
		var rate *term
		switch name {
		case "sin":
			rate = builtinCall("cos", a)
		case "cos":
			rate = product(constant(-1), builtinCall("sin", a))
		case "tan":
			rate = binary("/", constant(1), binary("^", builtinCall("cos", a), constant(2)))
		case "sqrt":
			rate = binary("/", constant(.5), builtinCall("sqrt", a))
		case "abs":
			rate = binary("/", a, builtinCall("abs", a))
		case "exp":
			rate = builtinCall("exp", a)
		case "ln":
			rate = binary("/", constant(1), a)
		case "log":
			rate = binary("/", constant(1/math.Ln10), a)
		}
		return product(rate, a.slope())
	}}
}

func call(body, arg *term) *term {
	return &term{eval: func(x, y float64) float64 {
		t := arg.eval(x, y)
		if !finite(t) {
			return math.NaN()
		}
		return body.eval(t, 0)
	}, cost: min(maxCost+1, body.cost+arg.cost+1), differentiate: func() *term {
		return product(call(body.slope(), arg), arg.slope())
	}}
}

// Carry domain exclusions through differentiation, even when the resulting
// formula alone would be defined there (e.g. the derivative of ln(x)).
func guarded(body *term, allowed func(x, y float64) bool, checkCost int) *term {
	return &term{eval: func(x, y float64) float64 {
		if !allowed(x, y) {
			return math.NaN()
		}
		return body.eval(x, y)
	}, cost: min(maxCost+1, body.cost+checkCost), differentiate: func() *term {
		return guarded(body.slope(), allowed, checkCost)
	}}
}
