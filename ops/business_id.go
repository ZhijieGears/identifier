package ops

import "github.com/ZhijieGears/identifier/gen"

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
