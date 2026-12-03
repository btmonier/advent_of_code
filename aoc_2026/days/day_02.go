package days

import "aoc_2026/aoc"

func day02() {
    program := aoc.ReadInputRaw("day_02")
    colors := "roygbv"

    // part 1
    pos := 0
    part1 := 0
    for i := 0; i < len(program); i++ {
        next := -1
        for c := 0; c < len(colors); c++ {
            if colors[c] == program[i] {
                next = c
                break
            }
        }
        dist := next - pos
        if dist <= 0 {
            dist += 6
        }
        part1 += dist
        pos = next
    }


    // part 2
    left := map[byte]int{}
    for i := 0; i < len(program); i++ {
        left[program[i]]++
    }

    pos = 0
    part2 := 0
    for n := len(program); n > 0; n-- {
        best := byte(0)
        bestDist := 0
        bestPos := 0
        for color, count := range left {
            if count == 0 {
                continue
            }

            next := -1
            for c := 0; c < len(colors); c++ {
                if colors[c] == color {
                    next = c
                    break
                }
            }

            dist := next - pos
            if dist <= 0 {
                dist += 6
            }
            if dist > bestDist {
                best = color
                bestDist = dist
                bestPos = next
            }
        }
        part2 += bestDist
        left[best]--
        pos = bestPos
    }

    aoc.PrintAnswers(part1, part2)
}
