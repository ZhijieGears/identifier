// Command gmrtd-mrz measures the resident memory of one candidate (package measure).
package main

import (
	gmrtdmrz "github.com/gmrtd/gmrtd/mrz"

	"github.com/ZhijieGears/identifier/bench/footprint/measure"
)

func main() { measure.Run(func(v string) { _, _ = gmrtdmrz.MrzDecode(v) }) }
