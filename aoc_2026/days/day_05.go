package days

import (
	"strconv"
	"strings"
	"aoc_2026/aoc"
)

func day05() {
	raw := aoc.ReadInputRaw("day_05")
	chunks := strings.Fields(raw)
	buttons := []string{}


	for i := 0; i < len(chunks); i++ {
		b := chunks[i]
		b = strings.TrimPrefix(b, "[")
		b = strings.TrimSuffix(b, "]")
		buttons = append(buttons, b)
	}


	got := map[int]bool{}
	got[0] = true

	cur := []int{0}
	for presses := 0; presses < 3; presses++ {
		nxt := []int{}
		for i := 0; i < len(cur); i++ {
			for j := 0; j < len(buttons); j++ {
				n := smash(cur[i], buttons[j])
				got[n] = true
				nxt = append(nxt, n)
			}
		}
		cur = nxt
	}

	sum := 0
	for n := range got {
		sum = sum + n
	}


	got2 := map[int]bool{}
	got2[0] = true
	q := []int{0}


	for len(q) > 0 {
		n := q[0]
		q = q[1:]
		for j := 0; j < len(buttons); j++ {
			m := smash(n, buttons[j])
			if m > 9999 {
				continue
			}
			if got2[m] {
				continue
			}
			got2[m] = true
			q = append(q, m)
		}
	}



	sum2 := 0
	for n := range got2 {
		sum2 = sum2 + n
	}

	aoc.PrintAnswers(sum, sum2)
}


func smash(n int, button string) int {
	if button == "bksp" {
		return n / 10
	}

	if button == "oct" {
		s := strconv.FormatInt(int64(n), 8)
		v, err := strconv.Atoi(s)
		if err != nil {
			panic(err)
		}
		return v
	}

	if strings.HasPrefix(button, "*") {
		a, err := strconv.Atoi(button[1:])
		if err != nil {
			panic(err)
		}
		return n * a
	}

	if strings.HasPrefix(button, "/") {
		a, err := strconv.Atoi(button[1:])
		if err != nil {
			panic(err)
		}
		return n / a
	}

	if strings.Contains(button, "->") {
		bits := strings.Split(button, "->")
		s := strconv.Itoa(n)
		s = strings.ReplaceAll(s, bits[0], bits[1])
		if s == "" {
			return 0
		}
		for len(s) > 1 && s[0] == '0' {
			s = s[1:]
		}
		v, err := strconv.Atoi(s)
		if err != nil {
			panic(err)
		}
		return v
	}

	if n == 0 {
		a, err := strconv.Atoi(button)
		if err != nil {
			panic(err)
		}
		return a
	}


	s := strconv.Itoa(n) + button
	v, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}

	return v
}
