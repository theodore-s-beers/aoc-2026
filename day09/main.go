package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	raw, err := os.ReadFile("inputs/day09.txt")
	if err != nil {
		log.Fatalf("reading input: %v", err)
	}
	input := strings.TrimRight(string(raw), "\r\n")

	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
}

func part1(input string) int {
	return 0
}

func part2(input string) int {
	return 0
}
