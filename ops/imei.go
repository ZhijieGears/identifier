package ops

import "github.com/ZhijieGears/identifier/gen"

// Imei checks a 15-digit IMEI or a 16-digit IMEISV; a 14-digit IMEI without its check digit is a length problem.
func Imei(value string) gen.ImeiResult {
	r := gen.ImeiResult{Value: value}
	v := compact(value, " -/")
	var ps problems
	switch {
	case v == "":
		ps.add(ProblemEmpty)
	case !allDigits(v):
		ps.add(ProblemCharset)
	case len(v) != 15 && len(v) != 16:
		ps.add(ProblemLength)
	case len(v) == 15 && !luhnValid(v):
		ps.add(ProblemChecksum)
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
