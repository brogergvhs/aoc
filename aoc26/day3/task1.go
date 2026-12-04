package main

import "strings"

func task1(input string) int {
	grid := strings.Split(strings.TrimSpace(input), "\n")
	squares := 0
	var treeCols []int

	for topRow, line := range grid {
		treeCols = treeCols[:0]
		for col := 0; ; col++ {
			offset := strings.IndexByte(line[col:], '#')
			if offset < 0 {
				break
			}

			col += offset
			treeCols = append(treeCols, col)
		}

		for i, leftCol := range treeCols {
			for _, rightCol := range treeCols[i+1:] {
				bottomRow := topRow + (rightCol - leftCol)
				if bottomRow < len(grid) && grid[bottomRow][leftCol] == '#' && grid[bottomRow][rightCol] == '#' {
					squares++
				}
			}
		}
	}

	return squares
}
