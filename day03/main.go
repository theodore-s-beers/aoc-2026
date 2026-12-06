package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

type point struct {
	row, col int
}

func main() {
	raw, err := os.ReadFile("inputs/day03.txt")
	if err != nil {
		log.Fatalf("reading input: %v", err)
	}
	input := strings.TrimRight(string(raw), "\r\n")

	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
}

func part1(input string) int {
	treePoints := make(map[point]bool)

	rowIdx := 0
	for row := range strings.Lines(strings.TrimSpace(input)) {
		for colIdx, char := range strings.TrimSpace(row) {
			if char == '#' {
				treePoints[point{row: rowIdx, col: colIdx}] = true
			}
		}
		rowIdx++
	}

	count := 0

	for a := range treePoints {
		for b := range treePoints {
			// a and b will represent the top edge of a square
			// b must be on the same row as a and to its right
			if b.row != a.row || b.col <= a.col {
				continue
			}

			sideLength := b.col - a.col
			bottomLeft := point{row: a.row + sideLength, col: a.col}
			bottomRight := point{row: a.row + sideLength, col: b.col}

			if treePoints[bottomLeft] && treePoints[bottomRight] {
				count++
			}
		}
	}

	return count
}

func part2(input string) int {
	treePoints := make(map[point]bool)

	rowIdx := 0
	for row := range strings.Lines(strings.TrimSpace(input)) {
		for colIdx, char := range strings.TrimSpace(row) {
			if char == '#' {
				treePoints[point{row: rowIdx, col: colIdx}] = true
			}
		}
		rowIdx++
	}

	count := 0

	for a := range treePoints {
		for b := range treePoints {
			// a and b will represent the "left edge" of a square at any rotation
			// b must be below a, and either at the same col or leftward
			dRow, dCol := b.row-a.row, b.col-a.col
			if dRow <= 0 || dCol > 0 {
				continue
			}

			topRight := point{row: a.row - dCol, col: a.col + dRow}
			bottomRight := point{row: b.row - dCol, col: b.col + dRow}
			if treePoints[topRight] && treePoints[bottomRight] {
				count++
			}
		}
	}

	return count
}
