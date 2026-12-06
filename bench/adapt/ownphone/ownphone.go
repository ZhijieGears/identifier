package ownphone

import (
	"path/filepath"
	"sync"

	"github.com/ZhijieGears/identifier/v3/ops"

	"github.com/ZhijieGears/identifier/v3/bench/adapt/value"
	"github.com/ZhijieGears/identifier/v3/bench/phonepack"
)

var phones = sync.OnceValue(func() *ops.Phones { return phonepack.Open(filepath.Join("..", "..")) })

type phone struct {
	phones *ops.Phones
	in     value.Input
}

func Prepare(c map[string]any) any {
	return phone{phones(), value.Of(value.Prepare(c))}
}

func Run(in any) any {
	p, _ := in.(phone)
	r, err := ops.Phone(p.phones, p.in.Country, p.in.Value)
	if err != nil {
		panic(err)
	}
	if !r.Valid {
		return "invalid"
	}
	return value.Phone(r.Normalized.Value, r.International.Value, r.National.Value, r.Rfc3966.Value, r.Type.Value, r.Country.Value)
}
