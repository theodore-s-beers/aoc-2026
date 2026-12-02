package main

import "testing"

const (
	exampleInput    = `obbvb`
	exampleInputTwo = `rybryb`
)

func TestPart1(t *testing.T) {
	got := part1(exampleInput)
	want := 16
	if got != want {
		t.Fatalf("part1() = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	got := part2(exampleInputTwo)
	want := 32
	if got != want {
		t.Fatalf("part2() = %d, want %d", got, want)
	}
}
