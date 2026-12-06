package own

import (
	"path/filepath"
	"sync"

	"github.com/ZhijieGears/identifier/v3/gen"
	"github.com/ZhijieGears/identifier/v3/ops"

	"github.com/ZhijieGears/identifier/v3/bench/adapt/value"
	"github.com/ZhijieGears/identifier/v3/bench/phonepack"
)

var Prepare = value.Prepare

func PersonalID(in any) any {
	v := value.Of(in)
	return ops.PersonalID(gen.CountryCheckRequestCountry(v.Country), v.Value, value.Today).Valid
}

func BusinessID(in any) any {
	v := value.Of(in)
	return ops.BusinessID(gen.CountryCheckRequestCountry(v.Country), v.Value).Valid
}

func Plate(in any) any {
	v := value.Of(in)
	return ops.Plate(gen.CountryCheckRequestCountry(v.Country), v.Value).Valid
}

func TravelDocument(in any) any {
	v := value.Of(in)
	return ops.TravelDocument(gen.CountryCheckRequestCountry(v.Country), v.Value).Valid
}

func BankCard(in any) any  { return ops.BankCard(value.Of(in).Value).Valid }
func Iban(in any) any      { return ops.Iban(value.Of(in).Value).Valid }
func Bic(in any) any       { return ops.Bic(value.Of(in).Value).Valid }
func Isbn(in any) any      { return ops.Isbn(value.Of(in).Value).Valid }
func Imei(in any) any      { return ops.Imei(value.Of(in).Value).Valid }
func Lei(in any) any       { return ops.Lei(value.Of(in).Value).Valid }
func Isin(in any) any      { return ops.Isin(value.Of(in).Value).Valid }
func Waybill(in any) any   { return ops.Waybill(value.Of(in).Value).Valid }
func Vin(in any) any       { return ops.Vin(value.Of(in).Value, true).Valid }
func Container(in any) any { return ops.Container(value.Of(in).Value).Valid }
func Mrz(in any) any       { return ops.Mrz(value.Of(in).Value, value.Today).Valid }
func Standard(in any) any  { return ops.Standard(value.Of(in).Value, value.Today, nil).Valid }

var phones = sync.OnceValue(func() *ops.Phones { return phonepack.Open(filepath.Join("..", "..")) })

type phone struct {
	phones *ops.Phones
	in     value.Input
}

// PreparePhone opens the phonemeta package built from the archived sources once, outside the timed calls.
func PreparePhone(c map[string]any) any {
	return phone{phones(), value.Of(value.Prepare(c))}
}

func Phone(in any) any {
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
