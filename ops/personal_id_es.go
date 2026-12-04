package ops

import (
	"strings"

	"github.com/ZhijieGears/identifier/gen"
)

// Check letters of the DNI and of numbers derived from it (NIE, and the K, L and M NIFs): the number modulo 23.
const dniLetters = "TRWAGMYFPDXBNJZSQVHLCKE"

func dniLetter(digits string) byte {
	n := 0
	for i := 0; i < len(digits); i++ {
		n = (n*10 + int(digits[i]-'0')) % 23
	}
	return dniLetters[n]
}

// esPersonal checks a DNI, a NIE or a K, L or M number and returns which it is.
func esPersonal(v string) (scheme string, ps problems) {
	if len(v) != 9 {
		return "", problems{ProblemLength}
	}
	var digits string
	switch c := v[0]; {
	case c >= '0' && c <= '9':
		scheme, digits = "dni", v[:8]
	case c == 'X' || c == 'Y' || c == 'Z':
		scheme, digits = "nie", string([]byte{byte('0' + strings.IndexByte("XYZ", c))})+v[1:8]
	case c == 'K' || c == 'L' || c == 'M':
		scheme, digits = "klm", v[1:8]
	default:
		return "", problems{ProblemCharset}
	}
	if !allDigits(v[1:8]) || v[8] < 'A' || v[8] > 'Z' {
		return "", problems{ProblemCharset}
	}
	if dniLetter(digits) != v[8] {
		return scheme, problems{ProblemChecksum}
	}
	return scheme, nil
}

// EsPersonalID checks a Spanish DNI or NIE.
func EsPersonalID(value string) gen.PersonalIdResult {
	r := gen.PersonalIdResult{Value: value, Problems: []gen.ValueProblem{}}
	v := compact(value, " -.")
	if v == "" {
		r.Problems = []gen.ValueProblem{ProblemEmpty}
		return r
	}
	scheme, ps := esPersonal(v)
	if len(ps) == 0 && scheme == "klm" {
		ps = problems{ProblemCategory}
	}
	if len(ps) > 0 {
		r.Problems = ps
		return r
	}
	r.Valid = true
	r.Normalized = gen.NewOptString(v)
	if scheme == "dni" {
		r.Scheme = gen.NewOptPersonalIdResultScheme(gen.PersonalIdResultSchemeEsDni)
	} else {
		r.Scheme = gen.NewOptPersonalIdResultScheme(gen.PersonalIdResultSchemeEsNie)
	}
	return r
}
