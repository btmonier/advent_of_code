package days

import (
	"math/bits"

	"aoc_2026/aoc"
)


const (
	north = iota
	east
	south
	west
)

const (
	allTraces = 1<<6 - 1
	wallMask  = 1 << 6
)



var (
	traceCost = [6]int{2, 3, 5, 7, 11, 13}
	traceID   = map[byte]int{'|': 0, '-': 1, 'F': 2, '7': 3, 'L': 4, 'J': 5}
	hasDir    = [4]int{
		north: 1<<0 | 1<<4 | 1<<5, // |, L, J
		east:  1<<1 | 1<<2 | 1<<4, // -, F, L
		south: 1<<0 | 1<<2 | 1<<3, // |, F, 7
		west:  1<<1 | 1<<3 | 1<<5, // -, 7, J
	}
)


// solve
func day09() {
	b := newBoard(aoc.ReadInput("day_09"))
	if !b.propagateLocal(b.poss) {
		panic("no trace fits")
	}
	part1 := b.cost(b.poss)
	solved, ok := b.solve(b.poss)
	if !ok {
		panic("no single loop")
	}
	aoc.PrintAnswers(part1, b.cost(solved))
}

type board struct {
	h, w, stride int
	total        int
	poss         []int
}

// Pad the grid with a 1-cell border of wallMask so neighbors never need bounds checks.
func newBoard(lines []string) *board {
	h, w := len(lines), len(lines[0])
	stride := w + 2
	poss := make([]int, (h+2)*stride)
	for i := range poss {
		poss[i] = wallMask
	}
	total := 0
	for r, line := range lines {
		for c := 0; c < w; c++ {
			if line[c] == '#' {
				continue
			}
			total++
			i := (r+1)*stride + (c + 1)
			if line[c] == '.' {
				poss[i] = allTraces
			} else {
				poss[i] = 1 << traceID[line[c]]
			}
		}
	}
	return &board{h: h, w: w, stride: stride, total: total, poss: poss}
}


// narrow each cell's possible traces until every pair agreement
func (b *board) propagateLocal(poss []int) bool {
	offsets := [4]int{-b.stride, 1, b.stride, -1}
	for changed := true; changed; {
		changed = false
		for i, m := range poss {
			if m == wallMask {
				continue
			}
			next := m
			for d, off := range offsets {
				nb := poss[i+off]
				opp := d ^ 2
				if nb&hasDir[opp] == 0 {
					next &^= hasDir[d]
				}
				if nb&^hasDir[opp] == 0 {
					next &= hasDir[d]
				}
			}
			if next == 0 {
				return false
			}
			if next != m {
				poss[i] = next
				changed = true
			}
		}
	}
	return true
}


// combine local propagation with union to forbid edges that close a loop early
func (b *board) propagate(poss []int) bool {
	n := len(poss)
	parent := make([]int, n)
	size := make([]int, n)
	find := func(a int) int {
		for parent[a] != a {
			parent[a] = parent[parent[a]]
			a = parent[a]
		}
		return a
	}
	halfEdges := [2][2]int{{east, 1}, {south, b.stride}}

	for {
		if !b.propagateLocal(poss) {
			return false
		}
		for i := range parent {
			parent[i] = i
			size[i] = 1
		}
		// connect all currently forced edges and reject any premature cycles
		for i, m := range poss {
			if m == wallMask {
				continue
			}
			for _, e := range halfEdges {
				d, off := e[0], e[1]
				if m&^hasDir[d] != 0 {
					continue
				}
				ri, rj := find(i), find(i+off)
				if ri == rj {
					if size[ri] < b.total {
						return false
					}
					continue
				}
				parent[rj] = ri
				size[ri] += size[rj]
			}
		}
		// forbid optional edges whose endpoints are already connected by a shorter path
		changed := false
		for i := range poss {
			if poss[i] == wallMask {
				continue
			}
			for _, e := range halfEdges {
				d, off := e[0], e[1]
				m := poss[i]
				if m&hasDir[d] == 0 || m&^hasDir[d] == 0 {
					continue
				}
				j := i + off
				if ri := find(i); ri == find(j) && size[ri] < b.total {
					poss[i] &^= hasDir[d]
					poss[j] &^= hasDir[d^2]
					if poss[i] == 0 || poss[j] == 0 {
						return false
					}
					changed = true
				}
			}
		}
		if !changed {
			return true
		}
	}
}



// propagate constraints
func (b *board) solve(poss []int) ([]int, bool) {
	if !b.propagate(poss) {
		return nil, false
	}
	best, bestN := -1, 7
	for i, m := range poss {
		if m == wallMask {
			continue
		}
		if n := bits.OnesCount(uint(m)); n > 1 && n < bestN {
			best, bestN = i, n
		}
	}
	if best < 0 {
		return poss, true
	}
	for bit := poss[best]; bit != 0; bit &= bit - 1 {
		next := append([]int(nil), poss...)
		next[best] = bit & -bit
		if solved, ok := b.solve(next); ok {
			return solved, true
		}
	}
	return nil, false
}


func (b *board) cost(poss []int) int {
	total := 0
	for r := 0; r < b.h; r++ {
		for c := 0; c < b.w; c++ {
			m := poss[(r+1)*b.stride+(c+1)]
			if m != wallMask && bits.OnesCount(uint(m)) == 1 {
				total += traceCost[bits.TrailingZeros(uint(m))] * (1 + r + 1000*c)
			}
		}
	}
	return total
}
