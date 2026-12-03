package main

import "testing"

// Paste the example from the puzzle text here.
const example1 = `#####
#####
#####
#####
#####`

const example2 = `#######
#######
#######
#######
#######
#######
#######`

func TestPart1(t *testing.T) {
	want := 30 // set from the puzzle text
	if got := part1(example1); got != want {
		t.Errorf("part1 = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	want := 196 // set from the puzzle text
	if got := part2(example2); got != want {
		t.Errorf("part2 = %d, want %d", got, want)
	}
}
