package standards

import (
	"github.com/mavolin/standards/bic"
	"github.com/mavolin/standards/iban"

	"github.com/ZhijieGears/identifier/v3/bench/adapt/value"
)

var Prepare = value.Prepare

func Iban(in any) any { return iban.IsValid(value.Drop(value.Of(in).Value, " ")) }

func Bic(in any) any { return bic.IsValid(value.Upper(value.Of(in).Value)) }
