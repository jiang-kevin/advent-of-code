package main

import "testing"

// Paste the example input from the puzzle description here.
const example = ``

func TestPart1(t *testing.T) {
	if example == "" {
		t.Skip("no example input yet")
	}
	want := 0
	if got := part1(example); got != want {
		t.Errorf("part1() = %v, want %v", got, want)
	}
}

func TestPart2(t *testing.T) {
	if example == "" {
		t.Skip("no example input yet")
	}
	want := 0
	if got := part2(example); got != want {
		t.Errorf("part2() = %v, want %v", got, want)
	}
}
