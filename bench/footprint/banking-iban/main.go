// Command banking-iban measures the resident memory of one candidate (package measure).
package main

import (
	bankiban "github.com/jbub/banking/iban"

	"github.com/ZhijieGears/identifier/bench/footprint/measure"
)

func main() { measure.Run(func(v string) { _ = bankiban.Validate(v) }) }
