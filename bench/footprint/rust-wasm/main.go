package main

import (
	"context"

	"github.com/ZhijieGears/identifier/bench/footprint/measure"
	"github.com/ZhijieGears/identifier/bench/rustcall"
)

func main() {
	f, err := rustcall.Wasm(1, 1024)
	if err != nil {
		panic(err)
	}
	measure.Run(func(v string) { _, _ = f(context.Background(), []string{v}) })
}
