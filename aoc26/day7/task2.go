package main

import (
	"fmt"
	"math/cmplx"
	"slices"
	"strings"
)

type term struct {
	id   int
	coef complex128
}

type equation struct {
	terms []term
	value complex128
}

func task2(input string) string {
	ids := make(map[string]int, 1024)
	id := func(name string) int {
		if i, ok := ids[name]; ok {
			return i
		}

		ids[name] = len(ids)

		return len(ids) - 1
	}

	var pivots []*equation
	var order []int
	for line := range strings.SplitSeq(strings.TrimSpace(input), "\n") {
		eq := parseEquation(line, id)
		pivots = append(pivots, make([]*equation, len(ids)-len(pivots))...)
		for i := 0; i < len(eq.terms); {
			t := eq.terms[i]
			p := pivots[t.id]
			if p == nil {
				i++
				continue
			}

			eq.terms[i] = eq.terms[len(eq.terms)-1]
			eq.terms = eq.terms[:len(eq.terms)-1]
			eq.value -= t.coef * p.value
			for _, pt := range p.terms {
				eq.add(pt.id, -t.coef*pt.coef)
			}
		}

		eq.terms = slices.DeleteFunc(eq.terms, func(t term) bool { return cmplx.Abs(t.coef) < 1e-9 })
		if len(eq.terms) == 0 {
			continue
		}

		pivot := eq.terms[0]
		eq.terms = eq.terms[1:]
		eq.value /= pivot.coef
		for i := range eq.terms {
			eq.terms[i].coef /= pivot.coef
		}

		pivots[pivot.id] = &eq
		order = append(order, pivot.id)
	}

	values := make([]complex128, len(ids))
	for _, id := range slices.Backward(order) {
		values[id] = pivots[id].value
		for _, t := range pivots[id].terms {
			values[id] -= t.coef * values[t.id]
		}
	}

	x := values[ids["X"]]

	return fmt.Sprintf("%.0f,%.0f", real(x), imag(x))
}

func (eq *equation) add(id int, coef complex128) {
	for i := range eq.terms {
		if eq.terms[i].id == id {
			eq.terms[i].coef += coef
			return
		}
	}

	eq.terms = append(eq.terms, term{id, coef})
}

func parseEquation(line string, id func(string) int) equation {
	name, rule, _ := strings.Cut(line, " is ")
	if coords, ok := strings.CutPrefix(rule, "at "); ok {
		return equation{[]term{{id(name), 1}}, toComplex(parsePoint(coords))}
	}

	if pair, ok := strings.CutPrefix(rule, "between "); ok {
		a, b, _ := strings.Cut(pair, " and ")
		return equation{[]term{{id(name), 2}, {id(a), -1}, {id(b), -1}}, 0}
	}

	offset, from, _ := strings.Cut(rule, " from ")

	return equation{[]term{{id(name), 1}, {id(from), -1}}, toComplex(parsePoint(offset))}
}

func toComplex(p point) complex128 {
	return complex(float64(p.x), float64(p.y))
}
