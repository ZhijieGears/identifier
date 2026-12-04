package ops

import "github.com/ZhijieGears/identifier/gen"

// ISIN prefixes that are not ISO 3166-1 countries: EU, agency and internal codes, and XK for Kosovo.
var isinAgencies = map[string]bool{"EU": true, "QS": true, "QT": true, "XA": true, "XB": true, "XC": true, "XD": true, "XF": true, "XK": true, "XS": true}

// Isin checks an ISIN: letters become two digits (A = 10), then the Luhn check covers the whole number.
func Isin(value string) gen.IsinResult {
	r := gen.IsinResult{Value: value}
	v := compact(value, " ")
	var ps problems
	switch {
	case v == "":
		ps.add(ProblemEmpty)
	case len(v) != 12:
		ps.add(ProblemLength)
	case !(v[0] >= 'A' && v[0] <= 'Z' && v[1] >= 'A' && v[1] <= 'Z') || !allUpperAlnum(v[2:11]) || !allDigits(v[11:]):
		ps.add(ProblemCharset)
	case !isinAgencies[v[:2]] && !countryAssigned(v[:2]):
		ps.add(ProblemCountry)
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
			ps.add(ProblemChecksum)
		}
	}
	r.Normalized, r.Problems, r.Valid = result(v, ps)
	if r.Valid {
		r.Country = gen.NewOptString(v[:2])
		r.Nsin = gen.NewOptString(v[2:11])
	}
	return r
}
