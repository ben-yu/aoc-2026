// Day 05: https://adventofcode.com/2026/day/5
package main

import (
	"fmt"
	"strconv"
	"strings"

	"aoc/internal/aoc"
)

type button func(int) int

// parse turns "[9] [*9] [/2] [1->9] [oct] [bksp]" into buttons.
func parse(input string) []button {
	var bs []button
	for _, tok := range strings.Fields(input) {
		tok = strings.TrimSuffix(strings.TrimPrefix(tok, "["), "]")
		bs = append(bs, parseButton(tok))
	}
	return bs
}

func parseButton(tok string) button {
	switch {
	case tok == "oct":
		return func(n int) int { return mustAtoi(strconv.FormatInt(int64(n), 8)) }
	case tok == "bksp":
		return func(n int) int { return n / 10 }
	case strings.Contains(tok, "->"):
		from, to, _ := strings.Cut(tok, "->")
		return func(n int) int { return mustAtoi(strings.ReplaceAll(strconv.Itoa(n), from, to)) }
	case tok[0] == '*':
		k := mustAtoi(tok[1:])
		return func(n int) int { return n * k }
	case tok[0] == '/':
		k := mustAtoi(tok[1:])
		return func(n int) int { return n / k }
	default:
		// Append a digit. Atoi drops the leading zero, so 0 -> d for free.
		return func(n int) int { return mustAtoi(strconv.Itoa(n) + tok) }
	}
}

func mustAtoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(fmt.Sprintf("bad number %q: %v", s, err))
	}
	return n
}

// reachable returns every display value reachable in at most presses presses
// (presses < 0 means unlimited). If maxVal > 0, a press that would exceed it
// does nothing.
func reachable(bs []button, presses, maxVal int) map[int]struct{} {
	seen := map[int]struct{}{0: {}}
	frontier := []int{0}
	for depth := 0; len(frontier) > 0 && (presses < 0 || depth < presses); depth++ {
		var next []int
		for _, n := range frontier {
			for _, b := range bs {
				m := b(n)
				if maxVal > 0 && m > maxVal {
					continue // button does nothing; n is already seen
				}
				// A value seen earlier was expanded with at least as many
				// presses left, so only new values need exploring.
				if _, ok := seen[m]; !ok {
					seen[m] = struct{}{}
					next = append(next, m)
				}
			}
		}
		frontier = next
	}
	return seen
}

func part1(input string) int {
	sum := 0
	for n := range reachable(parse(input), 3, 0) {
		sum += n
	}
	return sum
}

func part2(input string) int {
	sum := 0
	for n := range reachable(parse(input), -1, 9999) {
		sum += n
	}
	return sum
}

func main() {
	input := aoc.ReadInput()
	aoc.Run("part 1", part1, input)
	aoc.Run("part 2", part2, input)
}
