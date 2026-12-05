package main

import (
	bankswift "github.com/jbub/banking/swift"

	"github.com/ZhijieGears/identifier/v3/bench/footprint/measure"
)

func main() { measure.Run(func(v string) { _ = bankswift.Validate(v) }) }
