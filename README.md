# advent-of-code

Advent of Code solutions in Go, written by hand with no AI assistance.

## Layout

```
2026/dayNN/main.go       part1 / part2 + main
2026/dayNN/main_test.go  tests against the puzzle's example input
2026/dayNN/input.txt     your puzzle input (gitignored)
internal/aoc/            shared helpers
scripts/new.sh           scaffolds a new day from scripts/template/
```

## Usage

```sh
make new DAY=1    # create 2026/day01 (and fetch input if AOC_SESSION is set)
make test DAY=1   # run tests against the example
make run DAY=1    # run against input.txt
```

Add `YEAR=2025` to target another year.

### Auto-fetching input

Put your session cookie (the `session` cookie from adventofcode.com) in `.env`, which is gitignored:

```sh
AOC_SESSION=...
# optional; AoC asks automated tools to identify themselves
AOC_USER_AGENT="github.com/<you>/advent-of-code by <contact>"
```
