// Command mimir measures the resident memory of one candidate (package measure).
package main

import (
	"github.com/vdlbk/mimir"

	"github.com/ZhijieGears/identifier/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) { _, _, _ = mimir.GetPaymentCardCheckDigits(v); _ = mimir.IsIBANValid(v) })
}
