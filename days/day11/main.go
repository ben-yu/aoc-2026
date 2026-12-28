// Day 11: https://adventofcode.com/2026/day/11
package main

import (
	"aoc/internal/aoc"
	"fmt"
	"maps"
	"slices"
	"strings"
)

type Op int

const (
	Add Op = iota
	Sub
)

type Cond struct {
	Less bool
	N    int
}

type Instr struct {
	Op   Op
	N    int
	Cond *Cond
}

// parse turns each line into an Instr.
func parse(input string) []Instr {
	lines := aoc.Lines(input)
	instrs := make([]Instr, 0)
	for _, line := range lines {
		var cond *Cond

		exprStr, condStr, condFound := strings.Cut(line, " if ")
		if condFound {
			condFields := strings.Fields(condStr)
			cond = &Cond{Less: condFields[1] == "<", N: aoc.Atoi(condFields[2])}
		}

		exprStr = strings.TrimPrefix(exprStr, "acc = ")
		exprFields := strings.Fields(exprStr)
		if exprFields[1] == "+" {
			instrs = append(instrs, Instr{Op: Add, N: aoc.Atoi(exprFields[2]), Cond: cond})
		} else {
			instrs = append(instrs, Instr{Op: Sub, N: aoc.Atoi(exprFields[0]), Cond: cond})
		}
	}
	return instrs
}

func part1(input string) int {
	instrs := parse(input)
	acc := 2026
	for _, instr := range instrs {
		execute := true
		if instr.Cond != nil {
			execute = false
			if instr.Cond.Less && acc < instr.Cond.N {
				execute = true
			} else if !instr.Cond.Less && acc > instr.Cond.N {
				execute = true
			}
		}

		if execute {
			switch instr.Op {
			case Add:
				acc = acc + instr.N
			case Sub:
				acc = instr.N - acc
			default:
				fmt.Printf("Unknown Op %d\n", instr.Op)
			}
		}
	}

	return acc
}

// span is every integer from lo to hi inclusive. It's empty if lo > hi.
type span struct{ lo, hi int }

func (s span) empty() bool { return s.lo > s.hi }

// split cuts s into the part where c passes and the part where it fails.
// A nil c always passes. Either part can come back empty.
func split(s span, c *Cond) (hit, miss span) {
	switch {
	case c == nil:
		return s, span{1, 0}
	case c.Less: // acc < N passes for lo..N-1
		return span{s.lo, min(s.hi, c.N-1)}, span{max(s.lo, c.N), s.hi}
	default: // acc > N passes for N+1..hi
		return span{max(s.lo, c.N+1), s.hi}, span{s.lo, min(s.hi, c.N)}
	}
}

// apply runs one operation on every value in s at once. Both operations keep
// a span contiguous, so only the ends need computing.
func apply(op Op, n int, s span) span {
	switch op {
	case Add:
		return span{s.lo + n, s.hi + n}
	case Sub: // n - acc flips the span: the old hi becomes the new lo
		return span{n - s.hi, n - s.lo}
	default:
		panic(fmt.Sprintf("unknown Op %d", op))
	}
}

// weighted is a span where every value is currently held by n starting values.
type weighted struct {
	span
	n int
}

// merge rewrites overlapping weighted spans as non-overlapping ones, adding
// counts where they overlap. Which starting values sit where doesn't matter,
// only how many, so this is safe, and it keeps the list from doubling at
// every guard.
func merge(ws []weighted) []weighted {
	delta := map[int]int{} // count change at each point, swept left to right
	for _, w := range ws {
		delta[w.lo] += w.n
		delta[w.hi+1] -= w.n
	}
	points := slices.Sorted(maps.Keys(delta))

	var out []weighted
	n := 0
	for i, p := range points[:len(points)-1] {
		n += delta[p]
		if n == 0 {
			continue
		}
		next := span{p, points[i+1] - 1}
		if last := len(out) - 1; last >= 0 && out[last].n == n && out[last].hi+1 == next.lo {
			out[last].hi = next.hi // same count as the piece before: extend it
			continue
		}
		out = append(out, weighted{next, n})
	}
	return out
}

// part2 counts the starting values that end at 2026. It pushes one huge span
// through the program, splitting at guards. Within a piece every step is +n
// or a flip, which never maps two values onto one, so each weighted span's
// count is exactly how many starting values sit on each of its values.
func part2(input string) int {
	const bound = 1_000_000_000_000_000_000 // past every guard; constants sum to < 1e17, so no overflow
	spans := []weighted{{span{-bound, bound}, 1}}
	for _, instr := range parse(input) {
		var next []weighted
		for _, w := range spans {
			hit, miss := split(w.span, instr.Cond)
			if !miss.empty() {
				next = append(next, weighted{miss, w.n})
			}
			if !hit.empty() {
				next = append(next, weighted{apply(instr.Op, instr.N, hit), w.n})
			}
		}
		spans = merge(next)
	}

	for _, w := range spans {
		if w.lo <= 2026 && 2026 <= w.hi {
			return w.n // merged spans don't overlap, so only one can match
		}
	}
	return 0
}

func main() {
	input := aoc.ReadInput()
	aoc.Run("part 1", part1, input)
	aoc.Run("part 2", part2, input)
}
