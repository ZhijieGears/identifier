#!/usr/bin/env bash
# One measurement round in the performance power profile: the comparison benchmark, then the resident
# memory of each candidate. Only the named parts are measured (all of them without names), as
# launchpad's docs/quality/testing.md section 4 asks: a change measures the parts it affects, and
# everything when the measuring code, Go or the dependencies change.
# Usage, from the Gear's root: bench/run.sh bench/results/<run>/round-N.txt [part ...]
set -euo pipefail
out=$(realpath -m "${1:?output file}")
shift
mkdir -p "$(dirname "$out")"
prev=$(powerprofilesctl get 2>/dev/null || echo none)
restore() { if [ "$prev" != none ]; then powerprofilesctl set "$prev"; fi; }
trap restore EXIT
if [ "$prev" != none ]; then powerprofilesctl set performance; fi
cd bench
rustcall/build.sh
bin=$(mktemp -d)
trap 'restore; rm -rf "$bin"' EXIT
programs=$(go run ./footprints "$@")
for n in $programs; do
  go build -o "$bin/$n" "./footprint/$n"
done
export PARTS
PARTS=$(printf '%s\n' "$@")
{
  echo "# power profile: $(powerprofilesctl get 2>/dev/null || echo unknown) (was $prev)"
  echo "# $(go version); $(grep -m1 'model name' /proc/cpuinfo | cut -d: -f2 | xargs); $(uname -r)"
  echo "# commit $(git rev-parse --short HEAD); $(date -u +%Y-%m-%dT%H:%M:%SZ)"
  echo "# parts: ${*:-all}"
  go test ./compare -run '^$' -bench . -count 5
  for n in $programs; do
    echo "footprint $n $("$bin/$n")"
  done
} | tee "$out"
