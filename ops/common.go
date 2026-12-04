package ops

import (
	"github.com/mavolin/standards/iso3166"

	"strings"

	"github.com/ZhijieGears/identifier/gen"
)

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

func isAlnumString(s string) bool {
	for i := 0; i < len(s); i++ {
		if !isUpperAlnum(s[i]) {
			return false
		}
	}
	return true
}

func countryAssigned(c string) bool {
	code, err := iso3166.ParseAlpha2(c)
	return err == nil && code.Status == iso3166.OfficiallyAssigned
}

func result(v string, ps problems) (gen.OptString, []gen.ValueProblem, bool) {
	if len(ps) > 0 {
		return gen.OptString{}, ps, false
	}
	return gen.NewOptString(v), []gen.ValueProblem{}, true
}

func allUpperAlnum(v string) bool {
	for i := 0; i < len(v); i++ {
		if !isUpperAlnum(v[i]) {
			return false
		}
	}
	return true
}

func compact(v string, drop string) string {
	v = strings.ToUpper(strings.TrimSpace(v))
	if drop == "" {
		return v
	}
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune(drop, r) {
			return -1
		}
		return r
	}, v)
}

func allDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return len(s) > 0
}

func isUpperAlnum(c byte) bool { return (c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z') }

type problems []gen.ValueProblem

func (p *problems) add(v gen.ValueProblem) { *p = append(*p, v) }

func digit(c byte) bool { return c >= '0' && c <= '9' }

func isLetter(c byte) bool { return c|0x20 >= 'a' && c|0x20 <= 'z' }
func isDigit(c byte) bool  { return c >= '0' && c <= '9' }
