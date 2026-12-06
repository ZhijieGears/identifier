package chinaid

import (
	"github.com/sleagon/chinaid"

	"github.com/ZhijieGears/identifier/v3/bench/adapt/value"
)

var Prepare = value.Prepare

func Run(in any) any { return chinaid.IDCard(value.Upper(value.Of(in).Value)).Valid() }
