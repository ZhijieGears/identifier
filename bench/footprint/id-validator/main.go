package main

import (
	idvalidator "github.com/guanguans/id-validator"

	"github.com/ZhijieGears/identifier/bench/footprint/measure"
)

func main() { measure.Run(func(v string) { idvalidator.IsValid(v, false) }) }
