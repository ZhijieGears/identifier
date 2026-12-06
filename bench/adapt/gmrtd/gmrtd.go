package gmrtd

import (
	"github.com/gmrtd/gmrtd/mrz"

	"github.com/ZhijieGears/identifier/v3/bench/adapt/value"
)

var Prepare = value.Prepare

func Run(in any) any {
	_, err := mrz.MrzDecode(value.MRZ(value.Of(in).Value))
	return err == nil
}
