package mimir

import (
	"github.com/vdlbk/mimir"

	"github.com/ZhijieGears/identifier/v3/bench/adapt/value"
)

var Prepare = value.Prepare

func Card(in any) any {
	want, got, err := mimir.GetPaymentCardCheckDigits(value.Drop(value.Of(in).Value, " -"))
	return err == nil && want == got
}

func Iban(in any) any { return mimir.IsIBANValid(value.Drop(value.Of(in).Value, " ")) == nil }
