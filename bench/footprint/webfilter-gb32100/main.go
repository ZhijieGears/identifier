// Command webfilter-gb32100 measures the resident memory of one candidate (package measure).
package main

import (
	webgb32100 "github.com/issue9/webfilter/gb32100"

	"github.com/ZhijieGears/identifier/bench/footprint/measure"
)

func main() { measure.Run(func(v string) { webgb32100.IsValid([]byte(v)) }) }
