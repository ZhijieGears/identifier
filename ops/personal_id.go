package ops

import (
	"strings"
	"time"

	"github.com/ZhijieGears/identifier/v3/gen"
)

const (
	PersonalCnResidentID                 = "cn_resident_id"
	PersonalCnResidencePermit            = "cn_residence_permit"
	PersonalCnForeignPermanentResident   = "cn_foreign_permanent_resident"
	PersonalCnForeignPermanentResident15 = "cn_foreign_permanent_resident_15"
	PersonalEsDni                        = "es_dni"
	PersonalEsNie                        = "es_nie"
)

var PersonalSchemes = []string{
	PersonalCnResidentID, PersonalCnResidencePermit, PersonalCnForeignPermanentResident,
	PersonalCnForeignPermanentResident15, PersonalEsDni, PersonalEsNie,
}

func PersonalID(country gen.CountryCheckRequestCountry, value string, today time.Time) gen.PersonalIdResult {
	if country == gen.CountryCheckRequestCountryES {
		return EsPersonalID(value)
	}
	v := strings.TrimSpace(value)
	switch {
	case len(v) == 18 && v[0] == '9':
		return CnPermanentResident(value, today)
	case len(v) == 15 && isLetter(v[0]):
		return CnPermanentResident15(value)
	}
	return CnResidentID(value, today)
}
