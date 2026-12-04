package main

import "strings"

func task2(input string) int {
	return task1(strings.ReplaceAll(input, "\n", ""))
}
