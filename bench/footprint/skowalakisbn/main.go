package main

import (
	"github.com/ZhijieGears/identifier/v3/bench/adapt/skowalakisbn"
	"github.com/ZhijieGears/identifier/v3/bench/footprint/measure"
)

func main() { measure.Run("ISBN", skowalakisbn.Prepare, skowalakisbn.Run) }
