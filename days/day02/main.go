// Day 02: https://adventofcode.com/2026/day/2
package main

import (
	"aoc/internal/aoc"
	"strings"
)


func part1(input string) int {
	waypoints := []rune("roygbv")

	i := 0
	total_dist := 0
	for _, char := range input {
		dist := 0
		for waypoints[i] != char {
			i += 1
			dist += 1
			if i >= len(waypoints) {
				i = 0
			}
		}
		if dist == 0 && waypoints[i] == char {
			dist = len(waypoints)
		}
		total_dist += dist
	}
	return total_dist
}

func rune_dist(a rune, b rune) int {
	x := strings.IndexRune("roygbv", a)
	y := strings.IndexRune("roygbv", b)
	if y < x {
		y += len("roygbv")
	} else if x == y {
		return 6
	}
	return y - x
}

func part2(input string) int {
	instr := []rune("r" + input)
	total_dist := 0
	for i, a := range instr[:len(instr)-1] {
		best_dist := 0
		best_i := i
		for j, b := range instr[i+1:] {
			cur_dist := rune_dist(a,b)
			if cur_dist > best_dist {
				best_dist = cur_dist
				best_i = i + 1 + j
			}
		}
		instr[i+1], instr[best_i] = instr[best_i], instr[i+1]
		total_dist += best_dist
	}
	return total_dist
}

func main() {
	input := aoc.ReadInput()
	aoc.Run("part 1", part1, input)
	aoc.Run("part 2", part2, input)
}
