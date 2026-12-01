#!/usr/bin/env bash
# Scaffold a day: ./scripts/new.sh 5
set -euo pipefail
cd "$(dirname "$0")/.."

n="${1:?usage: new.sh DAY}"
n=$((10#$n))
dd=$(printf "%02d" "$n")
dir="days/day$dd"

if [[ -d "$dir" ]]; then
  echo "$dir already exists"
else
  mkdir -p "$dir"
  sed -e "s/__DAY__/$dd/g" -e "s/__DAYNUM__/$n/g" templates/main.go.tmpl > "$dir/main.go"
  cp templates/main_test.go.tmpl "$dir/main_test.go"
  echo "created $dir"
fi

./scripts/fetch.sh "$n" || true
