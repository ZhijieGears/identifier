package ops

import (
	"strings"

	"github.com/ZhijieGears/identifier/gen"
)

// Check letters of the DNI and of numbers derived from it (NIE, and the K, L and M NIFs): the number modulo 23.
const dniLetters = "TRWAGMYFPDXBNJZSQVHLCKE"

// First letters of a legal entity's NIF (Orden EHA/451/2008).
const nifEntityLetters = "ABCDEFGHJNPQRSUVW"

func dniLetter(digits string) byte {
	n := 0
	for i := 0; i < len(digits); i++ {
		n = (n*10 + int(digits[i]-'0')) % 23
	}
	return dniLetters[n]
}

// nifEntityCheck returns the check of a legal entity's NIF as a digit and as the letter that stands for it.
func nifEntityCheck(digits string) (byte, byte) {
	sum := 0
	for i := 0; i < 7; i++ {
		d := int(digits[i] - '0')
		if i%2 == 0 {
			d *= 2
			d = d/10 + d%10
		}
		sum += d
	}
	c := (10 - sum%10) % 10
	return byte('0' + c), "JABCDEFGHI"[c]
}

// esPersonal checks a DNI, a NIE or a K, L or M number and returns which it is.
func esPersonal(v string) (scheme string, ps problems) {
	if len(v) != 9 {
		return "", problems{gen.ValueProblemLength}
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
		return "", problems{gen.ValueProblemCharset}
	}
	if !allDigits(v[1:8]) || v[8] < 'A' || v[8] > 'Z' {
		return "", problems{gen.ValueProblemCharset}
	}
	if dniLetter(digits) != v[8] {
		return scheme, problems{gen.ValueProblemChecksum}
	}
	return scheme, nil
}

// EsPersonalID checks a Spanish DNI or NIE.
func EsPersonalID(value string) gen.PersonalIdResult {
	r := gen.PersonalIdResult{Value: value, Problems: []gen.ValueProblem{}}
	v := compact(value, " -.")
	if v == "" {
		r.Problems = []gen.ValueProblem{gen.ValueProblemEmpty}
		return r
	}
	scheme, ps := esPersonal(v)
	if len(ps) == 0 && scheme == "klm" {
		ps = problems{gen.ValueProblemCategory}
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

// EsNif checks a Spanish NIF, of a legal entity or of a natural person.
func EsNif(value string) gen.BusinessIdResult {
	r := gen.BusinessIdResult{Value: value, Problems: []gen.ValueProblem{}}
	v := compact(value, " -.")
	var ps problems
	entity := v != "" && strings.IndexByte(nifEntityLetters, v[0]) >= 0
	switch {
	case v == "":
		ps.add(gen.ValueProblemEmpty)
	case len(v) != 9:
		ps.add(gen.ValueProblemLength)
	case entity:
		if !allDigits(v[1:8]) || !(v[8] >= '0' && v[8] <= '9' || v[8] >= 'A' && v[8] <= 'J') {
			ps.add(gen.ValueProblemCharset)
		} else if d, l := nifEntityCheck(v[1:8]); v[8] != d && v[8] != l {
			ps.add(gen.ValueProblemChecksum)
		}
	default:
		_, ps = esPersonal(v)
	}
	if len(ps) > 0 {
		r.Problems = ps
		return r
	}
	r.Valid = true
	r.Normalized = gen.NewOptString(v)
	if entity {
		r.Scheme = gen.NewOptBusinessIdResultScheme(gen.BusinessIdResultSchemeEsNifEntity)
		r.EntityType = gen.NewOptString(v[:1])
	} else {
		r.Scheme = gen.NewOptBusinessIdResultScheme(gen.BusinessIdResultSchemeEsNifPerson)
	}
	return r
}
