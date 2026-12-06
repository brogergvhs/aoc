package main

import (
	"math"
	"strconv"
	"strings"
)

func task1(input string) int {
	return sumReachable(input, 3, math.MaxInt)
}

func sumReachable(input string, maxPresses, maxValue int) int {
	var buttons []func(int) int
	for label := range strings.FieldsSeq(input) {
		buttons = append(buttons, button(strings.Trim(label, "[]")))
	}

	seen := map[int]bool{0: true}
	frontier := []int{0}
	for presses := 0; presses < maxPresses && len(frontier) > 0; presses++ {
		var next []int
		for _, value := range frontier {
			for _, press := range buttons {
				if result := press(value); result <= maxValue && !seen[result] {
					seen[result] = true
					next = append(next, result)
				}
			}
		}

		frontier = next
	}

	sum := 0
	for value := range seen {
		sum += value
	}

	return sum
}

func button(label string) func(int) int {
	number := func(digits string) int {
		n, _ := strconv.Atoi(digits)
		return n
	}

	switch {
	case label == "oct":
		return func(v int) int { return number(strconv.FormatInt(int64(v), 8)) }
	case label == "bksp":
		return func(v int) int { return v / 10 }
	case label[0] == '*':
		factor := number(label[1:])
		return func(v int) int { return v * factor }
	case label[0] == '/':
		divisor := number(label[1:])
		return func(v int) int { return v / divisor }
	case strings.Contains(label, "->"):
		from, to, _ := strings.Cut(label, "->")
		return func(v int) int { return number(strings.ReplaceAll(strconv.Itoa(v), from, to)) }
	default:
		return func(v int) int {
			if v == 0 {
				return number(label)
			}

			return number(strconv.Itoa(v) + label)
		}
	}
}
