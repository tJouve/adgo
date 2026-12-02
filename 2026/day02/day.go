package day02

import (
	"fmt"
	"strings"

	"adgo/internal/aoc"
)

func dist(start rune, end rune) int {
	if start == end {
		return 6
	}
	switch start {
	case 'r':
		switch end {
		case 'o':
			return 1
		case 'y':
			return 2
		case 'g':
			return 3
		case 'b':
			return 4
		case 'v':
			return 5
		}
	case 'o':
		switch end {
		case 'r':
			return 5
		case 'y':
			return 1
		case 'g':
			return 2
		case 'b':
			return 3
		case 'v':
			return 4
		}
	case 'y':
		switch end {
		case 'r':
			return 4
		case 'o':
			return 5
		case 'g':
			return 1
		case 'b':
			return 2
		case 'v':
			return 3
		}
	case 'g':
		switch end {
		case 'y':
			return 5
		case 'o':
			return 4
		case 'r':
			return 3
		case 'b':
			return 1
		case 'v':
			return 2
		}
	case 'b':
		switch end {
		case 'o':
			return 3
		case 'y':
			return 4
		case 'g':
			return 5
		case 'r':
			return 2
		case 'v':
			return 1
		}
	case 'v':
		switch end {
		case 'o':
			return 2
		case 'y':
			return 3
		case 'g':
			return 4
		case 'b':
			return 5
		case 'r':
			return 1
		}
	}
	return 0
}

func init() {
	year := 2026
	day := 2
	// register parts for this day
	//aoc.RegisterPartYear(year, day, 1, Part1)
	aoc.RegisterPartYear(year, day, 2, Part2)
}

// Part1: stub
func Part1(input string) (string, error) {
	//waypoints := "roygbv"
	progs := aoc.Lines(strings.TrimSpace(input))

	for _, prog := range progs {
		total := countDist(prog)
		fmt.Println("Part 1 : ", total, " - ", prog)
	}

	return fmt.Sprintf("Part 1 : %d", 0), nil
}

func countDist(prog string) int {
	total := 0
	current := 'r'
	for _, w := range prog {
		total += dist(current, w)
		current = w
	}
	return total
}

// Part2: stub
func Part2(input string) (string, error) {
	//waypoints := "roygbv"
	//wl := len(waypoints)
	progs := aoc.Lines(strings.TrimSpace(input))

	for _, prog := range progs {
		saveprod := prog
		total := 0

		//order
		shortProgString := prog
		var shortOrderProgString strings.Builder
		length := len(shortProgString)
		currentStart := "r"
		for range length {
			currentCount := strings.Count(shortProgString, currentStart)
			shortProgString = strings.ReplaceAll(shortProgString, currentStart, "")
			for range currentCount {
				shortOrderProgString.WriteString(currentStart)
			}
			if len(shortProgString) > 0 {
				currentStart = string(far(currentStart, shortProgString))
			}
		}
		//count
		total += countDist(shortOrderProgString.String())

		fmt.Println("Part 2 : ", total, " - ", shortOrderProgString.String(), " - ", saveprod)
	}

	return fmt.Sprintf("Part 2 : %d", 0), nil
}

func far(start string, s string) int32 {
	switch start {
	case "r":
		for _, c := range "vbgyo" {
			if strings.Count(s, string(c)) > 0 {
				return c
			}
		}
	case "o":
		for _, c := range "rvbgy" {
			if strings.Count(s, string(c)) > 0 {
				return c
			}
		}
	case "y":
		for _, c := range "orvbg" {
			if strings.Count(s, string(c)) > 0 {
				return c
			}
		}
	case "g":
		for _, c := range "yorvb" {
			if strings.Count(s, string(c)) > 0 {
				return c
			}
		}
	case "b":
		for _, c := range "gyorv" {
			if strings.Count(s, string(c)) > 0 {
				return c
			}
		}
	case "v":
		for _, c := range "bgyor" {
			if strings.Count(s, string(c)) > 0 {
				return c
			}
		}
	}
	return 0
}
