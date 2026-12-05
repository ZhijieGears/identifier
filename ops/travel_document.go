package ops

import "github.com/ZhijieGears/identifier/v3/gen"

const (
	TravelCnPassport                = "cn_passport"
	TravelCnPassportG               = "cn_passport_g"
	TravelCnHkMacaoPermit           = "cn_hk_macao_permit"
	TravelCnTaiwanPermit            = "cn_taiwan_permit"
	TravelCnTaiwanPermitT           = "cn_taiwan_permit_t"
	TravelCnHomeReturnPermit        = "cn_home_return_permit"
	TravelCnHomeReturnPermitForeign = "cn_home_return_permit_foreign"
	TravelCnTaiwanResidentPermit    = "cn_taiwan_resident_permit"
	TravelEsPassport                = "es_passport"
)

var TravelSchemes = []string{
	TravelCnPassport, TravelCnPassportG, TravelCnHkMacaoPermit, TravelCnTaiwanPermit, TravelCnTaiwanPermitT,
	TravelCnHomeReturnPermit, TravelCnHomeReturnPermitForeign, TravelCnTaiwanResidentPermit, TravelEsPassport,
}

type travelDoc struct {
	scheme, number, region string
	count                  int
	hasCount               bool
}

func TravelDocument(country gen.CountryCheckRequestCountry, value string) gen.TravelDocumentResult {
	r := gen.TravelDocumentResult{Value: value, Problems: []gen.ValueProblem{}}
	v := compact(value, " -")
	if v == "" {
		r.Problems = []gen.ValueProblem{ProblemEmpty}
		return r
	}
	var d travelDoc
	var p gen.ValueProblem
	if country == gen.CountryCheckRequestCountryES {
		d, p = esTravelDocument(v)
	} else {
		d, p = cnTravelDocument(v)
	}
	if p != "" {
		r.Problems = []gen.ValueProblem{p}
		return r
	}
	r.Valid = true
	r.Normalized = gen.NewOptString(d.number)
	r.Scheme = gen.NewOptString(d.scheme)
	if d.region != "" {
		r.Region = gen.NewOptString(d.region)
	}
	if d.hasCount {
		r.IssueCount = gen.NewOptInt(d.count)
	}
	return r
}
