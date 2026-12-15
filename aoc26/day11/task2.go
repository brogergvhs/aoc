package main

import (
	"slices"
	"sort"
	"strconv"
	"strings"
)

type span struct{ lo, hi int }

func task2(input string) int {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	set := []span{{2026, 2026}}
	for _, line := range slices.Backward(lines) {
		expr, cond, _ := strings.Cut(line, " if acc ")
		x, add := strings.CutPrefix(expr, "acc = acc + ")
		if !add {
			x = strings.TrimSuffix(expr[len("acc = "):], " - acc")
		}

		n, _ := strconv.Atoi(x)
		pre := make([]span, len(set))
		for i, s := range set {
			if add {
				pre[i] = span{s.lo - n, s.hi - n}
			} else {
				pre[len(set)-1-i] = span{n - s.hi, n - s.lo}
			}
		}

		if cond == "" {
			set = pre
			continue
		}

		y, _ := strconv.Atoi(cond[2:])
		var a, b []span
		if cond[0] == '<' {
			a, b = below(pre, y-1), above(set, y)
		} else {
			a, b = below(set, y), above(pre, y+1)
		}

		if len(a) > 0 && len(b) > 0 && a[len(a)-1].hi+1 == b[0].lo {
			a[len(a)-1].hi = b[0].hi
			b = b[1:]
		}

		set = append(a, b...)
	}

	total := 0
	for _, s := range set {
		total += s.hi - s.lo + 1
	}

	return total
}

func below(s []span, y int) []span {
	s = s[:sort.Search(len(s), func(i int) bool { return s[i].lo > y })]
	if len(s) > 0 {
		s[len(s)-1].hi = min(s[len(s)-1].hi, y)
	}

	return s
}

func above(s []span, y int) []span {
	s = s[sort.Search(len(s), func(i int) bool { return s[i].hi >= y }):]
	if len(s) > 0 {
		s[0].lo = max(s[0].lo, y)
	}

	return s
}
