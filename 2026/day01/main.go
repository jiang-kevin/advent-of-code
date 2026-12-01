package main

import (
	"fmt"
	"sort"
	"strconv"

	"advent-of-code/internal/aoc"
)

func part1(input string) int {
	ids := aoc.SplitLines(input)

	counts := make(map[string]int)
	for _, id := range ids {
		counts[id] += 1
	}

	type kv struct {
		Key   string
		Value int
	}

	var ss []kv
	for k, v := range counts {
		ss = append(ss, kv{k, v})
	}

	sort.Slice(ss, func(i, j int) bool {
		return ss[i].Value > ss[j].Value
	})

	solution := 1
	for i := range 3 {
		id, err := strconv.Atoi(ss[i].Key)
		if err != nil {
			fmt.Println(err)
			return 0
		}

		solution *= id
	}

	return solution
}

func part2(input string) int {
	ids := aoc.SplitLines(input)

	counts := make(map[string]int)
	for _, id := range ids {
		counts[id] += 1
	}

	type kv struct {
		Key   string
		Value int
	}

	var ss []kv
	for k, v := range counts {
		ss = append(ss, kv{k, v})
	}

	sort.Slice(ss, func(i, j int) bool {
		return ss[i].Value < ss[j].Value
	})

	solution := 1
	for i := range 3 {
		id, err := strconv.Atoi(ss[i].Key)
		if err != nil {
			fmt.Println(err)
			return 0
		}

		solution *= id
	}

	return solution
}

func main() {
	input := aoc.ReadInput()
	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
}
