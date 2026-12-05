package main

import (
	"time"

	"github.com/ZhijieGears/identifier/v3/gen"
	"github.com/ZhijieGears/identifier/v3/ops"

	"github.com/ZhijieGears/identifier/v3/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) {
		for _, c := range []gen.CountryCheckRequestCountry{gen.CountryCheckRequestCountryCN, gen.CountryCheckRequestCountryES} {
			ops.PersonalID(c, v, time.Now())
			ops.BusinessID(c, v)
			ops.Plate(c, v)
			ops.TravelDocument(c, v)
		}
		ops.BankCard(v)
		ops.Iban(v)
		ops.Bic(v)
		ops.Vin(v, true)
		ops.Container(v)
		ops.Isbn(v)
		ops.Imei(v)
		ops.Lei(v)
		ops.Isin(v)
		ops.Waybill(v)
		ops.Mrz(v, time.Now())
		ops.Standard(v, time.Now(), nil)
	})
}
