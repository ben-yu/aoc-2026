package main

import "testing"

// Paste the example from the puzzle text here.
const example = `57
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
	want := 186276 // set from the puzzle text
	if example == "" || want == -1 {
		t.Skip("example or want not filled in yet")
	}
	if got := part1(example); got != want {
		t.Errorf("part1 = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	want := 193050 // set from the puzzle text
	if example == "" || want == -1 {
		t.Skip("example or want not filled in yet")
	}
	if got := part2(example); got != want {
		t.Errorf("part2 = %d, want %d", got, want)
	}
}
