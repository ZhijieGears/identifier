package ops

import (
	"strings"
	"unicode/utf8"

	"github.com/ZhijieGears/identifier/gen"
)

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

// GA 36-2018 table 2.
const cnProvinces = "京津冀晋蒙辽吉黑沪苏浙皖闽赣鲁豫鄂湘粤桂琼渝川贵云藏陕甘青宁新"

// GA 36-2018 5.10: the suffixes of special plates.
var cnSuffixes = map[rune]string{
	'学': PlateCnCoach, '警': PlateCnPolice, '挂': PlateCnTrailer, '港': PlateCnHongKong,
	'澳': PlateCnMacao, '试': PlateCnTest, '超': PlateCnOversize,
}

// New energy serial letters: GA 36-2018 table 5 (large, last position) and table 6 as amended by
// amendment No. 2 (small, first position).
const (
	cnLargeElectric    = "DABCE"
	cnLargeNonElectric = "FGHJK"
	cnSmallElectric    = "DABCEPQRST"
	cnSmallNonElectric = "FGHJKLMN"
)

func serialLetter(c byte) bool { return c >= 'A' && c <= 'Z' && c != 'I' && c != 'O' }
func digit(c byte) bool        { return c >= '0' && c <= '9' }

// cnSerial checks a 4- or 5-character serial: digits with at most two letters, never I or O (table 3).
func cnSerial(s string) bool {
	letters := 0
	for i := 0; i < len(s); i++ {
		switch {
		case digit(s[i]):
		case serialLetter(s[i]):
			letters++
		default:
			return false
		}
	}
	return letters <= 2
}

func cnPlate(v string) (scheme, region, authority, serial, energy string, ps problems) {
	first, size := utf8.DecodeRuneInString(v)
	if !strings.ContainsRune(cnProvinces, first) {
		if first >= 0x80 {
			return "", "", "", "", "", problems{ProblemRegionCode}
		}
		return "", "", "", "", "", problems{ProblemCharset}
	}
	rest := v[size:]
	if rest == "" || rest[0] < 'A' || rest[0] > 'Z' {
		return "", "", "", "", "", problems{ProblemCharset}
	}
	region, authority, rest = string(first), rest[:1], rest[1:]
	last, lsize := utf8.DecodeLastRuneInString(rest)
	if s, ok := cnSuffixes[last]; ok {
		serial = rest[:len(rest)-lsize]
		if len(serial) != 4 && len(serial) != 5 {
			return "", "", "", "", "", problems{ProblemLength}
		}
		if !cnSerial(serial) {
			return "", "", "", "", "", problems{ProblemCharset}
		}
		return s, region, authority, serial, "", nil
	}
	serial = rest
	switch len(serial) {
	case 5:
		if !cnSerial(serial) {
			return "", "", "", "", "", problems{ProblemCharset}
		}
		return PlateCnOrdinary, region, authority, serial, "", nil
	case 6:
		switch {
		case allDigits(serial[:5]) && strings.IndexByte(cnLargeElectric, serial[5]) >= 0:
			return PlateCnNewEnergyLarge, region, authority, serial, "electric", nil
		case allDigits(serial[:5]) && strings.IndexByte(cnLargeNonElectric, serial[5]) >= 0:
			return PlateCnNewEnergyLarge, region, authority, serial, "non_electric", nil
		case allDigits(serial[2:]) && (digit(serial[1]) || serialLetter(serial[1])):
			if strings.IndexByte(cnSmallElectric, serial[0]) >= 0 {
				return PlateCnNewEnergySmall, region, authority, serial, "electric", nil
			}
			if strings.IndexByte(cnSmallNonElectric, serial[0]) >= 0 {
				return PlateCnNewEnergySmall, region, authority, serial, "non_electric", nil
			}
		}
		return "", "", "", "", "", problems{ProblemCharset}
	}
	return "", "", "", "", "", problems{ProblemLength}
}

// Province letters of RGV annex XVIII II.A, with those replaced before 2000 (GE, OR, PM).
var esProvinces = map[string]bool{
	"VI": true, "AB": true, "A": true, "AL": true, "O": true, "AV": true, "BA": true, "B": true, "BU": true,
	"CC": true, "CA": true, "S": true, "CS": true, "CR": true, "CO": true, "C": true, "CU": true, "GI": true,
	"GR": true, "GU": true, "SS": true, "H": true, "HU": true, "IB": true, "J": true, "LE": true, "L": true,
	"LU": true, "M": true, "MA": true, "MU": true, "NA": true, "OU": true, "P": true, "GC": true, "PO": true,
	"LO": true, "SA": true, "TF": true, "SG": true, "SE": true, "SO": true, "T": true, "TE": true, "TO": true,
	"V": true, "VA": true, "BI": true, "ZA": true, "Z": true, "CE": true, "ML": true,
	"GE": true, "OR": true, "PM": true,
}

// Province letters used only before 1971.
var esProvincesNumeric = map[string]bool{"ALB": true, "CAC": true, "CAS": true, "SEG": true, "TER": true, "PA": true}

// The type letter before the number of the national-format plates other than ordinary ones (annex XVIII).
var esTypes = map[byte]string{
	'E': PlateEsSpecial, 'R': PlateEsTrailer, 'C': PlateEsMoped, 'T': PlateEsTourist, 'H': PlateEsHistoric,
	'P': PlateEsTemporaryPrivate, 'S': PlateEsTemporaryCompany, 'V': PlateEsTemporaryCompany,
}

// esSplit splits a compacted plate into up to three leading letters, one to six digits and up to three
// trailing letters; ok is false for any other shape.
func esSplit(v string) (prefix, number, letters string, ok bool) {
	i := 0
	for i < len(v) && v[i] >= 'A' && v[i] <= 'Z' {
		i++
	}
	j := i
	for j < len(v) && digit(v[j]) {
		j++
	}
	k := j
	for k < len(v) && v[k] >= 'A' && v[k] <= 'Z' {
		k++
	}
	if k != len(v) || i > 3 || j == i || j-i > 6 || k-j > 3 {
		return "", "", "", false
	}
	return v[:i], v[i:j], v[j:], true
}

// Consonants of the national format: no vowels, Ñ or Q.
func esConsonants(s string) bool {
	for i := 0; i < len(s); i++ {
		if strings.IndexByte("BCDFGHJKLMNPRSTVWXYZ", s[i]) < 0 {
			return false
		}
	}
	return true
}

// esProvincialLetters: Ñ, Q and R never ended a provincial plate; the second letter was never A, E, I or O;
// WC was not issued.
func esProvincialLetters(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] == 'Q' || s[i] == 'R' || i == 1 && strings.IndexByte("AEIO", s[i]) >= 0 {
			return false
		}
	}
	return s != "WC"
}

func esPlate(v string) (scheme, region, serial string, ps problems) {
	prefix, number, letters, ok := esSplit(v)
	if !ok {
		return "", "", "", problems{ProblemCharset}
	}
	switch {
	case prefix == "" && len(number) == 4 && len(letters) == 3:
		if !esConsonants(letters) {
			return "", "", "", problems{ProblemCharset}
		}
		return PlateEsOrdinary, "", number + letters, nil
	case len(prefix) == 1 && len(number) == 4 && len(letters) == 3 && esTypes[prefix[0]] != "":
		if !esConsonants(letters) {
			return "", "", "", problems{ProblemCharset}
		}
		return esTypes[prefix[0]], "", number + letters, nil
	case prefix != "" && len(number) == 4 && (len(letters) == 1 || len(letters) == 2):
		if !esProvinces[prefix] {
			return "", "", "", problems{ProblemRegionCode}
		}
		if !esProvincialLetters(letters) {
			return "", "", "", problems{ProblemCharset}
		}
		return PlateEsProvincial, prefix, number + letters, nil
	case prefix != "" && letters == "" && number[0] != '0':
		if !esProvinces[prefix] && !esProvincesNumeric[prefix] {
			return "", "", "", problems{ProblemRegionCode}
		}
		return PlateEsProvincialNumeric, prefix, number, nil
	}
	return "", "", "", problems{ProblemLength}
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
