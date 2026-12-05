package ops

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/ZhijieGears/identifier/v3/gen"
)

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

func param(c map[string]any, k string) any {
	p, _ := c["params"].(map[string]any)
	return p[k]
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

type marshaler interface{ MarshalJSON() ([]byte, error) }

var testToday = time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)

var run = map[string]func(c map[string]any) marshaler{
	"personal-id.json": func(c map[string]any) marshaler {
		r := PersonalID(gen.CountryCheckRequestCountry(str(param(c, "country"))), str(c["value"]), testToday)
		return &r
	},
	"business-id.json": func(c map[string]any) marshaler {
		r := BusinessID(gen.CountryCheckRequestCountry(str(param(c, "country"))), str(c["value"]))
		return &r
	},
	"plate.json": func(c map[string]any) marshaler {
		r := Plate(gen.CountryCheckRequestCountry(str(param(c, "country"))), str(c["value"]))
		return &r
	},
	"travel-document.json": func(c map[string]any) marshaler {
		r := TravelDocument(gen.CountryCheckRequestCountry(str(param(c, "country"))), str(c["value"]))
		return &r
	},
	"bank-card.json": func(c map[string]any) marshaler { r := BankCard(str(c["value"])); return &r },
	"vin.json": func(c map[string]any) marshaler {
		require := true
		if v, ok := param(c, "require_check_digit").(bool); ok {
			require = v
		}
		r := Vin(str(c["value"]), require)
		return &r
	},
	"container.json": func(c map[string]any) marshaler { r := Container(str(c["value"])); return &r },
	"isbn.json":      func(c map[string]any) marshaler { r := Isbn(str(c["value"])); return &r },
	"imei.json":      func(c map[string]any) marshaler { r := Imei(str(c["value"])); return &r },
	"lei.json":       func(c map[string]any) marshaler { r := Lei(str(c["value"])); return &r },
	"isin.json":      func(c map[string]any) marshaler { r := Isin(str(c["value"])); return &r },
	"waybill.json":   func(c map[string]any) marshaler { r := Waybill(str(c["value"])); return &r },
	"mrz.json":       func(c map[string]any) marshaler { r := Mrz(str(c["value"]), testToday); return &r },
	"iban.json":      func(c map[string]any) marshaler { r := Iban(str(c["value"])); return &r },
	"standard.json": func(c map[string]any) marshaler {
		var statuses []gen.StandardStatus
		if p := param(c, "statuses"); p != nil {
			b, _ := json.Marshal(p)
			var req gen.StandardCheckRequest
			if err := req.UnmarshalJSON([]byte(`{"values":["x"],"statuses":` + string(b) + `}`)); err != nil {
				panic(err)
			}
			statuses = req.Statuses
		}
		r := Standard(str(c["value"]), testToday, NewStandardIndex(statuses, testToday))
		return &r
	},
	"bic.json": func(c map[string]any) marshaler { r := Bic(str(c["value"])); return &r },
}

var needData = map[string]bool{"phone.json": true}

func TestCases(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join("..", "tests", "cases", "*.json"))
	for _, path := range files {
		name := filepath.Base(path)
		check, ok := run[name]
		if needData[name] {
			continue
		}
		if !ok {
			t.Errorf("%s: no check runs these cases", name)
			continue
		}
		for _, c := range loadCases(t, name).Cases {
			want := map[string]any{}
			for k, v := range c {
				if k != "params" {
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
