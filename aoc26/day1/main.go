package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func byCount(input string) []int {
	var counts [1000]int
	for f := range strings.FieldsSeq(input) {
		n, _ := strconv.Atoi(f)
		counts[n]++
	}

	var ids []int
	for id, c := range counts {
		if c > 0 {
			ids = append(ids, id)
		}
	}

	slices.SortFunc(ids, func(a, b int) int { return counts[b] - counts[a] })
	return ids
}

func main() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	fmt.Println("Task 1:", task1(string(input)))
	fmt.Println("Task 2:", task2(string(input)))
}
