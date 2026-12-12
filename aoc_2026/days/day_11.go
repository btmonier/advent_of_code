package days

import (
	"math"
	"strings"

	"aoc_2026/aoc"
)


type interval struct{ lo, hi int }

type instruction struct {
	lo, hi       int
	sign, offset int
}


// solve
func day11() {
	aoc.PrintAnswers(warehouse(aoc.ReadInput("day_11"), 2026))
}



func parseInstruction(line string) instruction {
	fields := strings.Fields(line)
	op := instruction{lo: math.MinInt, hi: math.MaxInt}
	if fields[3] == "+" {
		op.sign, op.offset = 1, atoi(fields[4])
	} else {
		op.sign, op.offset = -1, atoi(fields[2])
	}
	if len(fields) > 5 {
		limit := atoi(fields[8])
		if fields[7] == "<" {
			op.hi = limit - 1
		} else {
			op.lo = limit + 1
		}
	}
	return op
}


func (op instruction) apply(x int) int {
	return op.sign*x + op.offset
}
func warehouse(lines []string, target int) (int, int) {
	program := make([]instruction, len(lines))
	bound := max(target, -target)
	for i, line := range lines {
		op := parseInstruction(line)
		program[i] = op
		//each inverse step can increase the magnitude by at most abs(offset)
		bound += max(op.offset, -op.offset)
	}

	acc := target
	ranges := map[interval]int{{-bound, bound}: 1}


	for _, op := range program {
		if op.lo <= acc && acc <= op.hi {
			acc = op.apply(acc)
		}

		next := make(map[interval]int)
		for r, count := range ranges {
			lo, hi := max(r.lo, op.lo), min(r.hi, op.hi)
			if lo > hi {
				next[r] += count
				continue
			}
			if r.lo < lo {
				next[interval{r.lo, lo - 1}] += count
			}
			if hi < r.hi {
				next[interval{hi + 1, r.hi}] += count
			}
			a, b := op.apply(lo), op.apply(hi)
			next[interval{min(a, b), max(a, b)}] += count
		}
		ranges = next
	}

	total := 0
	for r, count := range ranges {
		if r.lo <= target && target <= r.hi {
			total += count
		}
	}


	return acc, total
}



