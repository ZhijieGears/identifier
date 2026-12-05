package main

import (
	"github.com/ZhijieGears/identifier/ops"

	"github.com/ZhijieGears/identifier/bench/footprint/measure"
	"github.com/ZhijieGears/identifier/bench/phonepack"
)

func main() {
	phones := phonepack.Open("..")
	measure.RunPhone(func(country, v string) { _, _ = ops.Phone(phones, country, v) })
}
