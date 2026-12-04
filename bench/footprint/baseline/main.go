// Command baseline measures the resident memory of one candidate (package measure).
package main

import (
	"github.com/ZhijieGears/identifier/bench/footprint/measure"
)

func main() { measure.Run(func(v string) {}) }
