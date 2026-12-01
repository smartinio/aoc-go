package main

import (
	_ "embed"
	"main/perf"
	"maps"
	"slices"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

func solution() (int, int) {
	part1, part2 := 1, 1

	lines := strings.Split(strings.TrimSpace(input), "\n")
	counts := make(map[int]int)

	for _, line := range lines {
		num, _ := strconv.Atoi(line)
		counts[num] += 1
	}

	ids := slices.Collect(maps.Keys(counts))

	slices.SortStableFunc(ids, func(a, b int) int {
		return counts[b] - counts[a]
	})

	for _, id := range ids[:3] {
		part1 *= id
	}

	for _, id := range ids[len(ids)-3:] {
		part2 *= id
	}

	return part1, part2
}

func main() {
	perf.Bench(1000, solution)
}
