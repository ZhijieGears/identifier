// Package compare runs the candidate libraries for each operation against the
// shared cases in tests/cases (correctness) and times them on the same inputs.
// Every candidate gets the value already normalised the way the contract says
// (trimmed, upper case, separators removed), so only the library's own
// judgement is compared.
//
//	cd bench && go test ./compare -run Correctness -v
//	bench/run.sh bench/results/<name>.txt   (from the repository root; timed in performance power mode)
package compare

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	webgb11643 "github.com/issue9/webfilter/gb11643"
	webgb32100 "github.com/issue9/webfilter/gb32100"
	webluhn "github.com/issue9/webfilter/luhn"
	bankiban "github.com/jbub/banking/iban"
	bankswift "github.com/jbub/banking/swift"
	mavbic "github.com/mavolin/standards/bic"
	maviban "github.com/mavolin/standards/iban"
	idvalidator "github.com/guanguans/id-validator"
	"github.com/sleagon/chinaid"
	"github.com/vdlbk/mimir"

	"github.com/ZhijieGears/identifier/ops"
)

type candidate struct {
	name  string
	valid func(v string) bool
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

type operation struct {
	file       string
	normalise  func(string) string
	candidates []candidate
}

var operations = []operation{
	{"cn-resident-id.json", upper, []candidate{
		{"std", func(v string) bool { return ops.CnResidentID(v, today).Valid }},
		// IsValid writes into its argument, so it gets its own copy.
		{"issue9/webfilter gb11643", func(v string) bool { return webgb11643.IsValid([]byte(v)) }},
		{"guanguans/id-validator", func(v string) bool { return idvalidator.IsValid(v, false) }},
		{"sleagon/chinaid", func(v string) bool { return chinaid.IDCard(v).Valid() }},
	}},
	{"uscc.json", upper, []candidate{
		{"std", func(v string) bool { return ops.Uscc(v).Valid }},
		{"issue9/webfilter gb32100", func(v string) bool { return webgb32100.IsValid([]byte(v)) }},
	}},
	{"bank-card.json", drop(" -"), []candidate{
		{"std", func(v string) bool { return ops.BankCard(v).Valid }},
		{"issue9/webfilter luhn", func(v string) bool { return webluhn.IsValid([]byte(v)) }},
		{"vdlbk/mimir", func(v string) bool {
			want, got, err := mimir.GetPaymentCardCheckDigits(v)
			return err == nil && want == got
		}},
	}},
	{"iban.json", drop(" "), []candidate{
		{"vdlbk/mimir", func(v string) bool { return mimir.IsIBANValid(v) == nil }},
		{"mavolin/standards iban", maviban.IsValid},
		{"jbub/banking iban", func(v string) bool { return bankiban.Validate(v) == nil }},
	}},
	{"bic.json", upper, []candidate{
		{"mavolin/standards bic", mavbic.IsValid},
		{"jbub/banking swift", func(v string) bool { return bankswift.Validate(v) == nil }},
	}},
}

type caseFile struct {
	Cases []map[string]any `json:"cases"`
}

func load(tb testing.TB, name string) []map[string]any {
	tb.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "tests", "cases", name))
	if err != nil {
		tb.Fatal(err)
	}
	var f caseFile
	if err := json.Unmarshal(b, &f); err != nil {
		tb.Fatal(err)
	}
	return f.Cases
}

// TestCorrectness logs, for each candidate, the cases where its verdict
// differs from the expected one. It reports; it does not fail.
func TestCorrectness(t *testing.T) {
	for _, op := range operations {
		cases := load(t, op.file)
		for _, c := range op.candidates {
			var wrong []string
			for _, k := range cases {
				v := op.normalise(k["value"].(string))
				if got := safe(c.valid, v); got != k["valid"].(bool) {
					wrong = append(wrong, k["value"].(string))
				}
			}
			t.Logf("%-16s %-28s %2d/%2d agree; differ on %q", op.file, c.name, len(cases)-len(wrong), len(cases), wrong)
		}
	}
}

// safe treats a panic as "not valid", so one crashing library does not stop the comparison.
func safe(f func(string) bool, v string) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	return f(v)
}

func BenchmarkCheck(b *testing.B) {
	for _, op := range operations {
		cases := load(b, op.file)
		values := make([]string, len(cases))
		for i, k := range cases {
			values[i] = op.normalise(k["value"].(string))
		}
		for _, c := range op.candidates {
			b.Run(strings.TrimSuffix(op.file, ".json")+"/"+strings.ReplaceAll(c.name, " ", "_"), func(b *testing.B) {
				for b.Loop() {
					for _, v := range values {
						safe(c.valid, v)
					}
				}
			})
		}
	}
}
