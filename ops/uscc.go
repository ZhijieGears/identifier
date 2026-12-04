package ops

import (
	"strings"

	"github.com/ZhijieGears/identifier/gen"
)

// GB 32100 character set: digits and upper-case letters except I, O, Z, S, V.
const usccChars = "0123456789ABCDEFGHJKLMNPQRTUWXY"

var usccWeights = [17]int{1, 3, 9, 27, 19, 26, 16, 17, 20, 29, 25, 13, 8, 24, 10, 30, 28}

var orgWeights = [8]int{3, 7, 9, 10, 5, 8, 4, 2}

// orgCheckChar computes the GB 11714 check character of eight characters
// (digits and upper-case letters).
func orgCheckChar(body string) byte {
	sum := 0
	for i := 0; i < 8; i++ {
		c := body[i]
		v := int(c - '0')
		if c >= 'A' {
			v = int(c-'A') + 10
		}
		sum += v * orgWeights[i]
	}
	switch r := 11 - sum%11; r {
	case 10:
		return 'X'
	case 11:
		return '0'
	default:
		return byte('0' + r)
	}
}

// Uscc checks a unified social credit code (GB 32100): its own check
// character and the organization code (GB 11714) in characters 9 to 17.
func Uscc(value string) gen.UsccResult {
	r := gen.UsccResult{Value: value, Problems: []gen.ValueProblem{}}
	v := compact(value, "")
	var ps problems
	switch {
	case v == "":
		ps.add(gen.ValueProblemEmpty)
	case len(v) != 18:
		ps.add(gen.ValueProblemLength)
	case strings.IndexFunc(v, func(c rune) bool { return !strings.ContainsRune(usccChars, c) }) >= 0:
		ps.add(gen.ValueProblemCharset)
	}
	if len(ps) > 0 {
		r.Problems = ps
		return r
	}
	sum := 0
	for i := 0; i < 17; i++ {
		sum += strings.IndexByte(usccChars, v[i]) * usccWeights[i]
	}
	if usccChars[(31-sum%31)%31] != v[17] {
		ps.add(gen.ValueProblemChecksum)
	}
	if orgCheckChar(v[8:16]) != v[16] {
		ps.add(gen.ValueProblemOrgChecksum)
	}
	if len(ps) > 0 {
		r.Problems = ps
		return r
	}
	r.Valid = true
	r.Normalized = gen.NewOptString(v)
	r.RegistrationAuthority = gen.NewOptString(v[0:1])
	r.EntityType = gen.NewOptString(v[1:2])
	r.RegionCode = gen.NewOptString(v[2:8])
	r.OrgCode = gen.NewOptString(v[8:17])
	return r
}

// OrgCode checks an organization code (GB 11714): eight digits or upper-case
// letters and a check character, optionally with a hyphen before it.
func OrgCode(value string) gen.SimpleResult {
	r := gen.SimpleResult{Value: value, Problems: []gen.ValueProblem{}}
	v := compact(value, "")
	if len(v) == 10 && v[8] == '-' {
		v = v[:8] + v[9:]
	}
	var ps problems
	switch {
	case v == "":
		ps.add(gen.ValueProblemEmpty)
	case len(v) != 9:
		ps.add(gen.ValueProblemLength)
	case strings.IndexFunc(v[:8], func(c rune) bool { return !isUpperAlnum(byte(c)) || c > 0x7f }) >= 0,
		!(v[8] >= '0' && v[8] <= '9' || v[8] == 'X'):
		ps.add(gen.ValueProblemCharset)
	case orgCheckChar(v[:8]) != v[8]:
		ps.add(gen.ValueProblemChecksum)
	}
	if len(ps) > 0 {
		r.Problems = ps
		return r
	}
	r.Valid = true
	r.Normalized = gen.NewOptString(v)
	return r
}
