package main

import (
	"fmt"
	"math"
)

type point struct{ x, y int }

func (p point) minus(q point) point { return point{p.x - q.x, p.y - q.y} }

func cross(p, q point) int { return p.x*q.y - p.y*q.x }

func task2(input string) string {
	return locate(input, 2026, [3]point{{47, 30}, {29, 59}, {56, 35}})
}

func locate(input string, target int, anchors [3]point) string {
	pos := layout(parse(input))

	u, v, w := pos[2].minus(pos[1]), pos[3].minus(pos[1]), pos[target].minus(pos[1])
	U, V := anchors[1].minus(anchors[0]), anchors[2].minus(anchors[0])
	det, s, t := cross(u, v), cross(w, v), cross(u, w)

	return fmt.Sprintf("%d,%d", anchors[0].x+(s*U.x+t*V.x)/det, anchors[0].y+(s*U.y+t*V.y)/det)
}

func layout(lights []light) []point {
	count, corner := 0, 0
	for id, l := range lights {
		if l.count > 0 {
			count++
		}

		if l.count == 2 {
			corner = id
		}
	}

	size := int(math.Sqrt(float64(count)))
	pos := make([]point, len(lights))
	seen := make([]bool, len(lights))
	row := make([]int32, size)
	row[0] = int32(corner)
	seen[corner] = true
	for x := 1; x < size; x++ {
		l := &lights[row[x-1]]
		for _, next := range l.links[:l.count] {
			if !seen[next] && lights[next].count < 4 {
				row[x] = next
				break
			}
		}

		seen[row[x]] = true
		pos[row[x]] = point{x, 0}
	}

	for y := 1; y < size; y++ {
		for x, above := range row {
			l := &lights[above]
			for _, next := range l.links[:l.count] {
				if !seen[next] {
					row[x] = next
					break
				}
			}

			seen[row[x]] = true
			pos[row[x]] = point{x, y}
		}
	}

	return pos
}
