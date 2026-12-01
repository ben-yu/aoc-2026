#!/usr/bin/env bash
# Download your puzzle input: ./scripts/fetch.sh 5
# Needs AOC_SESSION in .env (the "session" cookie from adventofcode.com).
set -euo pipefail
cd "$(dirname "$0")/.."

n="${1:?usage: fetch.sh DAY}"
n=$((10#$n))
dd=$(printf "%02d" "$n")
out="days/day$dd/input.txt"

[[ -f .env ]] && set -a && source .env && set +a

if [[ -z "${AOC_SESSION:-}" ]]; then
  echo "AOC_SESSION not set; skipping input download (see .env.example)"
  exit 1
fi
if [[ -s "$out" ]]; then
  echo "$out already downloaded"
  exit 0
fi

mkdir -p "$(dirname "$out")"
# AoC asks automated tools to identify themselves and not hammer the server.
curl -sSf \
  -A "${AOC_USER_AGENT:-aoc-2026 input fetcher}" \
  --cookie "session=$AOC_SESSION" \
  "https://adventofcode.com/2026/day/$n/input" -o "$out"
echo "saved $out"
