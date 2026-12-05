package ops

import "github.com/ZhijieGears/identifier/v3/gen"

func BankCard(value string) gen.SimpleResult {
	r := gen.SimpleResult{Value: value, Problems: []gen.ValueProblem{}}
	v := compact(value, " -")
	var ps problems
	switch {
	case v == "":
		ps.add(ProblemEmpty)
	case !allDigits(v):
		ps.add(ProblemCharset)
	case len(v) < 12 || len(v) > 19:
		ps.add(ProblemLength)
	case !luhnValid(v):
		ps.add(ProblemChecksum)
	}
	if len(ps) > 0 {
		r.Problems = ps
		return r
	}
	r.Valid = true
	r.Normalized = gen.NewOptString(v)
	return r
}
