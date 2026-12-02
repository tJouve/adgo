package day01

import (
	"cmp"
	"fmt"
	"math/big"
	"slices"
	"strings"

	"adgo/internal/aoc"
)

func init() {
	year := 2026
	day := 1
	// register parts for this day
	aoc.RegisterPartYear(year, day, 1, Part1)
	aoc.RegisterPartYear(year, day, 2, Part2)
}

// Part1 returns the product of the three most frequent distinct values.
// Ties are broken in favor of larger values.
func Part1(input string) (string, error) {
	values, err := aoc.Ints(aoc.Lines(strings.TrimSpace(input)))
	if err != nil {
		return "", fmt.Errorf("parse input: %w", err)
	}
	counts := make(map[int]int)
	for _, value := range values {
		counts[value]++
	}
	if len(counts) < 3 {
		return "", fmt.Errorf("expected at least three distinct values, got %d", len(counts))
	}
	distinct := make([]int, 0, len(counts))
	for value := range counts {
		distinct = append(distinct, value)
	}
	slices.SortFunc(distinct, func(a, b int) int {
		if counts[a] != counts[b] {
			return -cmp.Compare(counts[a], counts[b])
		}
		return -cmp.Compare(a, b)
	})

	product := big.NewInt(1)
	for _, value := range distinct[:3] {
		product.Mul(product, big.NewInt(int64(value)))
	}
	return fmt.Sprintf("Part 1 : %s", product.String()), nil
}

// Part2: stub
func Part2(input string) (string, error) {
	values, err := aoc.Ints(aoc.Lines(strings.TrimSpace(input)))
	if err != nil {
		return "", fmt.Errorf("parse input: %w", err)
	}
	counts := make(map[int]int)
	for _, value := range values {
		counts[value]++
	}
	if len(counts) < 3 {
		return "", fmt.Errorf("expected at least three distinct values, got %d", len(counts))
	}
	distinct := make([]int, 0, len(counts))
	for value := range counts {
		distinct = append(distinct, value)
	}
	slices.SortFunc(distinct, func(a, b int) int {
		if counts[a] != counts[b] {
			return +cmp.Compare(counts[a], counts[b])
		}
		return +cmp.Compare(a, b)
	})

	product := big.NewInt(1)
	for _, value := range distinct[:3] {
		product.Mul(product, big.NewInt(int64(value)))
	}
	return fmt.Sprintf("Part 2 : %s", product.String()), nil
}
