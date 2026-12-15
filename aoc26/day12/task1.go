package main

import "strings"

var dr, dc = [4]int{-1, 0, 1, 0}, [4]int{0, 1, 0, -1}

func task1(input string) int {
	var rec, mun [128][]string
	for _, chunk := range strings.Split(input, `Room "`)[1:] {
		lines := strings.Fields(chunk[3:])
		rec[chunk[0]], mun[chunk[0]] = lines[:len(lines)/2], lines[len(lines)/2:]
	}

	var dist [128][4][4]int
	dist['.'] = [4][4]int{{0, 1, 1, 1}, {1, 0, 1, 1}, {1, 1, 0, 1}, {1, 1, 1, 0}}
	for level := range 10 {
		grids := &rec
		if level == 0 {
			grids = &mun
		}

		var next [128][4][4]int
		for name, g := range grids {
			if g == nil || level == 9 && name != 'T' {
				continue
			}

			mid := len(g) / 2
			for i := range 3 {
				walk(g, &dist, &next[name][i], mid+dr[i]*mid, mid+dc[i]*mid, i, 0)
			}

			for j := range 3 {
				next[name][3][j] = next[name][j][3]
			}
		}

		dist = next
	}

	return dist['T'][3][1] - 1
}

func walk(g []string, dist *[128][4][4]int, cost *[4]int, y, x, from, steps int) {
	for to, w := range dist[g[y][x]][from] {
		ny, nx := y+dr[to], x+dc[to]
		switch {
		case w == 0:
		case ny < 0 || ny >= len(g) || nx < 0 || nx >= len(g):
			cost[to] = steps + w
		case g[ny][nx] != '#':
			walk(g, dist, cost, ny, nx, (to+2)%4, steps+w)
		}
	}
}
