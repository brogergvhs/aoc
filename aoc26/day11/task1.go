package main

import (
	"strconv"
	"strings"
)

func task1(input string) int {
	acc := 2026
	for line := range strings.SplitSeq(strings.TrimSpace(input), "\n") {
		expr, cond, _ := strings.Cut(line, " if acc ")
		if cond != "" {
			y, _ := strconv.Atoi(cond[2:])
			if cond[0] == '<' && acc >= y || cond[0] == '>' && acc <= y {
				continue
			}
		}

		if x, ok := strings.CutPrefix(expr, "acc = acc + "); ok {
			n, _ := strconv.Atoi(x)
			acc += n
		} else {
			n, _ := strconv.Atoi(strings.TrimSuffix(expr[len("acc = "):], " - acc"))
			acc = n - acc
		}
	}

	return acc
}
