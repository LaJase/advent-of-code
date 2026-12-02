#!/usr/bin/env bash
# Download the input of a day into 2026/puzzles/dayXX.txt
# Usage: bash 2026/init.sh 3
set -euo pipefail

if [ $# -ne 1 ]; then
	echo "usage: $0 <day>" >&2
	exit 1
fi

day=$((10#$1))
folder=$(cd "$(dirname "$0")" && pwd)
token_file="$(dirname "$folder")/session-token.txt"
out="$folder/puzzles/$(printf 'day%02d.txt' "$day")"

if [ ! -s "$token_file" ]; then
	echo "missing $token_file (your adventofcode.com 'session' cookie)" >&2
	exit 1
fi

mkdir -p "$folder/puzzles"
curl -fsS "https://adventofcode.com/2026/day/$day/input" \
	-H "cookie: session=$(cat "$token_file")" \
	-A "github.com/advent-of-code-go-runner" \
	-o "$out"
echo "input saved to $out"
