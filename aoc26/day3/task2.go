package main

import (
	"slices"
	"strings"
)

func task2(input string) int {
	grid := strings.Split(strings.TrimSpace(input), "\n")
	treeCols := make([][]int, len(grid))

	for row, line := range grid {
		for col := range line {
			if line[col] == '#' {
				treeCols[row] = append(treeCols[row], col)
			}
		}
	}

	squares := 0
	for row1, cols1 := range treeCols {
		for _, col1 := range cols1 {
			for row2 := row1 + 1; row2 < len(grid) && row2-row1 <= col1; row2++ {
				rowsDown := row2 - row1
				start, _ := slices.BinarySearch(treeCols[row2], col1)
				for _, col2 := range treeCols[row2][start:] {
					colsRight := col2 - col1
					if row2+colsRight >= len(grid) {
						break
					}

					if grid[row2+colsRight][col2-rowsDown] == '#' && grid[row1+colsRight][col1-rowsDown] == '#' {
						squares++
					}
				}
			}
		}
	}

	return squares
}
