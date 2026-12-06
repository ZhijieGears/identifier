package spanishdni

import (
	esnif "github.com/criptalia/spanish_dni_validator"

	"github.com/ZhijieGears/identifier/v3/bench/adapt/value"
)

var Prepare = value.Prepare

func Person(in any) any {
	v := value.Drop(value.Of(in).Value, " -.")
	return esnif.IsValidDni(v) || esnif.IsValidNie(v)
}

func Nif(in any) any { return esnif.IsValid(value.Drop(value.Of(in).Value, " -.")) }
