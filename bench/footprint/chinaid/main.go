package main

import (
	"github.com/sleagon/chinaid"

	"github.com/ZhijieGears/identifier/v3/bench/footprint/measure"
)

func main() { measure.Run(func(v string) { chinaid.IDCard(v).Valid() }) }
