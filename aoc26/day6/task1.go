package main

type light struct {
	links [4]int32
	count int32
}

func task1(input string) int {
	lights := parse(input)

	seen := make([]bool, len(lights))
	queue := make([]int32, 0, len(lights))
	for id, l := range lights {
		if l.count > 0 && l.count < 4 {
			queue = append(queue, int32(id))
			seen[id] = true
		}
	}

	for i := 0; i < len(queue); i++ {
		l := &lights[queue[i]]
		for _, next := range l.links[:l.count] {
			if !seen[next] {
				seen[next] = true
				queue = append(queue, next)
			}
		}
	}

	return int(queue[len(queue)-1])
}

func parse(input string) []light {
	var lights []light
	id, number := 0, 0
	for i := range len(input) {
		c := input[i]
		if c >= '0' {
			number = number*10 + int(c-'0')
			continue
		}

		if c == '-' {
			id, number = number, 0
			continue
		}

		if n := max(id, number) + 1; n > len(lights) {
			lights = append(lights, make([]light, n-len(lights))...)
		}

		a, b := &lights[id], &lights[number]
		a.links[a.count] = int32(number)
		a.count++
		b.links[b.count] = int32(id)
		b.count++
		number = 0
	}

	return lights
}
