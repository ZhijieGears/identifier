package main

import (
	"github.com/ZhijieGears/identifier/v3/bench/adapt/own"
	"github.com/ZhijieGears/identifier/v3/bench/footprint/measure"
)

func main() { measure.Run("ISBN", own.Prepare, own.Isbn) }
