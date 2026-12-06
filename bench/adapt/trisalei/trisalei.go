package trisalei

import (
	"github.com/trisacrypto/lei"

	"github.com/ZhijieGears/identifier/v3/bench/adapt/value"
)

var Prepare = value.Prepare

func Run(in any) any {
	_, err := lei.Parse(value.Drop(value.Of(in).Value, " "))
	return err == nil
}
