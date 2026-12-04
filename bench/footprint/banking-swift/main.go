// Command banking-swift measures the resident memory of one candidate (package measure).
package main

import (
	bankswift "github.com/jbub/banking/swift"

	"github.com/ZhijieGears/identifier/bench/footprint/measure"
)

func main() { measure.Run(func(v string) { _ = bankswift.Validate(v) }) }
