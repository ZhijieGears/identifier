package finident

import (
	"github.com/robfordww/finident"

	"github.com/ZhijieGears/identifier/v3/bench/adapt/value"
)

var Prepare = value.Prepare

func Isin(in any) any {
	ok, _ := finident.ValidateISIN(value.Drop(value.Of(in).Value, " "))
	return ok
}
