package days

import (
	"fmt"
	"strconv"
	"strings"

	"aoc_2026/aoc"
)

func day06() {
	lines := aoc.ReadInput("day_06")
	// wires[a] = lights a is plugged into
	wires := map[int][]int{}

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if line == "" {
			continue
		}
		bits := strings.Split(line, "-")
		a, err := strconv.Atoi(bits[0])
		if err != nil {
			panic(err)
		}
		others := strings.Split(bits[1], ",")
		for j := 0; j < len(others); j++ {
			b, err := strconv.Atoi(others[j])
			if err != nil {
				panic(err)
			}
			wires[a] = append(wires[a], b)
			wires[b] = append(wires[b], a)
		}
	}



	// middle of the grid = the light where the farthest other light is as close
	// as it can be
	bestFar := -1
	bestId := -1

	for start := range wires {
		dist := map[int]int{}
		dist[start] = 0
		q := []int{start}
		far := 0

		for len(q) > 0 {
			n := q[0]
			q = q[1:]
			if dist[n] > far {
				far = dist[n]
			}
			for k := 0; k < len(wires[n]); k++ {
				m := wires[n][k]
				if _, seen := dist[m]; seen {
					continue
				}
				dist[m] = dist[n] + 1
				q = append(q, m)
			}
		}

		if bestFar == -1 || far < bestFar {
			bestFar = far
			bestId = start
		}
	}

	// lay the lights out on some grid. orientation is whatever, we spin it later.
	corner := -1
	for id, nb := range wires {
		if len(nb) == 2 {
			corner = id
			break
		}
	}

	path := []int{corner, wires[corner][0]}
	prev := corner
	cur := wires[corner][0]
	for cur != corner {
		nxt := -1
		choices := 0
		for k := 0; k < len(wires[cur]); k++ {
			m := wires[cur][k]
			if m == prev {
				continue
			}
			if len(wires[m]) < 4 {
				nxt = m
				choices++
			}
		}
		if choices != 1 {
			for k := 0; k < len(wires[cur]); k++ {
				m := wires[cur][k]
				if m != prev {
					nxt = m
				}
			}
		}
		prev = cur
		cur = nxt
		path = append(path, cur)
	}

	// path ends by stepping back onto the start corner, drop that
	body := path[:len(path)-1]
	corners := []int{}
	for i := 0; i < len(body); i++ {
		if len(wires[body[i]]) == 2 {
			corners = append(corners, i)
		}
	}
	N := (corners[1] - corners[0]) + 1


	type cell struct{ r, c int }
	pos := map[int]cell{}
	at := map[cell]int{}
	put := func(i, r, c int) {
		id := body[i%len(body)]
		pos[id] = cell{r, c}
		at[cell{r, c}] = id
	}
	s := corners[0]
	for k := 0; k < N; k++ {
		put(s+k, 0, k)
	}
	for k := 0; k < N; k++ {
		put(s+(N-1)+k, k, N-1)
	}
	for k := 0; k < N; k++ {
		put(s+2*(N-1)+k, N-1, N-1-k)
	}
	for k := 0; k < N; k++ {
		put(s+3*(N-1)+k, N-1-k, 0)
	}



	for r := 0; r < N-1; r++ {
		for c := 0; c < N; c++ {
			n := at[cell{r, c}]
			for k := 0; k < len(wires[n]); k++ {
				m := wires[n][k]
				if _, seen := pos[m]; seen {
					continue
				}
				pos[m] = cell{r + 1, c}
				at[cell{r + 1, c}] = m
			}
		}
	}

	want := map[int]cell{
		1: {47, 30},
		2: {29, 59},
		3: {56, 35},
	}
	spin := func(r, c, kind int) (int, int) {
		switch kind {
		case 0:
			return r, c
		case 1:
			return r, -c
		case 2:
			return -r, c
		case 3:
			return -r, -c
		case 4:
			return c, r
		case 5:
			return c, -r
		case 6:
			return -c, r
		default:
			return -c, -r
		}
	}



	ansR, ansC := 0, 0
	found := false
	for kind := 0; kind < 8; kind++ {
		u1, v1 := spin(pos[1].r, pos[1].c, kind)
		u2, v2 := spin(pos[2].r, pos[2].c, kind)
		if u2-u1 != want[2].r-want[1].r || v2-v1 != want[2].c-want[1].c {
			continue
		}
		dr := want[1].r - u1
		dc := want[1].c - v1
		u3, v3 := spin(pos[3].r, pos[3].c, kind)
		if u3+dr != want[3].r || v3+dc != want[3].c {
			continue
		}
		ur, uc := spin(pos[2026].r, pos[2026].c, kind)
		ansR, ansC = ur+dr, uc+dc
		found = true
		break
	}
	if !found {
		panic("couldn't line the grid up")
	}

	aoc.PrintAnswers(bestId, fmt.Sprintf("%d,%d", ansR, ansC))
}
