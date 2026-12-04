package ops

import "github.com/ZhijieGears/identifier/gen"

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

// Lei checks a Legal Entity Identifier. Characters 5 and 6 are not required to be 00: ISO 17442-1:2020 dropped
// that reservation and some LOUs issue other values.
func Lei(value string) gen.LeiResult {
	r := gen.LeiResult{Value: value}
	v := compact(value, " ")
	var ps problems
	switch {
	case v == "":
		ps.add(ProblemEmpty)
	case len(v) != 20:
		ps.add(ProblemLength)
	case !allUpperAlnum(v) || !allDigits(v[18:]):
		ps.add(ProblemCharset)
	case mod97(v) != 1:
		ps.add(ProblemChecksum)
	}
	r.Normalized, r.Problems, r.Valid = result(v, ps)
	if r.Valid {
		r.Lou = gen.NewOptString(v[:4])
		r.Entity = gen.NewOptString(v[4:18])
	}
	return r
}
