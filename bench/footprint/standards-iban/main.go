// Command standards-iban measures the resident memory of one candidate (package measure).
package main

import (
	maviban "github.com/mavolin/standards/iban"

	"github.com/ZhijieGears/identifier/bench/footprint/measure"
)

func main() { measure.Run(func(v string) { maviban.IsValid(v) }) }
