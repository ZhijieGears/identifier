// Command webfilter-luhn measures the resident memory of one candidate (package measure).
package main

import (
	webluhn "github.com/issue9/webfilter/luhn"

	"github.com/ZhijieGears/identifier/bench/footprint/measure"
)

func main() { measure.Run(func(v string) { webluhn.IsValid([]byte(v)) }) }
