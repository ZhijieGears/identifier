package main

import (
	phonenumbers "github.com/ttacon/libphonenumber"

	"github.com/ZhijieGears/identifier/v3/bench/footprint/measure"
)

func main() {
	measure.RunPhone(func(country, v string) {
		if n, err := phonenumbers.Parse(v, country); err == nil && phonenumbers.IsValidNumber(n) {
			_ = phonenumbers.Format(n, phonenumbers.INTERNATIONAL)
			_ = phonenumbers.Format(n, phonenumbers.NATIONAL)
			_ = phonenumbers.GetNumberType(n)
		}
	})
}
