package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	raw, err := os.ReadFile("inputs/day02.txt")
	if err != nil {
		log.Fatalf("reading input: %v", err)
	}
	input := strings.TrimRight(string(raw), "\r\n")

	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
}

func part1(input string) int {
	const colors = "roygbv"

	currentPosition := 0
	distanceTraveled := 0

	for _, destination := range strings.TrimSpace(input) {
		targetPosition := strings.IndexRune(colors, destination)
		if targetPosition < 0 {
			log.Fatal("bad")
		}

		distance := targetPosition - currentPosition
		if distance <= 0 {
			distance += len(colors)
		}

		distanceTraveled += distance
		currentPosition = targetPosition
	}

	return distanceTraveled
}

func part2(input string) int {
	const colors = "roygbv"

	colorsAvailable := make(map[rune]int)
	for _, color := range strings.TrimSpace(input) {
		colorsAvailable[color]++
	}

	currentColorIndex := 0
	distanceTraveled := 0

	for range len(strings.TrimSpace(input)) {
		var bestNextColor rune
		bestNextColorDistance := 0

		for color, count := range colorsAvailable {
			if count <= 0 {
				continue
			}

			colorIndex := strings.IndexRune(colors, color)
			if colorIndex < 0 {
				log.Fatal("bad")
			}

			distance := colorIndex - currentColorIndex
			if distance <= 0 {
				distance += len(colors)
			}

			if distance > bestNextColorDistance {
				bestNextColorDistance = distance
				bestNextColor = color
			}
		}

		nextColorIndex := strings.IndexRune(colors, bestNextColor)
		if nextColorIndex < 0 {
			log.Fatal("bad")
		}

		currentColorIndex = nextColorIndex
		distanceTraveled += bestNextColorDistance
		colorsAvailable[bestNextColor]--
	}

	return distanceTraveled
}
