package main

import "testing"

const exampleInput = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

func TestPart1(t *testing.T) {
	got := part1(exampleInput)
	want := 186276
	if got != want {
		t.Fatalf("part1() = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	t.Skip("add example input and expected answer")

	got := part2(exampleInput)
	want := 0
	if got != want {
		t.Fatalf("part2() = %d, want %d", got, want)
	}
}
