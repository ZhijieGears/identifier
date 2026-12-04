// Package compare runs every candidate of every part over the Gear's cases and measures it.
package compare

import (
	"fmt"
	"strings"
	"time"

	esnif "github.com/criptalia/spanish_dni_validator"
	idvalidator "github.com/guanguans/id-validator"
	webgb11643 "github.com/issue9/webfilter/gb11643"
	webgb32100 "github.com/issue9/webfilter/gb32100"
	webluhn "github.com/issue9/webfilter/luhn"
	bankiban "github.com/jbub/banking/iban"
	bankswift "github.com/jbub/banking/swift"
	mavbic "github.com/mavolin/standards/bic"
	maviban "github.com/mavolin/standards/iban"
	"github.com/sleagon/chinaid"
	"github.com/vdlbk/mimir"

	"github.com/ZhijieGears/identifier/gen"
	"github.com/ZhijieGears/identifier/ops"
)

// Candidate is one implementation of a part; Valid answers whether a normalised value is valid, and
// Footprint names the program under footprint/ that measures its resident memory.
type Candidate struct {
	Name      string
	Valid     func(v string) bool
	Footprint string
}

// Own is the name candidates.yaml gives the Gear's own implementation.
const Own = "自己写"

// Part is one part of a catalog function as candidates.yaml names it, with the cases that belong to it.
type Part struct {
	Name       string
	File       string
	Cases      func(c map[string]any) bool
	Normalise  func(string) string
	Candidates []Candidate
}

var today = time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)

func upper(v string) string { return strings.ToUpper(strings.TrimSpace(v)) }

func drop(seps string) func(string) string {
	return func(v string) string {
		return strings.Map(func(r rune) rune {
			if strings.ContainsRune(seps, r) {
				return -1
			}
			return r
		}, upper(v))
	}
}

func country(want string) func(map[string]any) bool {
	return func(c map[string]any) bool {
		p, _ := c["params"].(map[string]any)
		return p["country"] == want
	}
}

func all(map[string]any) bool { return true }

func permit(c map[string]any) bool {
	v := upper(c["value"].(string))
	return country("CN")(c) && len(v) >= 2 && (v[:2] == "81" || v[:2] == "82" || v[:2] == "83")
}

func both(a, b func(map[string]any) bool) func(map[string]any) bool {
	return func(c map[string]any) bool { return a(c) && b(c) }
}

func not(f func(map[string]any) bool) func(map[string]any) bool {
	return func(c map[string]any) bool { return !f(c) }
}

func long(n int) func(map[string]any) bool {
	return func(c map[string]any) bool { return len(drop(" -")(c["value"].(string))) == n }
}

const cn, es = gen.CountryCheckRequestCountryCN, gen.CountryCheckRequestCountryES

var Parts = []Part{
	{"中国居民身份证", "personal-id.json", both(country("CN"), not(permit)), upper, []Candidate{
		{Own, func(v string) bool { return ops.PersonalID(cn, v, today).Valid }, "own"},
		// issue9/webfilter v0.9.0 IsValid writes into its argument, so it gets its own copy.
		{"issue9/webfilter gb11643", func(v string) bool { return webgb11643.IsValid([]byte(v)) }, "webfilter-gb11643"},
		{"guanguans/id-validator", func(v string) bool { return idvalidator.IsValid(v, false) }, "id-validator"},
		{"sleagon/chinaid", func(v string) bool { return chinaid.IDCard(v).Valid() }, "chinaid"},
	}},
	{"中国港澳台居民居住证", "personal-id.json", permit, upper, []Candidate{
		{Own, func(v string) bool { return ops.PersonalID(cn, v, today).Valid }, "own"},
	}},
	{"西班牙 DNI 与 NIE", "personal-id.json", country("ES"), drop(" -."), []Candidate{
		{Own, func(v string) bool { return ops.PersonalID(es, v, today).Valid }, "own"},
		{"criptalia/spanish_dni_validator", func(v string) bool { return esnif.IsValidDni(v) || esnif.IsValidNie(v) }, "spanish-dni-validator"},
	}},
	{"中国统一社会信用代码", "business-id.json", both(country("CN"), not(long(9))), upper, []Candidate{
		{Own, func(v string) bool { return ops.BusinessID(cn, v).Valid }, "own"},
		{"issue9/webfilter gb32100", func(v string) bool { return webgb32100.IsValid([]byte(v)) }, "webfilter-gb32100"},
	}},
	{"中国组织机构代码", "business-id.json", both(country("CN"), long(9)), upper, []Candidate{
		{Own, func(v string) bool { return ops.BusinessID(cn, v).Valid }, "own"},
	}},
	{"西班牙 NIF（含 CIF）", "business-id.json", country("ES"), drop(" -."), []Candidate{
		{Own, func(v string) bool { return ops.BusinessID(es, v).Valid }, "own"},
		{"criptalia/spanish_dni_validator", esnif.IsValid, "spanish-dni-validator"},
	}},
	{"卡号校验", "bank-card.json", all, drop(" -"), []Candidate{
		{Own, func(v string) bool { return ops.BankCard(v).Valid }, "own"},
		{"issue9/webfilter luhn", func(v string) bool { return webluhn.IsValid([]byte(v)) }, "webfilter-luhn"},
		{"vdlbk/mimir", func(v string) bool {
			want, got, err := mimir.GetPaymentCardCheckDigits(v)
			return err == nil && want == got
		}, "mimir"},
	}},
	{"IBAN", "iban.json", all, drop(" "), []Candidate{
		{"jbub/banking iban", func(v string) bool { return bankiban.Validate(v) == nil }, "banking-iban"},
		{"mavolin/standards iban", maviban.IsValid, "standards-iban"},
		{"vdlbk/mimir", func(v string) bool { return mimir.IsIBANValid(v) == nil }, "mimir"},
	}},
	{"SWIFT BIC", "bic.json", all, upper, []Candidate{
		{Own, func(v string) bool { return ops.Bic(v).Valid }, "own"},
		{"mavolin/standards bic", mavbic.IsValid, "standards-bic"},
		{"jbub/banking swift", func(v string) bool { return bankswift.Validate(v) == nil }, "banking-swift"},
	}},
	{"VIN", "vin.json", not(func(c map[string]any) bool { _, ok := c["params"]; return ok }), upper, []Candidate{
		{Own, func(v string) bool { return ops.Vin(v, true).Valid }, "own"},
	}},
	{"集装箱号", "container.json", all, upper, []Candidate{
		{Own, func(v string) bool { return ops.Container(v).Valid }, "own"},
	}},
}

// BenchName names the sub-benchmark of a part's candidate; package summary maps it back.
func BenchName(part, candidate int) string { return fmt.Sprintf("p%dc%d", part, candidate) }
