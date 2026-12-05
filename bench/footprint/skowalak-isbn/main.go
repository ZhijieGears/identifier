package main

import (
	skowalakisbn "github.com/skowalak/isbn"

	"github.com/ZhijieGears/identifier/v3/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) { _, _ = skowalakisbn.ISBN10(v); _, _ = skowalakisbn.ISBN13(v) })
}
