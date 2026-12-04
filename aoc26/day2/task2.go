package main

import "strings"

func task2(input string) int {
	s := strings.TrimSpace(input)
	for i := 1; i < 6; i++ {
		if strings.IndexByte(s, "roygbv"[i]) >= 0 {
			return 6*len(s) - (6 - i)
		}
	}

	return 6 * len(s)
}
