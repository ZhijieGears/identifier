// Command own measures the resident memory of one candidate (package measure).
package main

import (
	"time"

	"github.com/ZhijieGears/identifier/gen"
	"github.com/ZhijieGears/identifier/ops"

	"github.com/ZhijieGears/identifier/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) {
		for _, c := range []gen.CountryCheckRequestCountry{gen.CountryCheckRequestCountryCN, gen.CountryCheckRequestCountryES} {
			ops.PersonalID(c, v, time.Now())
			ops.BusinessID(c, v)
			ops.Plate(c, v)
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
	})
}
