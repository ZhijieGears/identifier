// Command spanish-dni-validator measures the resident memory of one candidate (package measure).
package main

import (
	esnif "github.com/criptalia/spanish_dni_validator"

	"github.com/ZhijieGears/identifier/bench/footprint/measure"
)

func main() { measure.Run(func(v string) { esnif.IsValid(v) }) }
