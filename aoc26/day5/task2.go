package main

import "math"

func task2(input string) int {
	return sumReachable(input, math.MaxInt, 9999)
}
