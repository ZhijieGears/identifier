package corfin

import (
	"cmdscale.com/corfin"

	"github.com/ZhijieGears/identifier/v3/bench/adapt/value"
)

var Prepare = value.Prepare

func Run(in any) any {
	_, err := corfin.NewISIN(value.Drop(value.Of(in).Value, " "))
	return err == nil
}
