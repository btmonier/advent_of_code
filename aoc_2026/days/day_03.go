package days

import "aoc_2026/aoc"



func day03() {
	lines := aoc.ReadInput("day_03")

	// part 1
	trees := map[[2]int]bool{}
	for r := 0; r < len(lines); r++ {
		row := lines[r]
		for c := 0; c < len(row); c++ {
			if row[c] == '#' {
				trees[[2]int{r, c}] = true
			}
		}
	}


	colsByRow := map[int][]int{}
	for spot := range trees {
		r := spot[0]
		c := spot[1]
		colsByRow[r] = append(colsByRow[r], c)
	}

	part1 := 0
	for r, cols := range colsByRow {
		for i := 0; i < len(cols); i++ {
			for j := 0; j < len(cols); j++ {

				if j == i {
					continue
				}
				if cols[j] < cols[i] {
					continue
				}
				if cols[j] == cols[i] {
					continue
				}


				side := cols[j] - cols[i]
				bottom := r + side

				left := [2]int{bottom, cols[i]}
				right := [2]int{bottom, cols[j]}
				if trees[left] && trees[right] {
					part1 = part1 + 1
				}
			}
		}
	}



	// part 2
	spots := make([][2]int, 0, len(trees))
	for spot := range trees {
		spots = append(spots, spot)
	}

	part2 := 0
	for i := 0; i < len(spots); i++ {
		for j := 0; j < len(spots); j++ {
			if i == j {
				continue
			}
			r1 := spots[i][0]
			c1 := spots[i][1]
			r2 := spots[j][0]
			c2 := spots[j][1]
			dr := r2 - r1
			dc := c2 - c1

			turnR := dc
			turnC := -dr
			a := [2]int{r1 + turnR, c1 + turnC}
			b := [2]int{r2 + turnR, c2 + turnC}
			if trees[a] && trees[b] {
				part2 = part2 + 1
			}
		}
	}
	part2 = part2 / 4

	aoc.PrintAnswers(part1, part2)
}
