package main

func task2(input string) int {
	b := newBoard(input)
	b.end = make([]int, len(b.options))
	for cell, o := range b.options {
		b.end[cell] = cell
		if o != 0 {
			b.traces++
		}
	}

	for cell := range b.options {
		for dir := 1; dir <= 2; dir++ {
			if b.connected(cell, dir) {
				b.link(cell, cell+b.steps[dir])
			}
		}
	}

	b.propagate()

	return b.printTime()
}

func (b *board) connected(cell, dir int) bool {
	if o := b.options[cell]; o == 0 || o&^facing[dir] != 0 {
		return false
	}

	n := b.options[cell+b.steps[dir]]

	return n != 0 && n&^facing[(dir+2)%4] == 0
}

func (b *board) link(p, q int) {
	x, y := b.end[p], b.end[q]
	b.end[x], b.end[y] = y, x
	b.links++
	if b.links == b.traces-1 {
		return
	}

	for dir, step := range b.steps {
		if x+step == y && !b.connected(x, dir) {
			b.restrict(x, ^facing[dir])
			b.restrict(y, ^facing[(dir+2)%4])
		}
	}
}
