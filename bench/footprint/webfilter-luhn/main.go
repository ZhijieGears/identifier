package main

import (
	webluhn "github.com/issue9/webfilter/luhn"

	"github.com/ZhijieGears/identifier/v3/bench/footprint/measure"
)

func main() { measure.Run(func(v string) { webluhn.IsValid([]byte(v)) }) }
