// Command rust-cgo measures the resident memory of one candidate (package measure): the Go heap only;
// the Rust check itself allocates nothing.
package main

import (
	"context"

	"github.com/ZhijieGears/identifier/bench/footprint/measure"
	"github.com/ZhijieGears/identifier/bench/rustcall"
)

func main() {
	measure.Run(func(v string) { _, _ = rustcall.Cgo(context.Background(), []string{v}) })
}
