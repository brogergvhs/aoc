package main

import "strings"

func task1(input string) int {
	total := 0
	for code := range strings.FieldsSeq(input) {
		period := 1
		for !repeats(code, period) {
			period++
		}

		total += period
	}

	return total
}

func repeats(code string, period int) bool {
	for k := range period {
		var color byte
		for i := k; i < len(code); i += period {
			if c := code[i]; c != '?' {
				if color == 0 {
					color = c
				}

				if color != c {
					return false
				}
			}
		}
	}

	return true
}
