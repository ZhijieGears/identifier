package value

import (
	"strings"
	"time"

	"github.com/ZhijieGears/identifier/v3/bench/cases"
)

type Input struct {
	Value   string
	Country string
}

func Prepare(c map[string]any) any {
	return Input{Value: cases.Value(c), Country: cases.Param(c, "country")}
}

func Of(in any) Input {
	v, _ := in.(Input)
	return v
}

// Today is the date the cases are read on, as in the Gear's tests.
var Today = time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)

func Upper(v string) string { return strings.ToUpper(strings.TrimSpace(v)) }

func Drop(v, seps string) string {
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune(seps, r) {
			return -1
		}
		return r
	}, Upper(v))
}

func MRZ(v string) string {
	return strings.ToUpper(strings.NewReplacer("\n", "", "\r", "").Replace(strings.TrimSpace(v)))
}

func Phone(e164, intl, national, rfc3966, typ, country string) string {
	return strings.Join([]string{e164, intl, national, rfc3966, typ, country}, "|")
}

// PhoneWant is what a phone candidate answers for a case: invalid, or its four formats, type and region.
func PhoneWant(c map[string]any) string {
	if v, _ := c["valid"].(bool); !v {
		return "invalid"
	}
	s := func(k string) string { v, _ := c[k].(string); return v }
	return Phone(s("normalized"), s("international"), s("national"), s("rfc3966"), s("type"), s("country"))
}
