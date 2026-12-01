// Day 01: https://adventofcode.com/2026/day/1
package main

import (
	"aoc/internal/aoc"
)

func part1(input string) int {
	nums := aoc.Ints(input)
	counts := make(map[int]int)
	for _, num := range nums {
		counts[num]++
	}

	buckets := make([][]int, len(nums)+1)
	for num, freq := range counts {
		buckets[freq] = append(buckets[freq], num)
	}

	result := make([]int, 0, 3)
	for freq := len(buckets) - 1; freq >= 1 && len(result) < 3; freq-- {
		for _, num := range buckets[freq] {
			result = append(result, num)
			if len(result) == 3 {
				return result[0] * result[1] * result[2]
			}
		}
	}
	return result[0] * result[1] * result[2]
}

func part2(input string) int {
	nums := aoc.Ints(input)
	counts := make(map[int]int)
	for _, num := range nums {
		counts[num]++
	}

	buckets := make([][]int, len(nums)+1)
	for num, freq := range counts {
		buckets[freq] = append(buckets[freq], num)
	}

	result := make([]int, 0, 3)
	for freq := 0; freq < len(buckets) && len(result) < 3; freq++ {
		for _, num := range buckets[freq] {
			result = append(result, num)
			if len(result) == 3 {
				return result[0] * result[1] * result[2]
			}
		}
	}
	return result[0] * result[1] * result[2]
}

func main() {
	input := aoc.ReadInput()
	aoc.Run("part 1", part1, input)
	aoc.Run("part 2", part2, input)
}
