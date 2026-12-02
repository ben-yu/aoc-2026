package main

import "testing"

// Paste the example from the puzzle text here.
const example = `rybryb`

func TestPart1(t *testing.T) {
	want := 16 // set from the puzzle text
	if example == "" || want == -1 {
		t.Skip("example or want not filled in yet")
	}
	if got := part1(example); got != want {
		t.Errorf("part1 = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	want := 32 // set from the puzzle text
	if example == "" || want == -1 {
		t.Skip("example or want not filled in yet")
	}
	if got := part2(example); got != want {
		t.Errorf("part2 = %d, want %d", got, want)
	}
}
