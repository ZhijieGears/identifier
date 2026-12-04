package ops

import "github.com/ZhijieGears/identifier/gen"

func luhnValid(d string) bool {
	sum := 0
	double := false
	for i := len(d) - 1; i >= 0; i-- {
		n := int(d[i] - '0')
		if double {
			n *= 2
			if n > 9 {
				n -= 9
			}
		}
		sum += n
		double = !double
	}
	return sum%10 == 0
}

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
