package main

import "strings"

type state [12]uint16

func task2(input string) int {
	product := 1
	for region := range strings.SplitSeq(strings.TrimSpace(input), "\n\n") {
		product *= minBroadcasts(region)
	}

	return product
}

func minBroadcasts(region string) int {
	width := strings.IndexByte(region, '\n') + 1
	dist := shelterDist(region, width)
	var start state
	robots := 0
	for i := range len(region) {
		if region[i] == '@' {
			start[robots] = uint16(i)
			robots++
		}
	}

	h := func(s state) int {
		far := 0
		for _, p := range s[:robots] {
			far = max(far, dist[p])
		}

		return far
	}

	best := map[state]int{start: 0}
	buckets := make([][]state, h(start)+1)
	buckets[h(start)] = []state{start}
	for f := 0; f < len(buckets); f++ {
		for len(buckets[f]) > 0 {
			s := buckets[f][len(buckets[f])-1]
			buckets[f] = buckets[f][:len(buckets[f])-1]
			g, left := best[s], h(s)
			if g+left != f {
				continue
			}

			if left == 0 {
				return f
			}

			for _, step := range [4]int{-width, 1, width, -1} {
				next := s
				for i, p := range s[:robots] {
					if n := int(p) + step; region[n] != '#' {
						next[i] = uint16(n)
					}
				}

				if old, ok := best[next]; ok && old <= g+1 {
					continue
				}

				best[next] = g + 1
				nf := g + 1 + h(next)
				for len(buckets) <= nf {
					buckets = append(buckets, nil)
				}

				buckets[nf] = append(buckets[nf], next)
			}
		}
	}

	return -1
}
