package main

import (
	esnif "github.com/criptalia/spanish_dni_validator"

	"github.com/ZhijieGears/identifier/v3/bench/footprint/measure"
)

func main() { measure.Run(func(v string) { esnif.IsValid(v) }) }
