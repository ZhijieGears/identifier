package main

import (
	"github.com/robfordww/finident"

	"github.com/ZhijieGears/identifier/v3/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) { _, _ = finident.ValidateLEI(v); _, _ = finident.ValidateISIN(v) })
}
