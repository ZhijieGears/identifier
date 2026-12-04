// Package compare runs every candidate of every part over the Gear's cases and measures it.
package compare

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"cmdscale.com/corfin"
	esnif "github.com/criptalia/spanish_dni_validator"
	gmrtdmrz "github.com/gmrtd/gmrtd/mrz"
	idvalidator "github.com/guanguans/id-validator"
	webgb11643 "github.com/issue9/webfilter/gb11643"
	webgb32100 "github.com/issue9/webfilter/gb32100"
	webluhn "github.com/issue9/webfilter/luhn"
	bankiban "github.com/jbub/banking/iban"
	bankswift "github.com/jbub/banking/swift"
	lukasisbn "github.com/lukasaron/isbn"
	mavbic "github.com/mavolin/standards/bic"
	maviban "github.com/mavolin/standards/iban"
	moraesisbn "github.com/moraes/isbn"
	"github.com/osamingo/checkdigit"
	"github.com/robfordww/finident"
	skowalakisbn "github.com/skowalak/isbn"
	"github.com/sleagon/chinaid"
	trisalei "github.com/trisacrypto/lei"
	"github.com/vdlbk/mimir"

	"github.com/ZhijieGears/identifier/bench/rustcall"
	"github.com/ZhijieGears/identifier/gen"
	"github.com/ZhijieGears/identifier/ops"
)

// Candidate is one implementation of a part; Valid answers whether a value is valid, and Footprint
// names the program under footprint/ that measures its resident memory. Whole candidates take the value
// as written and build the contract's whole result, like the Gear; the others take it normalised.
type Candidate struct {
	Name      string
	Valid     func(v string) bool
	Footprint string
	Whole     bool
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

// mrzConcat gives an MRZ as gmrtd takes it: the lines concatenated, upper case.
func mrzConcat(v string) string {
	return strings.ToUpper(strings.NewReplacer("\n", "", "\r", "").Replace(strings.TrimSpace(v)))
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
		{Own, func(v string) bool { return ops.PersonalID(cn, v, today).Valid }, "own", true},
		// issue9/webfilter v0.9.0 IsValid writes into its argument, so it gets its own copy.
		{"issue9/webfilter gb11643", func(v string) bool { return webgb11643.IsValid([]byte(v)) }, "webfilter-gb11643", false},
		{"guanguans/id-validator", func(v string) bool { return idvalidator.IsValid(v, false) }, "id-validator", false},
		{"sleagon/chinaid", func(v string) bool { return chinaid.IDCard(v).Valid() }, "chinaid", false},
		{"Rust（cgo）", func(v string) bool { return rustCheck(rustcall.Cgo, v) }, "rust-cgo", true},
		{"Rust（WASM）", func(v string) bool { return rustCheck(rustWasm(), v) }, "rust-wasm", true},
	}},
	{"中国港澳台居民居住证", "personal-id.json", permit, upper, []Candidate{
		{Own, func(v string) bool { return ops.PersonalID(cn, v, today).Valid }, "own", true},
	}},
	{"西班牙 DNI 与 NIE", "personal-id.json", country("ES"), drop(" -."), []Candidate{
		{Own, func(v string) bool { return ops.PersonalID(es, v, today).Valid }, "own", true},
		{"criptalia/spanish_dni_validator", func(v string) bool { return esnif.IsValidDni(v) || esnif.IsValidNie(v) }, "spanish-dni-validator", false},
	}},
	{"中国统一社会信用代码", "business-id.json", both(country("CN"), not(long(9))), upper, []Candidate{
		{Own, func(v string) bool { return ops.BusinessID(cn, v).Valid }, "own", true},
		{"issue9/webfilter gb32100", func(v string) bool { return webgb32100.IsValid([]byte(v)) }, "webfilter-gb32100", false},
	}},
	{"中国组织机构代码", "business-id.json", both(country("CN"), long(9)), upper, []Candidate{
		{Own, func(v string) bool { return ops.BusinessID(cn, v).Valid }, "own", true},
	}},
	{"西班牙 NIF（含 CIF）", "business-id.json", country("ES"), drop(" -."), []Candidate{
		{Own, func(v string) bool { return ops.BusinessID(es, v).Valid }, "own", true},
		{"criptalia/spanish_dni_validator", esnif.IsValid, "spanish-dni-validator", false},
	}},
	{"卡号校验", "bank-card.json", all, drop(" -"), []Candidate{
		{Own, func(v string) bool { return ops.BankCard(v).Valid }, "own", true},
		{"issue9/webfilter luhn", func(v string) bool { return webluhn.IsValid([]byte(v)) }, "webfilter-luhn", false},
		{"vdlbk/mimir", func(v string) bool {
			want, got, err := mimir.GetPaymentCardCheckDigits(v)
			return err == nil && want == got
		}, "mimir", false},
	}},
	{"IBAN", "iban.json", all, drop(" "), []Candidate{
		{"jbub/banking iban", func(v string) bool { return bankiban.Validate(v) == nil }, "banking-iban", false},
		{"mavolin/standards iban", maviban.IsValid, "standards-iban", false},
		{"vdlbk/mimir", func(v string) bool { return mimir.IsIBANValid(v) == nil }, "mimir", false},
	}},
	{"SWIFT BIC", "bic.json", all, upper, []Candidate{
		{Own, func(v string) bool { return ops.Bic(v).Valid }, "own", true},
		{"mavolin/standards bic", mavbic.IsValid, "standards-bic", false},
		{"jbub/banking swift", func(v string) bool { return bankswift.Validate(v) == nil }, "banking-swift", false},
	}},
	{"ISBN", "isbn.json", all, drop(" -"), []Candidate{
		{Own, func(v string) bool { return ops.Isbn(v).Valid }, "own", true},
		{"moraes/isbn", moraesisbn.Validate, "moraes-isbn", false},
		{"lukasaron/isbn", func(v string) bool { return lukasisbn.NewISBN(v).IsValid() }, "lukasaron-isbn", false},
		{"skowalak/isbn", func(v string) bool {
			if len(v) == 10 {
				_, err := skowalakisbn.ISBN10(v)
				return err == nil
			}
			_, err := skowalakisbn.ISBN13(v)
			return err == nil
		}, "skowalak-isbn", false},
		{"osamingo/checkdigit", func(v string) bool {
			if len(v) == 10 {
				return checkdigit.NewISBN10().Verify(v)
			}
			return checkdigit.NewISBN13().Verify(v)
		}, "checkdigit", false},
	}},
	{"IMEI", "imei.json", all, drop(" -/"), []Candidate{
		{Own, func(v string) bool { return ops.Imei(v).Valid }, "own", true},
		{"osamingo/checkdigit", func(v string) bool { return len(v) == 15 && checkdigit.NewLuhn().Verify(v) }, "checkdigit", false},
	}},
	{"LEI", "lei.json", all, drop(" "), []Candidate{
		{Own, func(v string) bool { return ops.Lei(v).Valid }, "own", true},
		{"robfordww/finident", func(v string) bool { ok, _ := finident.ValidateLEI(v); return ok }, "finident", false},
		{"trisacrypto/lei", func(v string) bool { _, err := trisalei.Parse(v); return err == nil }, "trisacrypto-lei", false},
	}},
	{"ISIN", "isin.json", all, drop(" "), []Candidate{
		{Own, func(v string) bool { return ops.Isin(v).Valid }, "own", true},
		{"robfordww/finident", func(v string) bool { ok, _ := finident.ValidateISIN(v); return ok }, "finident", false},
		{"cmdscale.com/corfin", func(v string) bool { _, err := corfin.NewISIN(v); return err == nil }, "corfin", false},
	}},
	{"运单号", "waybill.json", all, drop(" -"), []Candidate{
		{Own, func(v string) bool { return ops.Waybill(v).Valid }, "own", true},
	}},
	{"中国车牌号", "plate.json", country("CN"), func(v string) string { return v }, []Candidate{
		{Own, func(v string) bool { return ops.Plate(cn, v).Valid }, "own", true},
	}},
	{"西班牙车牌号", "plate.json", country("ES"), func(v string) string { return v }, []Candidate{
		{Own, func(v string) bool { return ops.Plate(es, v).Valid }, "own", true},
	}},
	{"机读区（MRZ）", "mrz.json", all, mrzConcat, []Candidate{
		{Own, func(v string) bool { return ops.Mrz(v, today).Valid }, "own", true},
		{"gmrtd/gmrtd mrz", func(v string) bool { _, err := gmrtdmrz.MrzDecode(v); return err == nil }, "gmrtd-mrz", false},
	}},
	{"VIN", "vin.json", not(func(c map[string]any) bool { _, ok := c["params"]; return ok }), upper, []Candidate{
		{Own, func(v string) bool { return ops.Vin(v, true).Valid }, "own", true},
	}},
	{"集装箱号", "container.json", all, upper, []Candidate{
		{Own, func(v string) bool { return ops.Container(v).Valid }, "own", true},
	}},
}

// Input gives the check as the Gear would run it on a value as written: a whole candidate normalises
// by itself, a library gets the part's normalising first.
func (p Part) Input(c Candidate) func(string) bool {
	if c.Whole {
		return c.Valid
	}
	return func(v string) bool { return c.Valid(p.Normalise(v)) }
}

// BenchPart is a part's sub-benchmark name as go test prints it and as -bench matches it (spaces
// become underscores); a candidate's is BenchPart(name)/c<index>, so results stay attached to their
// part when parts are added.
func BenchPart(name string) string { return strings.ReplaceAll(name, " ", "_") }

// Find returns the parts with the given names; it fails on a name no part has.
func Find(names []string) ([]Part, error) {
	if len(names) == 0 {
		return Parts, nil
	}
	var out []Part
	for _, n := range names {
		i := slices.IndexFunc(Parts, func(p Part) bool { return p.Name == n })
		if i < 0 {
			return nil, fmt.Errorf("no part named %q", n)
		}
		out = append(out, Parts[i])
	}
	return out, nil
}

type rustFunc = func(context.Context, []string) ([]gen.PersonalIdResult, error)

func rustCheck(f rustFunc, v string) bool {
	r, err := f(context.Background(), []string{v})
	return err == nil && r[0].Valid
}

// rustWasm instantiates the WebAssembly module once, on first use.
var rustWasm = sync.OnceValue(func() rustFunc {
	f, err := rustcall.Wasm(1, 1024)
	if err != nil {
		panic(err)
	}
	return f
})
