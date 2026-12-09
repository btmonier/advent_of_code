package days

import (
	"fmt"
	"strconv"
	"strings"

	"aoc_2026/aoc"
)

type frac struct{ n, d int }

func norm(a frac) frac {
	if a.d < 0 {
		a.n = -a.n
		a.d = -a.d
	}
	g := a.n
	if g < 0 {
		g = -g
	}
	h := a.d
	for h != 0 {
		g, h = h, g%h
	}
	if g < 0 {
		g = -g
	}
	if g == 0 {
		return a
	}
	return frac{a.n / g, a.d / g}
}

func fadd(a, b frac) frac { return norm(frac{a.n*b.d + b.n*a.d, a.d * b.d}) }
func fsub(a, b frac) frac { return norm(frac{a.n*b.d - b.n*a.d, a.d * b.d}) }
func fmul(a, b frac) frac { return norm(frac{a.n * b.n, a.d * b.d}) }
func fdiv(a, b frac) frac { return norm(frac{a.n * b.d, a.d * b.n}) }

func getf(m map[string]frac, k string) frac {
	v, ok := m[k]
	if !ok {
		return frac{0, 1}
	}
	return v
}

func day07() {
	lines := aoc.ReadInput("day_07")

	type row struct {
		coeff map[string]frac
		x, y  frac
	}
	rows := []row{}
	rowsWith := map[string]map[int]bool{}

	add := func(terms []struct {
		name string
		c    int
	}, x, y int) {
		coeff := map[string]frac{}
		for i := 0; i < len(terms); i++ {
			t := terms[i]
			coeff[t.name] = fadd(getf(coeff, t.name), frac{t.c, 1})
			if coeff[t.name].n == 0 {
				delete(coeff, t.name)
			}
		}
		i := len(rows)
		rows = append(rows, row{coeff, frac{x, 1}, frac{y, 1}})
		for name := range coeff {
			if rowsWith[name] == nil {
				rowsWith[name] = map[int]bool{}
			}
			rowsWith[name][i] = true
		}
	}

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if line == "" {
			continue
		}
		bits := strings.Split(line, " is ")
		name := bits[0]
		rest := bits[1]
		if strings.HasPrefix(rest, "at ") {
			xy := strings.Split(rest[3:], ",")
			x, err := strconv.Atoi(xy[0])
			if err != nil {
				panic(err)
			}
			y, err := strconv.Atoi(xy[1])
			if err != nil {
				panic(err)
			}
			add([]struct {
				name string
				c    int
			}{{name, 1}}, x, y)
		} else if strings.HasPrefix(rest, "between ") {
			parts := strings.Split(rest, " ")
			add([]struct {
				name string
				c    int
			}{{name, 2}, {parts[1], -1}, {parts[3], -1}}, 0, 0)
		} else {
			parts := strings.Split(rest, " ")
			dxy := strings.Split(parts[0], ",")
			dx, err := strconv.Atoi(dxy[0])
			if err != nil {
				panic(err)
			}
			dy, err := strconv.Atoi(dxy[1])
			if err != nil {
				panic(err)
			}
			add([]struct {
				name string
				c    int
			}{{name, 1}, {parts[2], -1}}, dx, dy)
		}
	}

	unused := map[int]bool{}
	for i := 0; i < len(rows); i++ {
		unused[i] = true
	}

	for len(unused) > 0 {
		best := -1
		bestLen := 1 << 30
		for i := range unused {
			L := len(rows[i].coeff)
			if L == 0 {
				if rows[i].x.n != 0 || rows[i].y.n != 0 {
					panic("contradiction")
				}
				delete(unused, i)
				continue
			}
			if L < bestLen {
				bestLen = L
				best = i
				if L == 1 {
					break
				}
			}
		}
		if best == -1 {
			break
		}
		coeff := rows[best].coeff
		varName := ""
		varSeen := 1 << 30
		for name := range coeff {
			seen := len(rowsWith[name])
			if varName == "" || seen < varSeen || (seen == varSeen && name < varName) {
				varName = name
				varSeen = seen
			}
		}
		piv := coeff[varName]
		for k, v := range coeff {
			coeff[k] = fdiv(v, piv)
		}
		rows[best].x = fdiv(rows[best].x, piv)
		rows[best].y = fdiv(rows[best].y, piv)

		targets := []int{}
		for j := range rowsWith[varName] {
			if j != best {
				targets = append(targets, j)
			}
		}
		for t := 0; t < len(targets); t++ {
			j := targets[t]
			cj := rows[j].coeff
			f := getf(cj, varName)
			if f.n == 0 {
				continue
			}
			keys := []string{}
			for k := range coeff {
				keys = append(keys, k)
			}
			for ki := 0; ki < len(keys); ki++ {
				k := keys[ki]
				nw := fsub(getf(cj, k), fmul(f, coeff[k]))
				if nw.n == 0 {
					if _, ok := cj[k]; ok {
						delete(cj, k)
						delete(rowsWith[k], j)
					}
				} else {
					if _, ok := cj[k]; !ok {
						if rowsWith[k] == nil {
							rowsWith[k] = map[int]bool{}
						}
						rowsWith[k][j] = true
					}
					cj[k] = nw
				}
			}
			rows[j].x = fsub(rows[j].x, fmul(f, rows[best].x))
			rows[j].y = fsub(rows[j].y, fmul(f, rows[best].y))
		}
		delete(unused, best)
	}

	type ans struct{ x, y int }
	got := map[string]ans{}
	for i := 0; i < len(rows); i++ {
		if len(rows[i].coeff) != 1 {
			continue
		}
		var name string
		var c frac
		for name, c = range rows[i].coeff {
		}
		if c.n != 1 || c.d != 1 {
			rows[i].x = fdiv(rows[i].x, c)
			rows[i].y = fdiv(rows[i].y, c)
		}
		if rows[i].x.d != 1 || rows[i].y.d != 1 {
			continue
		}
		a := ans{rows[i].x.n, rows[i].y.n}
		if prev, ok := got[name]; ok && prev != a {
			panic(name)
		}
		got[name] = a
	}

	shovel, ok := got["SHOVEL"]
	if !ok {
		panic("no shovel")
	}
	x, ok := got["X"]
	if !ok {
		panic("no x")
	}
	aoc.PrintAnswers(fmt.Sprintf("%d,%d", shovel.x, shovel.y), fmt.Sprintf("%d,%d", x.x, x.y))
}
