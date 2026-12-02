package main

import (
	_ "embed"
	"main/perf"
	"strings"
)

//go:embed input.txt
var input string

const PATTERN = "roygbv"
const MAX_STEPS = len(PATTERN)
const PRIORITY = "rvbgyo"

func solution() (int, int) {
	part1, part2 := 0, 0

	current := 0
	counts := make(map[rune]int)
	program := strings.TrimSpace(input)

	for _, target := range program {
		next, steps := move(current, target)
		part1 += steps
		counts[target]++
		current = next
	}

	current = 0

	for _, target := range PRIORITY {
		count := counts[target]

		if count > 0 {
			next, steps := move(current, target)
			part2 += steps + MAX_STEPS*(count-1)
			current = next
		}
	}

	return part1, part2
}

func move(current int, target rune) (int, int) {
	next := strings.IndexRune(PATTERN, target)
	if next == current {
		return next, MAX_STEPS
	}
	return next, wrap(next-current, MAX_STEPS)
}

func wrap(i, max int) int {
	return ((i % max) + max) % max
}

func main() {
	perf.Bench(1000, solution)
}
