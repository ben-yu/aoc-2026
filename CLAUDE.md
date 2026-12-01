# Advent of Code 2026 (Go)

This repo is for practice. I'm rebuilding Go fluency, so **do not write puzzle solutions for me** unless I explicitly ask for one.

## What I do want help with
- Reviewing a solution after I've got the star: idioms, naming, error handling, allocations, simpler approaches.
- Explaining a Go feature or stdlib package I'm unsure about.
- Hints when I'm stuck, smallest useful nudge first. Ask before giving more.
- Explaining why my code is slow or wrong, without rewriting it unless asked.
- Tooling, tests, benchmarks and the shared helpers in `internal/aoc`.

## Layout
- `days/dayNN/main.go`: `part1` and `part2` take the raw input string and return the answer.
- `days/dayNN/main_test.go`: tests against the puzzle's example.
- `days/dayNN/input.txt`: my real input. Gitignored. Never print or commit it.
- `internal/aoc`: shared helpers (input reading, `Ints`, `Lines`, `Grid`, `P`). Only add things here once they've been needed on two different days.

## Commands
- `make new DAY=N` scaffolds a day and fetches the input
- `make test DAY=N` runs the example tests
- `make run DAY=N` runs against the real input
- `make bench DAY=N`, `make vet`

## Style
- Standard Go: gofmt, short receiver names, no needless interfaces or generics.
- Plain loops beat clever abstractions in puzzle code.
