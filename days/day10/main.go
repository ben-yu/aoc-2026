// Day 10: https://adventofcode.com/2026/day/10
package main

import (
	"fmt"
	"strings"

	"aoc/internal/aoc"
)

func part1(input string) int {
	regions := strings.Split(strings.TrimSpace(input), "\n\n")

	result := 1
	for _, region := range regions {
		grid := aoc.ParseGrid(region)
		robots := findAll(grid, '@')
		shelters := findAll(grid, 'S')

		// costs[r][s] = shortest path from robot r to shelter s.
		costs := make([][]int, len(robots))
		for r, robotPos := range robots {
			dists := bfs(grid, robotPos)
			costs[r] = make([]int, len(shelters))
			for s, shelterPos := range shelters {
				d, ok := dists[shelterPos]
				if !ok {
					d = unreachable
				}
				costs[r][s] = d
			}
		}
		result *= minMatch(costs)
	}
	return result
}

// unreachable is large enough to never win, small enough that summing a
// dozen of them can't overflow.
const unreachable = 1 << 40

// minMatch returns the cheapest way to give each robot a distinct shelter.
func minMatch(costs [][]int) int {
	n := len(costs)
	memo := make([]int, 1<<n)
	for i := range memo {
		memo[i] = -1
	}
	return match(costs, 0, 0, memo)
}

// match assigns robots robot..n-1 to shelters not in used. The answer depends
// only on used (robot is always popcount(used)), so memo is keyed on it.
func match(costs [][]int, robot, used int, memo []int) int {
	if robot == len(costs) {
		return 0
	}
	if memo[used] >= 0 {
		return memo[used]
	}
	best := unreachable * len(costs)
	for s := range costs[robot] {
		if used&(1<<s) != 0 {
			continue
		}
		best = min(best, costs[robot][s]+match(costs, robot+1, used|1<<s, memo))
	}
	memo[used] = best
	return best
}

func findAll(g aoc.Grid, pattern byte) []aoc.P {
	result := make([]aoc.P, 0)
	for y, row := range g.Cells {
		for x, v := range row {
			if v == pattern {
				result = append(result, aoc.P{X: x, Y: y})
			}
		}
	}
	return result
}

func bfs(grid aoc.Grid, start aoc.P) map[aoc.P]int {
	dist := map[aoc.P]int{start: 0}
	q := []aoc.P{start}
	for len(q) > 0 {
		cur := q[0]
		q = q[1:]
		for _, d := range aoc.Dirs4 {
			next := cur.Add(d)
			if !grid.In(next) || grid.At(next) == '#' {
				continue
			}
			if _, seen := dist[next]; seen {
				continue
			}
			dist[next] = dist[cur] + 1
			q = append(q, next)
		}
	}
	return dist
}

func part2(input string) int {
	result := 1
	for _, region := range strings.Split(strings.TrimSpace(input), "\n\n") {
		result *= broadcastCost(aoc.ParseGrid(region))
	}
	return result
}

type state [12]aoc.P

// broadcastCost is the fewest broadcast instructions that put every robot in
// a region on its shelter at once. It assumes each robot is walled off with
// exactly one reachable shelter, which holds for the example and the input.
func broadcastCost(grid aoc.Grid) int {
	robots := findAll(grid, '@')
	shelters := findAll(grid, 'S')
	n := len(robots)
	if n > len(state{}) {
		panic(fmt.Sprintf("%d robots, state only holds %d", n, len(state{})))
	}

	var start, goal state
	toShelter := make([]map[aoc.P]int, n) // toShelter[i][p]: steps from p to robot i's shelter
	for i, r := range robots {
		start[i] = r
		// Pair robot i with the one shelter it can reach. Row-scan order of
		// robots and shelters needn't line up by compartment.
		reach := bfs(grid, r)
		found := 0
		for _, s := range shelters {
			if _, ok := reach[s]; ok {
				goal[i] = s
				found++
			}
		}
		if found != 1 {
			panic(fmt.Sprintf("robot at %v reaches %d shelters, want 1", r, found))
		}
		toShelter[i] = bfs(grid, goal[i])
	}

	// h is the farthest robot's distance to its shelter. One instruction moves
	// each robot at most one cell, so the answer is never less than this.
	h := func(s state) int {
		worst := 0
		for i := range n {
			worst = max(worst, toShelter[i][s[i]])
		}
		return worst
	}

	// Every step costs 1 and h changes by at most 1 per step, so a bucket per
	// f = g + h works as the priority queue (no heap needed), and the first
	// time a state is popped its g is final.
	type entry struct {
		s state
		g int
	}
	best := map[state]int{start: 0}
	var buckets [][]entry
	push := func(f int, e entry) {
		for len(buckets) <= f {
			buckets = append(buckets, nil)
		}
		buckets[f] = append(buckets[f], e)
	}
	push(h(start), entry{start, 0})

	for f := 0; f < len(buckets); f++ {
		for len(buckets[f]) > 0 {
			e := buckets[f][len(buckets[f])-1]
			buckets[f] = buckets[f][:len(buckets[f])-1]
			if best[e.s] < e.g {
				continue // stale: found a shorter route since this was pushed
			}
			if e.s == goal { // unused slots are zero in both
				return e.g
			}
			for _, d := range aoc.Dirs4 { // one instruction, sent to everyone
				next := e.s
				for i := range n {
					p := e.s[i].Add(d)
					if grid.In(p) && grid.At(p) != '#' {
						next[i] = p
					}
				}
				g := e.g + 1
				if old, ok := best[next]; ok && old <= g {
					continue
				}
				best[next] = g
				push(g+h(next), entry{next, g})
			}
		}
	}
	return -1
}

func main() {
	input := aoc.ReadInput()
	aoc.Run("part 1", part1, input)
	aoc.Run("part 2", part2, input)
}
