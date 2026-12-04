// Package ops holds the checks behind each operation of the contract. Each
// check takes one value and returns its result; a value that is not valid is a
// normal result with the problems found, never an error.
package ops

import (
	"strings"

	"github.com/ZhijieGears/identifier/gen"
)

// compact upper-cases v and drops the separators a check ignores.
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
