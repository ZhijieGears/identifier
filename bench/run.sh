#!/usr/bin/env bash
# Times the candidates in performance power mode, restoring the previous mode on exit.
# Usage: bench/run.sh <output-file>   (run from the repository root)
set -euo pipefail
out=${1:?output file}
mkdir -p "$(dirname "$out")"
prev=$(powerprofilesctl get 2>/dev/null || echo none)
restore() { [ "$prev" != none ] && powerprofilesctl set "$prev"; }
trap restore EXIT
[ "$prev" != none ] && powerprofilesctl set performance
{
  echo "# power profile: $(powerprofilesctl get 2>/dev/null || echo unknown) (was $prev)"
  echo "# $(go version); $(grep -m1 'model name' /proc/cpuinfo | cut -d: -f2 | xargs); $(uname -r)"
  echo "# commit $(git rev-parse --short HEAD); $(date -u +%Y-%m-%dT%H:%M:%SZ)"
  (cd bench && go test ./compare -run '^$' -bench . -benchmem -count 6)
} | tee "$out"
