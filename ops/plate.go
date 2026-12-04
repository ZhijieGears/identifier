package ops

import "github.com/ZhijieGears/identifier/gen"

// Plate schemes; the contract declares them as an extensible enum, TestSchemesMatchContract keeps them equal.
const (
	PlateCnOrdinary          = "cn_ordinary"
	PlateCnNewEnergySmall    = "cn_new_energy_small"
	PlateCnNewEnergyLarge    = "cn_new_energy_large"
	PlateCnCoach             = "cn_coach"
	PlateCnPolice            = "cn_police"
	PlateCnTrailer           = "cn_trailer"
	PlateCnHongKong          = "cn_hong_kong"
	PlateCnMacao             = "cn_macao"
	PlateCnTest              = "cn_test"
	PlateCnOversize          = "cn_oversize"
	PlateEsOrdinary          = "es_ordinary"
	PlateEsSpecial           = "es_special"
	PlateEsTrailer           = "es_trailer"
	PlateEsMoped             = "es_moped"
	PlateEsTourist           = "es_tourist"
	PlateEsHistoric          = "es_historic"
	PlateEsTemporaryPrivate  = "es_temporary_private"
	PlateEsTemporaryCompany  = "es_temporary_company"
	PlateEsProvincial        = "es_provincial"
	PlateEsProvincialNumeric = "es_provincial_numeric"
)

// PlateSchemes lists every scheme in the contract's order.
var PlateSchemes = []string{
	PlateCnOrdinary, PlateCnNewEnergySmall, PlateCnNewEnergyLarge, PlateCnCoach, PlateCnPolice, PlateCnTrailer,
	PlateCnHongKong, PlateCnMacao, PlateCnTest, PlateCnOversize, PlateEsOrdinary, PlateEsSpecial, PlateEsTrailer,
	PlateEsMoped, PlateEsTourist, PlateEsHistoric, PlateEsTemporaryPrivate, PlateEsTemporaryCompany,
	PlateEsProvincial, PlateEsProvincialNumeric,
}

// Plate checks a registration plate number of a country.
func Plate(country gen.CountryCheckRequestCountry, value string) gen.PlateResult {
	r := gen.PlateResult{Value: value}
	v := compact(value, " -·•.")
	if v == "" {
		r.Problems = []gen.ValueProblem{ProblemEmpty}
		return r
	}
	var scheme, region, authority, serial, energy string
	var ps problems
	if country == gen.CountryCheckRequestCountryES {
		scheme, region, serial, ps = esPlate(v)
	} else {
		scheme, region, authority, serial, energy, ps = cnPlate(v)
	}
	if len(ps) > 0 {
		r.Problems = ps
		return r
	}
	r.Valid = true
	r.Problems = []gen.ValueProblem{}
	r.Normalized = gen.NewOptString(v)
	r.Scheme = gen.NewOptString(scheme)
	r.Serial = gen.NewOptString(serial)
	if region != "" {
		r.Region = gen.NewOptString(region)
	}
	if authority != "" {
		r.IssuingAuthority = gen.NewOptString(authority)
	}
	if energy != "" {
		r.Energy = gen.NewOptPlateResultEnergy(gen.PlateResultEnergy(energy))
	}
	return r
}
