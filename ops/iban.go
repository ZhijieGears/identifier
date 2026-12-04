package ops

import (
	"errors"

	"github.com/jbub/banking/iban"

	"github.com/ZhijieGears/identifier/gen"
)

// Iban checks an IBAN (ISO 13616) with github.com/jbub/banking, chosen by
// comparison (README): it knows each country's length and structure and does
// the mod-97 check. Spaces are ignored.
func Iban(value string) gen.IbanResult {
	r := gen.IbanResult{Value: value, Problems: []gen.ValueProblem{}}
	v := compact(value, " ")
	var ps problems
	switch {
	case v == "":
		ps.add(gen.ValueProblemEmpty)
	case !isAlnumString(v):
		ps.add(gen.ValueProblemCharset)
	}
	if len(ps) > 0 {
		r.Problems = ps
		return r
	}
	parsed, err := iban.Parse(v)
	switch {
	case err == nil:
	case errors.Is(err, iban.ErrIbanTooShort), errors.Is(err, iban.ErrInvalidBbanLength):
		ps.add(gen.ValueProblemLength)
	case errors.Is(err, iban.ErrCountryCodeNotPresent), errors.Is(err, iban.ErrCountryCodeNotAlpha):
		ps.add(gen.ValueProblemCountry)
	case errors.Is(err, iban.ErrInvalidCheckDigit), errors.Is(err, iban.ErrInvalidIbanModulo):
		ps.add(gen.ValueProblemChecksum)
	default: // the BBAN does not have the country's structure
		ps.add(gen.ValueProblemCharset)
	}
	if len(ps) > 0 {
		r.Problems = ps
		return r
	}
	r.Valid = true
	r.Normalized = gen.NewOptString(v)
	r.Country = gen.NewOptString(parsed.CountryCode())
	r.Bban = gen.NewOptString(parsed.Bban())
	return r
}

func isAlnumString(s string) bool {
	for i := 0; i < len(s); i++ {
		if !isUpperAlnum(s[i]) {
			return false
		}
	}
	return true
}
