// Command trisacrypto-lei measures the resident memory of one candidate (package measure).
package main

import (
	trisalei "github.com/trisacrypto/lei"

	"github.com/ZhijieGears/identifier/bench/footprint/measure"
)

func main() { measure.Run(func(v string) { _, _ = trisalei.Parse(v) }) }
