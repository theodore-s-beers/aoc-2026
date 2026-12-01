package main

import (
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
)

func main() {
	raw, err := os.ReadFile("inputs/day01.txt")
	if err != nil {
		log.Fatalf("reading input: %v", err)
	}
	input := strings.TrimRight(string(raw), "\r\n")

	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
}

func part1(input string) int {
	counts := make(map[int]int)

	for line := range strings.SplitSeq(input, "\n") {
		value, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil {
			log.Fatal("bad")
		}

		counts[value]++
	}

	crateLabels := slices.Collect(maps.Keys(counts))
	sort.Slice(crateLabels, func(a, b int) bool {
		return counts[crateLabels[a]] > counts[crateLabels[b]]
	})

	return crateLabels[0] * crateLabels[1] * crateLabels[2]
}

func part2(input string) int {
	counts := make(map[int]int)

	for line := range strings.SplitSeq(input, "\n") {
		value, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil {
			log.Fatal("bad")
		}

		counts[value]++
	}

	crateLabels := slices.Collect(maps.Keys(counts))
	sort.Slice(crateLabels, func(a, b int) bool {
		// all I changed was the direction of comparison!
		return counts[crateLabels[a]] < counts[crateLabels[b]]
	})

	return crateLabels[0] * crateLabels[1] * crateLabels[2]
}
