package days

import (
	"fmt"
	"os"
)

// Run executes the solution for the given day.
func Run(day int) {
	switch day {
	case 1:
		day01()
	case 2:
		day02()
	case 3:
		day03()
	case 4:
		day04()
	case 5:
		day05()
	case 6:
		day06()
	case 7:
		day07()
	case 8:
		day08()
	case 9:
		day09()
	case 10:
		day10()
	case 11:
		day11()
	default:
		fmt.Fprintf(os.Stderr, "Day %d not implemented yet!\n", day)
	}
}
