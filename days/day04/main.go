// Day 04: https://adventofcode.com/2026/day/4
package main

import (
	"aoc/internal/aoc"
	"strings"
)

func shortestRepeating(s string) string {
	const wildcard = '?'
	n := len(s)

	nextLen:
	for L := 1; L <= n; L++ {
		pattern := make([]byte, L)

		for j := 0; j < L; j++ {
			var resolved byte = wildcard

			for k := j; k < n; k += L {
				if s[k] == wildcard {
					continue
				}
				if resolved == wildcard {
					resolved = s[k]
				} else if s[k] != resolved {
					continue nextLen
				}
			}

			pattern[j] = resolved
		}

		return string(pattern)
	}

	return s
}

func part1(input string) int {
	lines := aoc.Lines(input)
	result := 0
	for _, barcode := range lines {
		shortestLen := len(shortestRepeating(barcode))
		result += shortestLen
	}
	return result
}

func part2(input string) int {
	cleaned := strings.ReplaceAll(input, "\n", "")
	return len(shortestRepeating(cleaned))
}

func main() {
	input := aoc.ReadInput()
	aoc.Run("part 1", part1, input)
	aoc.Run("part 2", part2, input)
}
