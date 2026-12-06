package main

import (
	"github.com/ZhijieGears/identifier/v3/bench/adapt/own"
	"github.com/ZhijieGears/identifier/v3/bench/footprint/measure"
)

func main() { measure.Run("中国居民身份证", own.Prepare, own.PersonalID) }
