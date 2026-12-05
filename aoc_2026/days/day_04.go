package days

import (
	"fmt"
	"math/bits"

	"aoc_2026/aoc"
)

func day04() {
	lines := aoc.ReadInput("day_04")
	part1 := 0
	joined := ""
	for _, line := range lines {
		if line == "" {
			continue
		}
		part1 = part1 + cheapestPrint(line)
		joined = joined + line
	}


	part2 := cheapestPrint(joined)



	aoc.PrintAnswers(part1, part2)
}


func cheapestPrint(s string) int {
	n := len(s)
	if n > 64 {
		return cheapestPrintLong(s)
	}

	colors := "roygbv"
	var seen [6]uint64
	for i := 0; i < n; i++ {
		ch := s[i]
		if ch == '?' {
			continue
		}
		placed := false
		for c := 0; c < len(colors); c++ {
			if colors[c] != ch {
				continue
			}
			seen[c] = seen[c] | (uint64(1) << uint(i))
			placed = true
			break
		}
		if !placed {
			panic(fmt.Sprintf("bad color %q", ch))
		}
	}

	// bit d set --> two different known colors sit exactly d apart.
	var clash uint64
	for a := 0; a < 6; a++ {
		for b := 0; b < 6; b++ {
			if a == b {
				continue
			}
			left := seen[a]
			for left != 0 {
				i := bits.TrailingZeros64(left)
				clash = clash | (seen[b] >> uint(i))
				left = left & (left - 1)
			}
		}
	}

	for p := 1; p < n; p++ {
		bad := false
		for m := p; m < n; m = m + p {
			if clash&(uint64(1)<<uint(m)) != 0 {
				bad = true
				break
			}
		}
		if bad {
			continue
		}
		return p
	}
	return n
}


func cheapestPrintLong(s string) int {
	n := len(s)
	if n == 0 {
		return 0
	}
	words := (n + 63) / 64
	colors := "roygbv"
	seen := make([][]uint64, 6)
	for c := 0; c < 6; c++ {
		seen[c] = make([]uint64, words)
	}
	for i := 0; i < n; i++ {
		ch := s[i]
		if ch == '?' {
			continue
		}
		placed := false
		for c := 0; c < len(colors); c++ {
			if colors[c] != ch {
				continue
			}
			seen[c][i/64] = seen[c][i/64] | (uint64(1) << uint(i%64))
			placed = true
			break
		}
		if !placed {
			panic(fmt.Sprintf("bad color %q", ch))
		}
	}

	clash := make([]uint64, words)
	for a := 0; a < 6; a++ {
		for b := 0; b < 6; b++ {
			if a == b {
				continue
			}
			for w := 0; w < words; w++ {
				left := seen[a][w]
				for left != 0 {
					bit := bits.TrailingZeros64(left)
					i := w*64 + bit
					if i < n {
						orShift(clash, seen[b], i)
					}
					left = left & (left - 1)
				}
			}
		}
	}


	for p := 1; p < n; p++ {
		bad := false
		for m := p; m < n; m = m + p {
			if clash[m/64]&(uint64(1)<<uint(m%64)) != 0 {
				bad = true
				break
			}
		}
		if bad {
			continue
		}
		return p
	}
	return n
}



// orShift ORs src>>shift into dst. bit j of src lands on bit j-shift.
func orShift(dst, src []uint64, shift int) {
	if shift < 0 {
		return
	}
	ws := shift / 64
	bs := uint(shift % 64)
	if ws >= len(src) {
		return
	}
	if bs == 0 {
		for i := 0; i+ws < len(src); i++ {
			dst[i] = dst[i] | src[i+ws]
		}
		return
	}
	rbs := 64 - bs
	limit := len(src) - ws
	for i := 0; i < limit-1; i++ {
		dst[i] = dst[i] | (src[i+ws] >> bs) | (src[i+ws+1] << rbs)
	}
	last := limit - 1
	if last >= 0 {
		dst[last] = dst[last] | (src[last+ws] >> bs)
	}
}
