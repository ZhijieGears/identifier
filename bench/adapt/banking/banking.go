package banking

import (
	"github.com/jbub/banking/iban"
	"github.com/jbub/banking/swift"

	"github.com/ZhijieGears/identifier/v3/bench/adapt/value"
)

var Prepare = value.Prepare

func Iban(in any) any { return iban.Validate(value.Drop(value.Of(in).Value, " ")) == nil }

func Swift(in any) any { return swift.Validate(value.Upper(value.Of(in).Value)) == nil }
