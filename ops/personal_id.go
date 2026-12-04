package ops

import (
	"time"

	"github.com/ZhijieGears/identifier/gen"
)

func PersonalID(country gen.CountryCheckRequestCountry, value string, today time.Time) gen.PersonalIdResult {
	if country == gen.CountryCheckRequestCountryES {
		return EsPersonalID(value)
	}
	return CnResidentID(value, today)
}
