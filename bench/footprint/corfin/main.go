package main

import (
	"cmdscale.com/corfin"

	"github.com/ZhijieGears/identifier/bench/footprint/measure"
)

func main() { measure.Run(func(v string) { _, _ = corfin.NewISIN(v) }) }
