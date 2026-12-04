// Command finident measures the resident memory of one candidate (package measure).
package main

import (
	"github.com/robfordww/finident"

	"github.com/ZhijieGears/identifier/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) { _, _ = finident.ValidateLEI(v); _, _ = finident.ValidateISIN(v) })
}
