package ops

import "github.com/ZhijieGears/identifier/v3/gen"

const (
	BusinessCnUscc      = "cn_uscc"
	BusinessCnOrgCode   = "cn_org_code"
	BusinessEsNifEntity = "es_nif_entity"
	BusinessEsNifPerson = "es_nif_person"
)

var BusinessSchemes = []string{BusinessCnUscc, BusinessCnOrgCode, BusinessEsNifEntity, BusinessEsNifPerson}

func BusinessID(country gen.CountryCheckRequestCountry, value string) gen.BusinessIdResult {
	if country == gen.CountryCheckRequestCountryES {
		return EsNif(value)
	}
	if len(compact(value, "")) == 18 {
		return Uscc(value)
	}
	return OrgCode(value)
}
