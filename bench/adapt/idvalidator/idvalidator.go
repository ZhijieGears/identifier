package idvalidator

import (
	idvalidator "github.com/guanguans/id-validator"

	"github.com/ZhijieGears/identifier/v3/bench/adapt/value"
)

var Prepare = value.Prepare

func Run(in any) any { return idvalidator.IsValid(value.Upper(value.Of(in).Value), false) }
