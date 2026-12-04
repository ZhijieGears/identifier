#!/usr/bin/env bash
# One round of the language comparison (bench/lang) in the performance power profile. Builds the Rust
# library, server and WebAssembly module, the Go Gear and the comparison program first.
# Usage, from the Gear's root: bench/lang/run.sh bench/results/<run>/round-N.txt
set -euo pipefail
out=$(realpath -m "${1:?output file}")
mkdir -p "$(dirname "$out")"
root=$(pwd)
bin=$(mktemp -d)
prev=$(powerprofilesctl get 2>/dev/null || echo none)
restore() { if [ "$prev" != none ]; then powerprofilesctl set "$prev"; fi; rm -rf "$bin"; }
trap restore EXIT
(cd bench/lang/rust && cargo build --release --quiet && cargo build --release --quiet --lib --target wasm32-unknown-unknown)
go build -o "$bin/gear-identifier" ./cmd/gear-identifier
(cd bench && go build -o "$bin/lang" ./lang)
if [ "$prev" != none ]; then powerprofilesctl set performance; fi
r=bench/lang/rust/target
{
  echo "# power profile: $(powerprofilesctl get 2>/dev/null || echo unknown) (was $prev)"
  echo "# $(go version); $(rustc --version); $(grep -m1 'model name' /proc/cpuinfo | cut -d: -f2 | xargs); $(uname -r)"
  echo "# commit $(git rev-parse --short HEAD); $(date -u +%Y-%m-%dT%H:%M:%SZ)"
  cd bench
  "$bin/lang" -go "$bin/gear-identifier" -rust "$root/$r/release/identifier-rs" \
    -wasm "$root/$r/wasm32-unknown-unknown/release/identifier_rs.wasm"
} | tee "$out"
