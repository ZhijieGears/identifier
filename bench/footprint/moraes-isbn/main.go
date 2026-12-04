// Command moraes-isbn measures the resident memory of one candidate (package measure).
package main

import (
	moraesisbn "github.com/moraes/isbn"

	"github.com/ZhijieGears/identifier/bench/footprint/measure"
)

func main() { measure.Run(func(v string) { moraesisbn.Validate(v) }) }
