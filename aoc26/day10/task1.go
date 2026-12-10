package main

import "strings"

func task1(input string) int {
	product := 1
	for region := range strings.SplitSeq(strings.TrimSpace(input), "\n\n") {
		dist := shelterDist(region, strings.IndexByte(region, '\n')+1)
		moves := 0
		for i := range len(region) {
			if region[i] == '@' {
				moves += dist[i]
			}
		}

		product *= moves
	}

	return product
}

func shelterDist(region string, width int) []int {
	dist := make([]int, len(region))
	queue := make([]int, 0, len(region))
	for i := range len(region) {
		if region[i] == 'S' {
			queue = append(queue, i)
		}
	}

	for head := 0; head < len(queue); head++ {
		cell := queue[head]
		for _, step := range [4]int{-width, 1, width, -1} {
			if n := cell + step; region[n] != '#' && region[n] != 'S' && dist[n] == 0 {
				dist[n] = dist[cell] + 1
				queue = append(queue, n)
			}
		}
	}

	return dist
}
