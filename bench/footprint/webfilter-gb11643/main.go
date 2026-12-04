// Command webfilter-gb11643 measures the resident memory of one candidate (package measure).
package main

import (
	webgb11643 "github.com/issue9/webfilter/gb11643"

	"github.com/ZhijieGears/identifier/bench/footprint/measure"
)

func main() { measure.Run(func(v string) { webgb11643.IsValid([]byte(v)) }) }
