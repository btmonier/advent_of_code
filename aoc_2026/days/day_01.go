package days

import (
    "fmt"
    "sort"
    "strconv"

    "aoc_2026/aoc"
)

func day01() {
    lines := aoc.ReadInput("day_01")
    aoc.PrintAnswers(commonProd(lines, 3, true), commonProd(lines, 3, false))
}



func commonProd(lines []string, n int, most bool) int {
    counts := map[int]int{}
    for _, line := range lines {
        if line == "" {
            continue
        }
        id, err := strconv.Atoi(line)
        if err != nil {
            panic(fmt.Sprintf("invalid id %q: %v", line, err))
        }
        counts[id]++
    }

    type entry struct {
        id, count int
    }
    entries := make([]entry, 0, len(counts))
    for id, count := range counts {
        entries = append(entries, entry{id, count})
    }
    sort.Slice(entries, func(i, j int) bool {
        if entries[i].count != entries[j].count {
            if most {
                return entries[i].count > entries[j].count
            }
            return entries[i].count < entries[j].count
        }
        return entries[i].id < entries[j].id
    })

    if len(entries) < n {
        panic(fmt.Sprintf("need %d distinct ids, found %d", n, len(entries)))
    }
    if n < len(entries) && entries[n-1].count == entries[n].count {
        panic(fmt.Sprintf("tie for rank %d: %d and %d both appear %d times", n, entries[n-1].id, entries[n].id, entries[n].count))
    }

    product := 1
    for _, e := range entries[:n] {
        product *= e.id
    }
    return product
}
