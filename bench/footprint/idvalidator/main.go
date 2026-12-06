package main

import (
	"github.com/ZhijieGears/identifier/v3/bench/adapt/idvalidator"
	"github.com/ZhijieGears/identifier/v3/bench/footprint/measure"
)

func main() { measure.Run("中国居民身份证", idvalidator.Prepare, idvalidator.Run) }
