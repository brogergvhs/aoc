package main

import (
	"fmt"
	"strconv"
	"strings"
)

type point struct{ x, y int }

func task1(input string) string {
	rules := make(map[string]string, 1024)
	for line := range strings.SplitSeq(input, "\n") {
		name, rule, _ := strings.Cut(line, " is ")
		rules[name] = rule
	}

	p := locate(rules, "SHOVEL")

	return fmt.Sprintf("%d,%d", p.x, p.y)
}

func locate(rules map[string]string, name string) point {
	rule := rules[name]
	if coords, ok := strings.CutPrefix(rule, "at "); ok {
		return parsePoint(coords)
	}

	if pair, ok := strings.CutPrefix(rule, "between "); ok {
		a, b, _ := strings.Cut(pair, " and ")
		p, q := locate(rules, a), locate(rules, b)

		return point{(p.x + q.x) / 2, (p.y + q.y) / 2}
	}

	offset, from, _ := strings.Cut(rule, " from ")
	p, d := locate(rules, from), parsePoint(offset)

	return point{p.x + d.x, p.y + d.y}
}

func parsePoint(s string) point {
	a, b, _ := strings.Cut(s, ",")
	x, _ := strconv.Atoi(a)
	y, _ := strconv.Atoi(b)

	return point{x, y}
}
