package ops

import (
	"strings"

	"github.com/ZhijieGears/identifier/gen"
)

// First letters of a legal entity's NIF (Orden EHA/451/2008).
const nifEntityLetters = "ABCDEFGHJNPQRSUVW"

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

// EsNif checks a Spanish NIF, of a legal entity or of a natural person.
func EsNif(value string) gen.BusinessIdResult {
	r := gen.BusinessIdResult{Value: value, Problems: []gen.ValueProblem{}}
	v := compact(value, " -.")
	var ps problems
	entity := v != "" && strings.IndexByte(nifEntityLetters, v[0]) >= 0
	switch {
	case v == "":
		ps.add(ProblemEmpty)
	case len(v) != 9:
		ps.add(ProblemLength)
	case entity:
		if !allDigits(v[1:8]) || !(v[8] >= '0' && v[8] <= '9' || v[8] >= 'A' && v[8] <= 'J') {
			ps.add(ProblemCharset)
		} else if d, l := nifEntityCheck(v[1:8]); v[8] != d && v[8] != l {
			ps.add(ProblemChecksum)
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
