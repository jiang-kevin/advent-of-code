// Package aoc holds small shared helpers for reading puzzle input.
package aoc

import (
	"os"
	"strings"
)

// ReadInput returns the contents of the file named by the first CLI argument,
// or "input.txt" in the current directory if none is given. The trailing
// newline is trimmed.
func ReadInput() string {
	path := "input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return strings.TrimRight(string(data), "\n")
}

func SplitLines(input string) []string {
	arr := strings.Split(input, "\n")
	return arr
}
