package main

import (
	trisalei "github.com/trisacrypto/lei"

	"github.com/ZhijieGears/identifier/v3/bench/footprint/measure"
)

func main() { measure.Run(func(v string) { _, _ = trisalei.Parse(v) }) }
