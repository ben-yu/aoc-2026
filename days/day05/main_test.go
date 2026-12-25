package main

import "testing"

// Paste the example from the puzzle text here.
const example = `[9] [*9] [/2] [1->9] [oct] [bksp]`

func TestPart1(t *testing.T) {
	want := 4268 // set from the puzzle text
	if example == "" || want == -1 {
		t.Skip("example or want not filled in yet")
	}
	if got := part1(example); got != want {
		t.Errorf("part1 = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	want := 35332647 // set from the puzzle text
	if example == "" || want == -1 {
		t.Skip("example or want not filled in yet")
	}
	if got := part2(example); got != want {
		t.Errorf("part2 = %d, want %d", got, want)
	}
}
