package main

import "strings"

func task1(input string) int {
	total, p := 0, 0
	for _, c := range strings.TrimSpace(input) {
		i := strings.IndexRune("roygbv", c)
		total += (i - p + 5) % 6 + 1
		p = i
	}

	return total
}
