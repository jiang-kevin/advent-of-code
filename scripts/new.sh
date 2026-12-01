#!/usr/bin/env bash
# Scaffold a new day: ./scripts/new.sh <day> [year]
# If AOC_SESSION is set (in the environment or .env), also downloads input.txt.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
day="${1:?usage: $0 <day> [year]}"
year="${2:-2026}"
dir="$root/$year/$(printf 'day%02d' "$((10#$day))")"

if [[ -e "$dir" ]]; then
	echo "$dir already exists" >&2
else
	mkdir -p "$dir"
	cp "$root/scripts/template/main.go.tmpl" "$dir/main.go"
	cp "$root/scripts/template/main_test.go.tmpl" "$dir/main_test.go"
	echo "created $dir"
fi

if [[ -f "$root/.env" ]]; then
	source "$root/.env"
fi
if [[ -n "${AOC_SESSION:-}" && ! -f "$dir/input.txt" ]]; then
	curl -fsS \
		-A "${AOC_USER_AGENT:-personal advent-of-code input fetcher}" \
		-b "session=$AOC_SESSION" \
		"https://adventofcode.com/$year/day/$((10#$day))/input" \
		-o "$dir/input.txt" && echo "downloaded $dir/input.txt"
fi
