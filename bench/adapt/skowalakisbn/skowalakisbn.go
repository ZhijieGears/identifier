package skowalakisbn

import (
	"github.com/skowalak/isbn"

	"github.com/ZhijieGears/identifier/v3/bench/adapt/value"
)

var Prepare = value.Prepare

func Run(in any) any {
	v := value.Drop(value.Of(in).Value, " -")
	if len(v) == 10 {
		_, err := isbn.ISBN10(v)
		return err == nil
	}
	_, err := isbn.ISBN13(v)
	return err == nil
}
