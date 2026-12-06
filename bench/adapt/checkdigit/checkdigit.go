package checkdigit

import (
	"github.com/osamingo/checkdigit"

	"github.com/ZhijieGears/identifier/v3/bench/adapt/value"
)

var Prepare = value.Prepare

func Imei(in any) any {
	v := value.Drop(value.Of(in).Value, " -/")
	return len(v) == 15 && checkdigit.NewLuhn().Verify(v)
}
