package data

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"testing"

	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/identifier/v3/ops"
)

func testPhones(t *testing.T) *ops.Phones {
	t.Helper()
	root, err := os.OpenRoot(filepath.Join("phonemeta", "sources"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	meta, rows, err := phonemeta.Build(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	meta.Name, meta.Snapshot = "phonemeta", true
	b, err := datapack.Build(meta, rows)
	if err != nil {
		t.Fatal(err)
	}
	p, err := datapack.Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	phones, err := PhonesOf(p)
	if err != nil {
		t.Fatal(err)
	}
	return phones
}

// libphonenumber's ExampleNumbersTest
// (https://github.com/google/libphonenumber/blob/v9.0.45/java/libphonenumber/test/com/google/i18n/phonenumbers/ExampleNumbersTest.java)
// checks that the example number of every type of every territory is valid and of that type; a fixed-line or
// mobile example may be fixed_line_or_mobile. The country is not checked: a number shared by the regions of a
// calling code (the toll-free numbers of +1) belongs to the first of them that has it.
func TestExampleNumbers(t *testing.T) {
	phones := testPhones(t)
	b, err := os.ReadFile(filepath.Join("phonemeta", "sources", "PhoneNumberMetadata.xml"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Territories []xmlTerritory `xml:"territories>territory"`
	}
	if err := xml.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, x := range doc.Territories {
		region, _ := x.Attrs.get("id")
		code, _ := x.Attrs.get("countryCode")
		for _, d := range []struct {
			desc *xmlDesc
			typ  string
		}{
			{x.FixedLine, "fixed_line"},
			{x.Mobile, "mobile"},
			{x.TollFree, "toll_free"},
			{x.PremiumRate, "premium_rate"},
			{x.SharedCost, "shared_cost"},
			{x.Voip, "voip"},
			{x.PersonalNumber, "personal_number"},
			{x.Pager, "pager"},
			{x.Uan, "uan"},
			{x.Voicemail, "voicemail"},
		} {
			if d.desc == nil || d.desc.Example == "" {
				continue
			}
			n++
			value, country := d.desc.Example, region
			if region == "001" {
				value, country = "+"+code+d.desc.Example, ""
			}
			r, err := ops.Phone(phones, country, value)
			if err != nil {
				t.Fatal(err)
			}
			typ := r.Type.Or("")
			if typ == "fixed_line_or_mobile" && (d.typ == "fixed_line" || d.typ == "mobile") {
				typ = d.typ
			}
			if !r.Valid || typ != d.typ || r.NationalNumber.Or("") != d.desc.Example {
				t.Errorf("%s %s %s: valid %v, type %s, national number %s, problems %v", region, d.typ,
					d.desc.Example, r.Valid, r.Type.Or(""), r.NationalNumber.Or(""), r.Problems)
			}
		}
	}
	if n < 1000 {
		t.Errorf("only %d example numbers", n)
	}
}
