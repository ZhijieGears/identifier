package main

import (
	"github.com/osamingo/checkdigit"

	"github.com/ZhijieGears/identifier/v3/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) {
		checkdigit.NewISBN10().Verify(v)
		checkdigit.NewISBN13().Verify(v)
		checkdigit.NewLuhn().Verify(v)
	})
}
