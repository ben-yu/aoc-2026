package main

import (
	"strings"
	"testing"

	"aoc/internal/aoc"
)

// Paste the example from the puzzle text here.
const example = `###################
#@#...#@....#@....#
#.#.#.#.###.#.#####
#...#.#.#.#.#.#...#
#.#####.#.#.#.#.#.#
#....S#...#S#...#S#
###################

#########################
#@..#.#@....#@..#.#@....#
#.###.#.#####.#.#.#####.#
#.....#.#...#.#.#.#.#...#
#####.#.#.###.###.#.#.###
#....S#....S#....S#....S#
#########################

#########################
#@..#...#@....#.#@......#
#.#.#.#.#.#####.#.#.#####
#.#...#.#.#.....#.#.....#
#.#######.#.###.#.#####.#
#...#...#.#...#.#.#...#.#
#.#.#.###.###.#.#.###.#.#
#.#....S#.....#S#...#..S#
#########################`

func TestPart1(t *testing.T) {
	want := 48384 // set from the puzzle text
	if example == "" || want == -1 {
		t.Skip("example or want not filled in yet")
	}
	if got := part1(example); got != want {
		t.Errorf("part1 = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	want := -1 // set from the puzzle text
	if example == "" || want == -1 {
		t.Skip("example or want not filled in yet")
	}
	if got := part2(example); got != want {
		t.Errorf("part2 = %d, want %d", got, want)
	}
}

func TestBroadcastFirstRegion(t *testing.T) {
	first := strings.Split(example, "\n\n")[0]
	if got := broadcastCost(aoc.ParseGrid(first)); got != 21 {
		t.Errorf("broadcastCost(region 1) = %d, want 21", got)
	}
}
