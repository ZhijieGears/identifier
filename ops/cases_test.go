package ops

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// The cases in tests/cases are shared by every implementation of this Gear,
// whatever its language: each case gives the value and the whole expected result.
type caseFile struct {
	Operation string           `json:"operation"`
	Cases     []map[string]any `json:"cases"`
}

func loadCases(t testing.TB, name string) caseFile {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "tests", "cases", name))
	if err != nil {
		t.Fatal(err)
	}
	var f caseFile
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	return f
}

type marshaler interface{ MarshalJSON() ([]byte, error) }

var testToday = time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)

// run maps each case file to the check it exercises.
var run = map[string]func(c map[string]any) marshaler{
	"cn-resident-id.json": func(c map[string]any) marshaler {
		r := CnResidentID(c["value"].(string), testToday)
		return &r
	},
	"uscc.json":      func(c map[string]any) marshaler { r := Uscc(c["value"].(string)); return &r },
	"org-code.json":  func(c map[string]any) marshaler { r := OrgCode(c["value"].(string)); return &r },
	"bank-card.json": func(c map[string]any) marshaler { r := BankCard(c["value"].(string)); return &r },
	"vin.json": func(c map[string]any) marshaler {
		require := true
		if v, ok := c["require_check_digit"].(bool); ok {
			require = v
		}
		r := Vin(c["value"].(string), require)
		return &r
	},
	"container.json": func(c map[string]any) marshaler { r := Container(c["value"].(string)); return &r },
	"iban.json":      func(c map[string]any) marshaler { r := Iban(c["value"].(string)); return &r },
	"bic.json":       func(c map[string]any) marshaler { r := Bic(c["value"].(string)); return &r },
}

func TestCases(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join("..", "tests", "cases", "*.json"))
	for _, path := range files {
		name := filepath.Base(path)
		check, ok := run[name]
		if !ok {
			t.Errorf("%s: no check runs these cases", name)
			continue
		}
		for _, c := range loadCases(t, name).Cases {
			want := map[string]any{}
			for k, v := range c {
				if k != "require_check_digit" {
					want[k] = v
				}
			}
			b, err := check(c).MarshalJSON()
			if err != nil {
				t.Fatal(err)
			}
			var got map[string]any
			if err := json.Unmarshal(b, &got); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("%s %q:\n got  %v\n want %v", name, c["value"], got, want)
			}
		}
	}
}
