package main

import (
	"github.com/ZhijieGears/identifier/v3/bench/adapt/trisalei"
	"github.com/ZhijieGears/identifier/v3/bench/footprint/measure"
)

func main() { measure.Run("LEI", trisalei.Prepare, trisalei.Run) }
