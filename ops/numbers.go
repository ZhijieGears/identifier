package ops

import (
	"github.com/mavolin/standards/iso3166"

	"github.com/ZhijieGears/identifier/gen"
)

func countryAssigned(c string) bool {
	code, err := iso3166.ParseAlpha2(c)
	return err == nil && code.Status == iso3166.OfficiallyAssigned
}

func result(v string, ps problems) (gen.OptString, []gen.ValueProblem, bool) {
	if len(ps) > 0 {
		return gen.OptString{}, ps, false
	}
	return gen.NewOptString(v), []gen.ValueProblem{}, true
}

func isbn10Check(nine string) byte {
	sum := 0
	for i := 0; i < 9; i++ {
		sum += (10 - i) * int(nine[i]-'0')
	}
	c := (11 - sum%11) % 11
	if c == 10 {
		return 'X'
	}
	return byte('0' + c)
}

func ean13Check(twelve string) byte {
	sum := 0
	for i := 0; i < 12; i++ {
		d := int(twelve[i] - '0')
		if i%2 == 1 {
			d *= 3
		}
		sum += d
	}
	return byte('0' + (10-sum%10)%10)
}

// Isbn checks an ISBN-10 or ISBN-13. A valid EAN-13 outside the book prefixes 978 and 979 is reported as
// category: a number, but not an ISBN.
func Isbn(value string) gen.IsbnResult {
	r := gen.IsbnResult{Value: value}
	v := compact(value, " -")
	var ps problems
	switch {
	case v == "":
		ps.add(gen.ValueProblemEmpty)
	case len(v) != 10 && len(v) != 13:
		ps.add(gen.ValueProblemLength)
	case len(v) == 10 && (!allDigits(v[:9]) || !(v[9] == 'X' || v[9] >= '0' && v[9] <= '9')),
		len(v) == 13 && !allDigits(v):
		ps.add(gen.ValueProblemCharset)
	case len(v) == 10 && isbn10Check(v[:9]) != v[9],
		len(v) == 13 && ean13Check(v[:12]) != v[12]:
		ps.add(gen.ValueProblemChecksum)
	case len(v) == 13 && v[:3] != "978" && v[:3] != "979":
		ps.add(gen.ValueProblemCategory)
	}
	isbn13 := v
	if len(ps) == 0 && len(v) == 10 {
		isbn13 = "978" + v[:9]
		isbn13 += string(ean13Check(isbn13))
	}
	r.Normalized, r.Problems, r.Valid = result(isbn13, ps)
	if !r.Valid {
		return r
	}
	r.Prefix = gen.NewOptString(isbn13[:3])
	r.FromIsbn10 = gen.NewOptBool(len(v) == 10)
	if isbn13[:3] == "978" {
		r.Isbn10 = gen.NewOptString(isbn13[3:12] + string(isbn10Check(isbn13[3:12])))
	}
	return r
}

// Imei checks a 15-digit IMEI or a 16-digit IMEISV; a 14-digit IMEI without its check digit is a length problem.
func Imei(value string) gen.ImeiResult {
	r := gen.ImeiResult{Value: value}
	v := compact(value, " -/")
	var ps problems
	switch {
	case v == "":
		ps.add(gen.ValueProblemEmpty)
	case !allDigits(v):
		ps.add(gen.ValueProblemCharset)
	case len(v) != 15 && len(v) != 16:
		ps.add(gen.ValueProblemLength)
	case len(v) == 15 && !luhnValid(v):
		ps.add(gen.ValueProblemChecksum)
	}
	r.Normalized, r.Problems, r.Valid = result(v, ps)
	if !r.Valid {
		return r
	}
	r.Tac = gen.NewOptString(v[:8])
	r.Serial = gen.NewOptString(v[8:14])
	if len(v) == 16 {
		r.Scheme = gen.NewOptImeiResultScheme(gen.ImeiResultSchemeImeisv)
		r.SoftwareVersion = gen.NewOptString(v[14:])
	} else {
		r.Scheme = gen.NewOptImeiResultScheme(gen.ImeiResultSchemeImei)
	}
	return r
}

// mod97 is ISO 7064 mod 97-10 over upper-case letters and digits, letters counting 10 to 35.
func mod97(v string) int {
	n := 0
	for i := 0; i < len(v); i++ {
		c := v[i]
		if c >= 'A' {
			n = (n*100 + int(c-'A') + 10) % 97
		} else {
			n = (n*10 + int(c-'0')) % 97
		}
	}
	return n
}

func allUpperAlnum(v string) bool {
	for i := 0; i < len(v); i++ {
		if !isUpperAlnum(v[i]) {
			return false
		}
	}
	return true
}

// Lei checks a Legal Entity Identifier. Characters 5 and 6 are not required to be 00: ISO 17442-1:2020 dropped
// that reservation and some LOUs issue other values.
func Lei(value string) gen.LeiResult {
	r := gen.LeiResult{Value: value}
	v := compact(value, " ")
	var ps problems
	switch {
	case v == "":
		ps.add(gen.ValueProblemEmpty)
	case len(v) != 20:
		ps.add(gen.ValueProblemLength)
	case !allUpperAlnum(v) || !allDigits(v[18:]):
		ps.add(gen.ValueProblemCharset)
	case mod97(v) != 1:
		ps.add(gen.ValueProblemChecksum)
	}
	r.Normalized, r.Problems, r.Valid = result(v, ps)
	if r.Valid {
		r.Lou = gen.NewOptString(v[:4])
		r.Entity = gen.NewOptString(v[4:18])
	}
	return r
}

// ISIN prefixes that are not ISO 3166-1 countries: EU, agency and internal codes, and XK for Kosovo.
var isinAgencies = map[string]bool{"EU": true, "QS": true, "QT": true, "XA": true, "XB": true, "XC": true, "XD": true, "XF": true, "XK": true, "XS": true}

// Isin checks an ISIN: letters become two digits (A = 10), then the Luhn check covers the whole number.
func Isin(value string) gen.IsinResult {
	r := gen.IsinResult{Value: value}
	v := compact(value, " ")
	var ps problems
	switch {
	case v == "":
		ps.add(gen.ValueProblemEmpty)
	case len(v) != 12:
		ps.add(gen.ValueProblemLength)
	case !(v[0] >= 'A' && v[0] <= 'Z' && v[1] >= 'A' && v[1] <= 'Z') || !allUpperAlnum(v[2:11]) || !allDigits(v[11:]):
		ps.add(gen.ValueProblemCharset)
	case !isinAgencies[v[:2]] && !countryAssigned(v[:2]):
		ps.add(gen.ValueProblemCountry)
	default:
		digits := make([]byte, 0, 24)
		for i := 0; i < len(v); i++ {
			if c := v[i]; c >= 'A' {
				n := int(c-'A') + 10
				digits = append(digits, byte('0'+n/10), byte('0'+n%10))
			} else {
				digits = append(digits, c)
			}
		}
		if !luhnValid(string(digits)) {
			ps.add(gen.ValueProblemChecksum)
		}
	}
	r.Normalized, r.Problems, r.Valid = result(v, ps)
	if r.Valid {
		r.Country = gen.NewOptString(v[:2])
		r.Nsin = gen.NewOptString(v[2:11])
	}
	return r
}

func s10Check(serial string) byte {
	weights := [8]int{8, 6, 4, 2, 3, 5, 9, 7}
	sum := 0
	for i := 0; i < 8; i++ {
		sum += weights[i] * int(serial[i]-'0')
	}
	switch c := 11 - sum%11; c {
	case 10:
		return '0'
	case 11:
		return '5'
	default:
		return byte('0' + c)
	}
}

func letters(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 'A' || s[i] > 'Z' {
			return false
		}
	}
	return true
}

// Waybill checks a UPU S10 item identifier (13 characters, starting with letters) or an IATA air waybill
// number (11 digits); the first character tells which.
func Waybill(value string) gen.WaybillResult {
	r := gen.WaybillResult{Value: value}
	v := compact(value, " -")
	var ps problems
	s10 := v != "" && v[0] >= 'A' && v[0] <= 'Z'
	switch {
	case v == "":
		ps.add(gen.ValueProblemEmpty)
	case s10 && len(v) != 13, !s10 && len(v) != 11:
		ps.add(gen.ValueProblemLength)
	case s10 && (!letters(v[:2]) || !allDigits(v[2:11]) || !letters(v[11:])), !s10 && !allDigits(v):
		ps.add(gen.ValueProblemCharset)
	case s10 && s10Check(v[2:10]) != v[10]:
		ps.add(gen.ValueProblemChecksum)
	case s10 && !countryAssigned(v[11:]):
		ps.add(gen.ValueProblemCountry)
	case !s10 && awbCheck(v[3:10]) != v[10]:
		ps.add(gen.ValueProblemChecksum)
	}
	r.Normalized, r.Problems, r.Valid = result(v, ps)
	if !r.Valid {
		return r
	}
	if s10 {
		r.Scheme = gen.NewOptWaybillResultScheme(gen.WaybillResultSchemeUpuS10)
		r.ServiceIndicator = gen.NewOptString(v[:2])
		r.Serial = gen.NewOptString(v[2:10])
		r.Country = gen.NewOptString(v[11:])
	} else {
		r.Scheme = gen.NewOptWaybillResultScheme(gen.WaybillResultSchemeIataAwb)
		r.AirlinePrefix = gen.NewOptString(v[:3])
		r.Serial = gen.NewOptString(v[3:])
	}
	return r
}

// awbCheck is the air waybill check digit: the first seven serial digits modulo 7.
func awbCheck(seven string) byte {
	n := 0
	for i := 0; i < 7; i++ {
		n = (n*10 + int(seven[i]-'0')) % 7
	}
	return byte('0' + n)
}
