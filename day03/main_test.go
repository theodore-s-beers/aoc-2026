package main

import "testing"

const exampleInputOne = `
#...#..
.......
..#...#
.......
#...#..
.......
..#...#
`

const exampleInputTwo = `
..#....
....#..
.#....#
...#...
#....#.
..#....
....#..
`

func TestPart1(t *testing.T) {
	got := part1(exampleInputOne)
	want := 2
	if got != want {
		t.Fatalf("part1() = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	got := part2(exampleInputTwo)
	want := 6
	if got != want {
		t.Fatalf("part2() = %d, want %d", got, want)
	}
}
