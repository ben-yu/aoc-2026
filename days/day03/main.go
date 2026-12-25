// Day 03: https://adventofcode.com/2026/day/3
package main

import (
	"aoc/internal/aoc"
)

func part1(input string) int {
	grid := aoc.Lines(input)
	count := 0
	for i := range len(grid) {
		for j := range len(grid[i]) {
			for k := 1; k < len(grid[i]); k++ {
				if grid[i][j] == '#' && i+k < len(grid) && j+k < len(grid[i]) {
					if grid[i][j] == grid[i][j+k] &&
						grid[i][j] == grid[i+k][j] &&
						grid[i][j] == grid[i+k][j+k] {
						count += 1
					}
				}
			}
		}
	}
	return count
}

type Point struct {
	X, Y int
}

func part2(input string) int {
	grid := aoc.Lines(input)
	count := 0
	pointSet := make(map[Point]bool)
	for i := range len(grid) {
		for j := range len(grid[i]) {
			if grid[i][j] == '#' {
				pointSet[Point{i, j}] = true
			}
		}
	}

	points := make([]Point, 0, len(pointSet))
	for p := range pointSet {
		points = append(points, p)
	}

	for i := 0; i < len(points); i++ {
		for j := i + 1; j < len(points); j++ {
			p1, p2 := points[i], points[j]
			deltaX := p1.X - p2.X
			deltaY := p1.Y - p2.Y
			//counter-clockwise
			p3 := Point{p2.X - deltaY, p2.Y + deltaX}
			p4 := Point{p1.X - deltaY, p1.Y + deltaX}
			if pointSet[p3] && pointSet[p4] {
				count += 1
			}
			//clockwise
			p3 = Point{p2.X + deltaY, p2.Y - deltaX}
			p4 = Point{p1.X + deltaY, p1.Y - deltaX}
			if pointSet[p3] && pointSet[p4] {
				count += 1
			}

		}
	}
	return count / 4
}

func main() {
	input := aoc.ReadInput()
	aoc.Run("part 1", part1, input)
	aoc.Run("part 2", part2, input)
}
