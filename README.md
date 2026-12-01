# Advent of Code 2026 in Go

## Setup
```sh
cp .env.example .env   # add your AoC session cookie
chmod +x scripts/*.sh
```

## Daily loop
```sh
make new            # scaffolds today's day (ET date) and fetches input; or DAY=3
# paste the example into main_test.go, set `want`
make test           # get the example passing
make run            # real answer
```
Then ask Claude Code to review the solution (see CLAUDE.md for the rules).

Run a day against another file: `cd days/day01 && go run . other.txt`, or pipe with `go run . -`.
