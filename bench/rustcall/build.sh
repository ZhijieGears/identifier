#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../lang/rust"
cargo build --release --quiet
cargo build --release --quiet --lib --target wasm32-unknown-unknown
cp target/wasm32-unknown-unknown/release/identifier_rs.wasm ../../rustcall/identifier_rs.wasm
