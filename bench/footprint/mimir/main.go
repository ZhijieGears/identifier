package main

import (
	"github.com/vdlbk/mimir"

	"github.com/ZhijieGears/identifier/v3/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) { _, _, _ = mimir.GetPaymentCardCheckDigits(v); _ = mimir.IsIBANValid(v) })
}
