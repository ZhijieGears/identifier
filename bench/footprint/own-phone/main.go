package main

import (
	"github.com/ZhijieGears/identifier/v3/ops"

	"github.com/ZhijieGears/identifier/v3/bench/footprint/measure"
	"github.com/ZhijieGears/identifier/v3/bench/phonepack"
)

func main() {
	phones := phonepack.Open("..")
	measure.RunPhone(func(country, v string) { _, _ = ops.Phone(phones, country, v) })
}
