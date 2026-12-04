#!/usr/bin/env bash
# One measurement round: the comparison benchmark in the performance power profile, then the
# resident memory of each candidate. Usage, from the Gear's root: bench/run.sh bench/results/round-N.txt
set -euo pipefail
out=$(realpath -m "${1:?output file}")
mkdir -p "$(dirname "$out")"
prev=$(powerprofilesctl get 2>/dev/null || echo none)
restore() { if [ "$prev" != none ]; then powerprofilesctl set "$prev"; fi; }
trap restore EXIT
if [ "$prev" != none ]; then powerprofilesctl set performance; fi
cd bench
bin=$(mktemp -d)
trap 'restore; rm -rf "$bin"' EXIT
for d in footprint/*/; do
  n=$(basename "$d")
  [ "$n" = measure ] || go build -o "$bin/$n" "./$d"
done
{
  echo "# power profile: $(powerprofilesctl get 2>/dev/null || echo unknown) (was $prev)"
  echo "# $(go version); $(grep -m1 'model name' /proc/cpuinfo | cut -d: -f2 | xargs); $(uname -r)"
  echo "# commit $(git rev-parse --short HEAD); $(date -u +%Y-%m-%dT%H:%M:%SZ)"
  go test ./compare -run '^$' -bench . -count 5
  for p in "$bin"/*; do
    echo "footprint $(basename "$p") $("$p")"
  done
} | tee "$out"
