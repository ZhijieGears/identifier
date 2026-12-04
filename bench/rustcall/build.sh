#!/usr/bin/env bash
# Builds the Rust version (lang/rust): the server, the static library cgo links and the WebAssembly
# module, which it copies next to rustcall.go for go:embed. Run from bench/ before building anything
# that imports rustcall (compare, lang, the rust-* footprint programs).
set -euo pipefail
cd "$(dirname "$0")/../lang/rust"
cargo build --release --quiet
cargo build --release --quiet --lib --target wasm32-unknown-unknown
cp target/wasm32-unknown-unknown/release/identifier_rs.wasm ../../rustcall/identifier_rs.wasm
