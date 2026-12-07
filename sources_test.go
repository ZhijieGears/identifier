package identifier

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	gearkit "github.com/ZhijieGears/gearkit/go"

	"github.com/ZhijieGears/identifier/v3/gen"
	"github.com/ZhijieGears/identifier/v3/internal/casejson"
	"github.com/ZhijieGears/identifier/v3/ops"
)

func readSource(t *testing.T, v any, path ...string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(append([]string{"tests", "sources"}, path...)...))
	if err == nil {
		err = casejson.Decode(b, v)
	}
	if err != nil {
		t.Fatal(err)
	}
}

type validity struct {
	Vectors []struct {
		Value string `json:"value"`
		Valid bool   `json:"valid"`
	} `json:"vectors"`
}

// TestIbanAgainstJbub compares the own check with jbub/banking v0.8.0, the reference, on the SWIFT IBAN Registry's
// examples and every one-character change of them, for the countries it knows and structures the same way
// (bench/vectors writes the vectors).
func TestIbanAgainstJbub(t *testing.T) {
	var f struct {
		Examples []struct {
			Example  string   `json:"example"`
			Skip     string   `json:"skip"`
			Accepted []string `json:"accepted"`
		} `json:"examples"`
	}
	readSource(t, &f, "jbub-banking", "iban.json")
	const alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	n := 0
	for _, e := range f.Examples {
		if !ops.Iban(e.Example).Valid {
			t.Errorf("%s: own rejects a registry example", e.Example)
		}
		if e.Skip != "" {
			continue
		}
		values := []string{e.Example[:len(e.Example)-1]}
		for i := range len(e.Example) {
			for _, c := range alphabet {
				values = append(values, e.Example[:i]+string(c)+e.Example[i+1:])
			}
		}
		for _, v := range values {
			if own, ref := ops.Iban(v).Valid, slices.Contains(e.Accepted, v); own != ref {
				t.Errorf("%s: own %v, jbub/banking %v", v, own, ref)
			}
			n++
		}
	}
	if n == 0 {
		t.Fatal("no values compared")
	}
}

func TestWaybillAgainstTrackingNumberData(t *testing.T) {
	var f validity
	readSource(t, &f, "tracking_number_data", "s10.json")
	for _, v := range f.Vectors {
		if got := ops.Waybill(v.Value).Valid; got != v.Valid {
			t.Errorf("%s: own %v, tracking_number_data %v", v.Value, got, v.Valid)
		}
	}
}

// stdnumDiffers are the values where the contract differs from python-stdnum 2.2 on purpose: it accepts a 14-digit
// IMEI without its check digit (tests/cases/imei.json).
var stdnumDiffers = []string{"35209900176148"}

// TestAgainstPythonStdnum compares validity with python-stdnum 2.2, the reference, on the values of the case files
// it covers (bench/stdnum writes the vectors).
func TestAgainstPythonStdnum(t *testing.T) {
	es := gen.CountryCheckRequestCountryES
	checks := map[string]func(string) bool{
		"personal-id.json": func(v string) bool { return ops.PersonalID(es, v, today).Valid },
		"business-id.json": func(v string) bool { return ops.BusinessID(es, v).Valid },
		"imei.json":        func(v string) bool { return ops.Imei(v).Valid },
		"isbn.json":        func(v string) bool { return ops.Isbn(v).Valid },
		"isin.json":        func(v string) bool { return ops.Isin(v).Valid },
		"lei.json":         func(v string) bool { return ops.Lei(v).Valid },
	}
	for file, check := range checks {
		var f validity
		readSource(t, &f, "python-stdnum", file)
		if len(f.Vectors) == 0 {
			t.Errorf("%s: no vectors", file)
		}
		for _, v := range f.Vectors {
			if got := check(v.Value); got != v.Valid && !slices.Contains(stdnumDiffers, v.Value) {
				t.Errorf("%s %q: own %v, python-stdnum %v", file, v.Value, got, v.Valid)
			}
		}
	}
}

// TestPhoneAgainstPythonPhonenumbers compares every field of the phone results with phonenumbers 9.0.45, the Python
// port of libphonenumber v9.0.45 on the same metadata, the reference: on the values of tests/cases/phone.json and on
// every example number of PhoneNumberMetadata.xml written the ways people write it (bench/phonenumbers writes the
// vectors).
func TestPhoneAgainstPythonPhonenumbers(t *testing.T) {
	var f struct {
		Vectors []map[string]any `json:"vectors"`
	}
	readSource(t, &f, "python-phonenumbers", "phone.json")
	g, _, err := New(dataDir(t), gearkit.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Vectors) == 0 {
		t.Fatal("no vectors")
	}
	for _, v := range f.Vectors {
		value, _ := v["value"].(string)
		req := &gen.PhoneCheckRequest{Values: []string{value}}
		if p, ok := v["params"].(map[string]any); ok {
			if country, ok := p["country"].(string); ok {
				req.Country = gen.NewOptString(country)
			}
		}
		out, err := g.CheckPhone(context.Background(), req)
		if err != nil {
			t.Fatal(err)
		}
		if got := &out.Results[0]; !casejson.Matches(got, v, nil, []string{"value"}) {
			b, _ := got.MarshalJSON()
			t.Errorf("%v %q: own %s, phonenumbers %v", v["params"], v["value"], b, v)
		}
	}
}
