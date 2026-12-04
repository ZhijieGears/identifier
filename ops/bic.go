package ops

import (
	"github.com/mavolin/standards/iso3166"

	"github.com/ZhijieGears/identifier/gen"
)

// SWIFT uses XK for Kosovo. The BIC parser of mavolin/standards v1.0.2 is not
// used: it also accepts user-assigned codes such as XX.
func bicCountry(c string) bool {
	if c == "XK" {
		return true
	}
	code, err := iso3166.ParseAlpha2(c)
	return err == nil && code.Status == iso3166.OfficiallyAssigned
}

func Bic(value string) gen.BicResult {
	r := gen.BicResult{Value: value, Problems: []gen.ValueProblem{}}
	v := compact(value, " ")
	var ps problems
	switch {
	case v == "":
		ps.add(gen.ValueProblemEmpty)
	case len(v) != 8 && len(v) != 11:
		ps.add(gen.ValueProblemLength)
	case !isAlnumString(v):
		ps.add(gen.ValueProblemCharset)
	case !bicCountry(v[4:6]):
		ps.add(gen.ValueProblemCountry)
	}
	if len(ps) > 0 {
		r.Problems = ps
		return r
	}
	r.Valid = true
	r.Normalized = gen.NewOptString(v)
	r.Institution = gen.NewOptString(v[0:4])
	r.Country = gen.NewOptString(v[4:6])
	r.Location = gen.NewOptString(v[6:8])
	if len(v) == 11 {
		r.Branch = gen.NewOptString(v[8:11])
	}
	return r
}
