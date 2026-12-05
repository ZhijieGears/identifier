package main

import (
	maviban "github.com/mavolin/standards/iban"

	"github.com/ZhijieGears/identifier/v3/bench/footprint/measure"
)

func main() { measure.Run(func(v string) { maviban.IsValid(v) }) }
