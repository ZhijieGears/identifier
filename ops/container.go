package ops

import "github.com/ZhijieGears/identifier/gen"

// ISO 6346 letter values: A is 10 and values that are multiples of 11 are skipped.
var containerLetters = func() [26]int {
	var t [26]int
	v := 10
	for i := range t {
		if v%11 == 0 {
			v++
		}
		t[i] = v
		v++
	}
	return t
}()

// Container checks a freight container number (ISO 6346): owner code, category
// (U, J or Z), six-digit serial number and check digit. Spaces are ignored.
func Container(value string) gen.ContainerResult {
	r := gen.ContainerResult{Value: value, Problems: []gen.ValueProblem{}}
	v := compact(value, " ")
	var ps problems
	isLetters := func(s string) bool {
		for i := 0; i < len(s); i++ {
			if s[i] < 'A' || s[i] > 'Z' {
				return false
			}
		}
		return true
	}
	switch {
	case v == "":
		ps.add(gen.ValueProblemEmpty)
	case len(v) != 11:
		ps.add(gen.ValueProblemLength)
	case !isLetters(v[:4]) || !allDigits(v[4:]):
		ps.add(gen.ValueProblemCharset)
	case v[3] != 'U' && v[3] != 'J' && v[3] != 'Z':
		ps.add(gen.ValueProblemCategory)
	default:
		sum := 0
		for i := 0; i < 10; i++ {
			n := int(v[i] - '0')
			if i < 4 {
				n = containerLetters[v[i]-'A']
			}
			sum += n << i
		}
		if byte('0'+sum%11%10) != v[10] {
			ps.add(gen.ValueProblemChecksum)
		}
	}
	if len(ps) > 0 {
		r.Problems = ps
		return r
	}
	r.Valid = true
	r.Normalized = gen.NewOptString(v)
	r.OwnerCode = gen.NewOptString(v[0:3])
	r.Category = gen.NewOptString(v[3:4])
	r.Serial = gen.NewOptString(v[4:10])
	return r
}
