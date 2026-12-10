package main

import (
	"math"
	"strconv"
	"strings"
)

func task1(input string) string {
	return password(input, 0)
}

func password(input string, offset int) string {
	fields := strings.Fields(input)
	seed := fields[1]
	start, _ := strconv.Atoi(fields[4])
	length, _ := strconv.Atoi(fields[7])

	word := make([]byte, length)
	for i := range word {
		word[i] = letter(seed, start + offset - 1 + i)
	}

	return string(word)
}

func letter(seed string, index int) byte {
	for index >= len(seed) {
		step := int((1 + math.Sqrt(float64(1 + 8 * (index - len(seed))))) / 2)
		blockStart := len(seed)  +  step * (step - 1)/2
		index = 2*step - 2 - (index - blockStart)
	}

	return seed[index]
}
