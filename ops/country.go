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

// BusinessID checks a business number; for China the length tells a credit code (18) from an organization code.
func BusinessID(country gen.CountryCheckRequestCountry, value string) gen.BusinessIdResult {
	if country == gen.CountryCheckRequestCountryES {
		return EsNif(value)
	}
	if len(compact(value, "")) == 18 {
		return Uscc(value)
	}
	return OrgCode(value)
}
