package days

import (
	"strconv"
	"strings"
	"aoc_2026/aoc"
)

func day08() {
	var seed string
	var start, length int
	for _, line := range aoc.ReadInput("day_08") {
		key, val, _ := strings.Cut(line, ": ")
		switch key {
		case "Seed":
			seed = val
		case "Password start":
			start = atoi(val)
		case "Password length":
			length = atoi(val)
		}
	}


	aoc.PrintAnswers(
		password(seed, start, length),
		password(seed, start+100000000000000, length),
	)
}



func password(seed string, start, length int) string {
	out := make([]byte, length)
	for i := range out {
		out[i] = charAt(seed, start-1+i)
	}
	return string(out)
}



func charAt(seed string, p int) byte {
	n0 := len(seed)
	for p >= n0 {
		k := p - n0
		n := (1 + isqrt(1+8*k)) / 2
		offset := k - (n-1)*n/2
		p = 2*n - 2 - offset
	}
	return seed[p]
}

func isqrt(n int) int {
	x, y := n, (n+1)/2
	for y < x {
		x = y
		y = (x + n/x) / 2
	}
	return x
}

func atoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}



