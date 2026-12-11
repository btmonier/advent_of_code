package days

import (
	"container/heap"
	"math/bits"
	"strings"

	"aoc_2026/aoc"
)


type tile struct{ r, c int }

type robotMap struct {
	start         int
	target        int
	move          [4][]int
	reverse       [4][][]int
}

type pairMap struct {
	a, b, width int
	distance    []int
}

type route struct {
	state   uint64
	cost, f int
}
type routes []route



// solve
func day10() {
	part1, part2 := 1, 1
	for _, region := range strings.Split(aoc.ReadInputRaw("day_10"), "\n\n") {
		grid := strings.Split(region, "\n")
		part1 *= minimumInstructions(grid)
		part2 *= broadcastInstructions(grid)
	}
	aoc.PrintAnswers(part1, part2)
}


// helper functions
func minimumInstructions(grid []string) int {
	var robots, shelters []tile
	for r, row := range grid {
		for c := range row {
			switch row[c] {
			case '@':
				robots = append(robots, tile{r, c})
			case 'S':
				shelters = append(shelters, tile{r, c})
			}
		}
	}
	if len(robots) != len(shelters) {
		panic("unequal robots and shelters")
	}

	cost := make([][]int, len(robots))
	for i, robot := range robots {
		cost[i] = distances(grid, robot, shelters)
	}

	const infinity = int(^uint(0)>>1) / 2
	dp := make([]int, 1<<len(shelters))
	for i := 1; i < len(dp); i++ {
		dp[i] = infinity
	}
	for mask, total := range dp {
		robot := bits.OnesCount(uint(mask))
		if robot == len(robots) || total == infinity {
			continue
		}
		for shelter, distance := range cost[robot] {
			if mask>>shelter&1 == 0 && distance >= 0 {
				next := mask | 1<<shelter
				dp[next] = min(dp[next], total+distance)
			}
		}
	}
	return dp[len(dp)-1]
}

func distances(grid []string, start tile, shelters []tile) []int {
	distance := make([][]int, len(grid))
	for r := range grid {
		distance[r] = make([]int, len(grid[r]))
		for c := range distance[r] {
			distance[r][c] = -1
		}
	}
	distance[start.r][start.c] = 0
	queue := []tile{start}
	directions := [...]tile{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	for head := 0; head < len(queue); head++ {
		current := queue[head]
		for _, direction := range directions {
			next := tile{current.r + direction.r, current.c + direction.c}
			if next.r < 0 || next.r >= len(grid) || next.c < 0 || next.c >= len(grid[next.r]) ||
				grid[next.r][next.c] == '#' || distance[next.r][next.c] >= 0 {
				continue
			}
			distance[next.r][next.c] = distance[current.r][current.c] + 1
			queue = append(queue, next)
		}
	}
	result := make([]int, len(shelters))
	for i, shelter := range shelters {
		result[i] = distance[shelter.r][shelter.c]
	}
	return result
}



func (q routes) Len() int           { return len(q) }
func (q routes) Less(i, j int) bool { return q[i].f < q[j].f }
func (q routes) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *routes) Push(x any)        { *q = append(*q, x.(route)) }
func (q *routes) Pop() any {
	old := *q
	x := old[len(old)-1]
	*q = old[:len(old)-1]
	return x
}


//search all robots together -> pair maps makes estimate stay small
func broadcastInstructions(grid []string) int {
	var maps []robotMap
	for r, row := range grid {
		for c := range row {
			if row[c] == '@' {
				maps = append(maps, makeRobotMap(grid, tile{r, c}))
			}
		}
	}

	pairs := make([]pairMap, 0, len(maps)*(len(maps)-1)/2)
	for i := range maps {
		for j := i + 1; j < len(maps); j++ {
			pairs = append(pairs, makePairMap(maps, i, j))
		}
	}

	scale := make([]uint64, len(maps))
	var start, target uint64
	multiplier := uint64(1)
	for i, m := range maps {
		scale[i] = multiplier
		start += uint64(m.start) * multiplier
		target += uint64(m.target) * multiplier
		multiplier *= uint64(len(m.move[0]))
	}

	decode := func(state uint64) []int {
		positions := make([]int, len(maps))
		for i, m := range maps {
			positions[i] = int(state % uint64(len(m.move[0])))
			state /= uint64(len(m.move[0]))
		}
		return positions
	}
	heuristic := func(positions []int) int {
		best := 0
		for _, pair := range pairs {
			d := pair.distance[positions[pair.a]*pair.width+positions[pair.b]]
			if d < 0 {
				return int(^uint(0) >> 1)
			}
			best = max(best, d)
		}
		return best
	}

	best := map[uint64]int{start: 0}
	queue := &routes{{state: start, f: heuristic(decode(start))}}
	heap.Init(queue)
	for queue.Len() > 0 {
		current := heap.Pop(queue).(route)
		if current.cost != best[current.state] {
			continue
		}
		if current.state == target {
			return current.cost
		}
		positions := decode(current.state)
		for direction := range 4 {
			var next uint64
			for i, position := range positions {
				next += uint64(maps[i].move[direction][position]) * scale[i]
			}
			cost := current.cost + 1
			if previous, ok := best[next]; ok && previous <= cost {
				continue
			}
			nextPositions := decode(next)
			best[next] = cost
			heap.Push(queue, route{next, cost, cost + heuristic(nextPositions)})
		}
	}
	panic("shelters unreachable")
}



// Build one robot maze where blocked moves stays in same place
func makeRobotMap(grid []string, start tile) robotMap {
	index := map[tile]int{start: 0}
	positions := []tile{start}
	directions := [...]tile{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	for head := 0; head < len(positions); head++ {
		current := positions[head]
		for _, direction := range directions {
			next := tile{current.r + direction.r, current.c + direction.c}
			if next.r < 0 || next.r >= len(grid) || next.c < 0 || next.c >= len(grid[next.r]) ||
				grid[next.r][next.c] == '#' {
				continue
			}
			if _, ok := index[next]; !ok {
				index[next] = len(positions)
				positions = append(positions, next)
			}
		}
	}

	m := robotMap{target: -1}
	for i, position := range positions {
		if grid[position.r][position.c] == 'S' {
			if m.target >= 0 {
				panic("robots are not isolated")
			}
			m.target = i
		}
		for direction, step := range directions {
			next := tile{position.r + step.r, position.c + step.c}
			j, ok := index[next]
			if !ok {
				j = i
			}
			m.move[direction] = append(m.move[direction], j)
		}
	}
	if m.target < 0 {
		panic("shelter unreachable")
	}
	for direction := range 4 {
		m.reverse[direction] = make([][]int, len(positions))
		for from, to := range m.move[direction] {
			m.reverse[direction][to] = append(m.reverse[direction][to], from)
		}
	}
	return m
}

func makePairMap(maps []robotMap, a, b int) pairMap {
	left, right := maps[a], maps[b]
	width := len(right.move[0])
	distance := make([]int, len(left.move[0])*width)
	for i := range distance {
		distance[i] = -1
	}
	goal := left.target*width + right.target
	distance[goal] = 0
	queue := []int{goal}
	for head := 0; head < len(queue); head++ {
		current := queue[head]
		x, y := current/width, current%width
		for direction := range 4 {
			for _, px := range left.reverse[direction][x] {
				for _, py := range right.reverse[direction][y] {
					previous := px*width + py
					if distance[previous] < 0 {
						distance[previous] = distance[current] + 1
						queue = append(queue, previous)
					}
				}
			}
		}
	}
	return pairMap{a, b, width, distance}
}
