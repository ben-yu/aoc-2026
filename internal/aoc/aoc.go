// Package aoc holds the small amount of shared plumbing every day needs.
// Keep puzzle-specific helpers out of here until you've needed them twice.
package aoc

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// ReadInput reads the puzzle input. It uses the first CLI arg if given
// ("-" means stdin), otherwise input.txt in the current directory.
func ReadInput() string {
	path := "input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	var b []byte
	var err error
	if path == "-" {
		b, err = io.ReadAll(os.Stdin)
	} else {
		b, err = os.ReadFile(path)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "reading input: %v\n(run `make input DAY=N` or pass a file path)\n", err)
		os.Exit(1)
	}
	return strings.TrimRight(string(b), "\n")
}

// Run times a solver and prints its answer.
func Run[T any](label string, f func(string) T, input string) {
	start := time.Now()
	ans := f(input)
	fmt.Printf("%s: %v  (%s)\n", label, ans, time.Since(start).Round(time.Microsecond))
}

// Lines splits input into lines.
func Lines(s string) []string {
	return strings.Split(strings.TrimRight(s, "\n"), "\n")
}

// Blocks splits input on blank lines.
func Blocks(s string) []string {
	return strings.Split(strings.TrimRight(s, "\n"), "\n\n")
}

var intRe = regexp.MustCompile(`-?\d+`)

// Ints pulls every integer out of a string, ignoring everything else.
func Ints(s string) []int {
	m := intRe.FindAllString(s, -1)
	out := make([]int, len(m))
	for i, v := range m {
		out[i] = Atoi(v)
	}
	return out
}

// Atoi panics on bad input, which is what you want in a puzzle.
func Atoi(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		panic(err)
	}
	return n
}

func Abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
