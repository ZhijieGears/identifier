package main

import (
	mavbic "github.com/mavolin/standards/bic"

	"github.com/ZhijieGears/identifier/v3/bench/footprint/measure"
)

func main() { measure.Run(func(v string) { mavbic.IsValid(v) }) }
