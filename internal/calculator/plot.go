package calculator

import (
	"cmp"
	"strconv"
	"strings"
)

const maxCurves = 6

type curve struct {
	cell
	Input, Path, Error string
	AreaPath           string
	Ends               []endpoint
}

type view struct {
	viewport
	Cells         []cell
	CellLimit     int
	Curves        []curve
	Message       string
	Intersections []marker
}

type cell struct {
	Declaration, Binding string
	Hidden               bool
	ShowArea             bool
	AreaAt               string
}

func (c cell) expression() string {
	if strings.TrimSpace(c.Declaration) == "" {
		return c.Binding
	}
	return c.Declaration + ", " + c.Binding
}

func (c cell) AreaArgument() string { return cmp.Or(c.AreaAt, "1") }

// Keep older multiline form submissions editable in the new two-field editor.
func legacyCells(input string) []cell {
	var cells []cell
	for _, line := range strings.Split(input, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		c := cell{Binding: line}
		if _, afterColon, ok := strings.Cut(line, ":"); ok {
			_, afterArrow, ok := strings.Cut(strings.Replace(afterColon, "→", "->", 1), "->")
			if _, binding, comma := strings.Cut(afterArrow, ","); ok && comma {
				c.Declaration = strings.TrimSpace(line[:len(line)-len(binding)-1])
				c.Binding = strings.TrimSpace(binding)
			}
		}
		cells = append(cells, c)
	}
	return cells
}

func plot(input string, bounds viewport) view {
	return plotCells(legacyCells(input), bounds)
}

func plotCells(cells []cell, bounds viewport) view {
	v := view{viewport: bounds}
	defs := definitions{}
	var statements []statement
	for _, cell := range cells {
		line := strings.TrimSpace(cell.expression())
		if line == "" {
			continue
		}
		if len(v.Curves) == maxCurves {
			v.Message = "Only the first six expressions are shown."
			break
		}
		statements = append(statements, defs.register(line))
		v.Curves = append(v.Curves, curve{cell: cell, Input: line})
	}
	var graphs []plottedEquation
	for i, s := range statements {
		c := &v.Curves[i]
		eq, err := s.compile(defs)
		if err != nil {
			c.Error = err.Error()
			continue
		}
		if c.Hidden {
			continue
		}
		graph := plottedEquation{equation: eq}
		if eq.implicit != nil {
			c.Path = v.contour(eq.implicit, &graph.segments)
		} else {
			c.Path = v.pathFor(eq.explicit, eq.sideways, eq.domain)
			c.Ends = v.endpoints(eq)
			if in := eq.integral; in != nil && c.ShowArea {
				at, err := strconv.ParseFloat(c.AreaArgument(), 64)
				if err == nil && finite(at) && finite(eq.explicit(at)) {
					// Explicit limits use at most one variable, which may be x or y.
					c.AreaPath = v.areaPath(in, in.lo.eval(at, at), in.hi.eval(at, at))
				}
			}
		}
		graphs = append(graphs, graph)
	}
	v.Intersections = bounds.intersections(graphs)
	return v
}
