package main

import "strings"

const shapes = "|-F7LJ"

const all = 1<<len(shapes) - 1

var facing = func() (facing [4]uint8) {
	for dir, connected := range [4]string{"|LJ", "-FL", "|F7", "-7J"} {
		for _, c := range connected {
			facing[dir] |= 1 << strings.IndexRune(shapes, c)
		}
	}

	return facing
}()

var allowed = func() (allowed [4][all + 1]uint8) {
	for dir := range 4 {
		back := facing[(dir+2)%4]
		for neighbor := range uint8(all + 1) {
			allowed[dir][neighbor] = all
			if neighbor&back == 0 {
				allowed[dir][neighbor] = all &^ facing[dir]
			} else if neighbor&^back == 0 {
				allowed[dir][neighbor] = facing[dir]
			}
		}
	}

	return allowed
}()

var price = func() (price [all + 1]int) {
	for s, cost := range [len(shapes)]int{2, 3, 5, 7, 11, 13} {
		price[1<<s] = cost
	}

	return price
}()

type board struct {
	options []uint8
	queued  []bool
	queue   []int
	steps   [4]int
	end     []int
	links   int
	traces  int
}

func task1(input string) int {
	b := newBoard(input)
	b.propagate()

	return b.printTime()
}

func newBoard(input string) *board {
	width := strings.IndexByte(input, '\n') + 1
	b := &board{
		options: make([]uint8, len(input)+2*width),
		queued:  make([]bool, len(input)+2*width),
		queue:   make([]int, 0, len(input)),
		steps:   [4]int{-width, 1, width, -1},
	}

	for i := range len(input) {
		if input[i] == '.' {
			b.options[i+width] = all
			b.push(i + width)
		} else if s := strings.IndexByte(shapes, input[i]); s >= 0 {
			b.options[i+width] = 1 << s
		}
	}

	return b
}

func (b *board) push(cell int) {
	if !b.queued[cell] {
		b.queue = append(b.queue, cell)
		b.queued[cell] = true
	}
}

func (b *board) restrict(cell int, mask uint8) {
	old := b.options[cell]
	if old&mask == old {
		return
	}

	b.options[cell] &= mask
	for dir, step := range b.steps {
		n := cell + step
		if b.options[n]&(b.options[n]-1) != 0 {
			b.push(n)
		}

		if b.end != nil && old&^facing[dir] != 0 && b.connected(cell, dir) {
			b.link(cell, n)
		}
	}
}

func (b *board) propagate() {
	for len(b.queue) > 0 {
		cell := b.queue[len(b.queue)-1]
		b.queue = b.queue[:len(b.queue)-1]
		b.queued[cell] = false
		left := b.options[cell]
		for dir, step := range b.steps {
			left &= allowed[dir][b.options[cell+step]]
		}

		b.restrict(cell, left)
	}
}

func (b *board) printTime() int {
	width := b.steps[2]
	total := 0
	for i, o := range b.options[width : len(b.options)-width] {
		total += price[o] * (1 + i/width + 1000*(i%width))
	}

	return total
}
