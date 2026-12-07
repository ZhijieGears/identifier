package cases

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ZhijieGears/identifier/v3/internal/casejson"
)

type Source struct {
	File     string
	Select   func(c map[string]any) bool
	Generate func() []map[string]any
}

var Sources = map[string]Source{
	"中国居民身份证":        {File: "personal-id.json", Select: both(country("CN"), not(permit), not(permanent))},
	"中国港澳台居民居住证":     {File: "personal-id.json", Select: permit},
	"中国外国人永久居留身份证":   {File: "personal-id.json", Select: permanent},
	"西班牙 DNI 与 NIE":  {File: "personal-id.json", Select: country("ES")},
	"中国统一社会信用代码":     {File: "business-id.json", Select: both(country("CN"), not(long(9)))},
	"中国组织机构代码":       {File: "business-id.json", Select: both(country("CN"), long(9))},
	"西班牙 NIF（含 CIF）": {File: "business-id.json", Select: country("ES")},
	"卡号校验":           {File: "bank-card.json"},
	"IBAN":           {File: "iban.json"},
	"SWIFT BIC":      {File: "bic.json"},
	"ISBN":           {File: "isbn.json"},
	"IMEI":           {File: "imei.json"},
	"LEI":            {File: "lei.json"},
	"ISIN":           {File: "isin.json"},
	"运单号":            {File: "waybill.json"},
	"中国车牌号":          {File: "plate.json", Select: country("CN")},
	"西班牙车牌号":         {File: "plate.json", Select: country("ES")},
	"中国证件号码":         {File: "travel-document.json", Select: country("CN")},
	"西班牙护照号码":        {File: "travel-document.json", Select: country("ES")},
	"机读区（MRZ）":       {File: "mrz.json"},
	"VIN":            {File: "vin.json", Select: noParams},
	"集装箱号":           {File: "container.json"},
	"电话号码":           {File: "phone.json"},
	"标准号":            {File: "standard.json", Select: noParams},
}

func Param(c map[string]any, name string) string {
	p, _ := c["params"].(map[string]any)
	s, _ := p[name].(string)
	return s
}

func Value(c map[string]any) string {
	s, _ := c["value"].(string)
	return s
}

func country(want string) func(map[string]any) bool {
	return func(c map[string]any) bool { return Param(c, "country") == want }
}

func both(fs ...func(map[string]any) bool) func(map[string]any) bool {
	return func(c map[string]any) bool {
		for _, f := range fs {
			if !f(c) {
				return false
			}
		}
		return true
	}
}

func not(f func(map[string]any) bool) func(map[string]any) bool {
	return func(c map[string]any) bool { return !f(c) }
}

func noParams(c map[string]any) bool {
	_, ok := c["params"]
	return !ok
}

func compact(c map[string]any) string {
	return strings.ToUpper(strings.NewReplacer(" ", "", "-", "").Replace(Value(c)))
}

func long(n int) func(map[string]any) bool {
	return func(c map[string]any) bool { return len(compact(c)) == n }
}

// GB 11643 numbers of residence permits for Hong Kong, Macao and Taiwan residents start with 81, 82 or 83
// (《港澳台居民居住证申领发放办法》, 2018).
func permit(c map[string]any) bool {
	v := compact(c)
	return country("CN")(c) && len(v) >= 2 && (v[:2] == "81" || v[:2] == "82" || v[:2] == "83")
}

// Foreign permanent resident ID numbers: 18 digits starting with 9, or the 15-character numbers starting with
// three letters (National Immigration Administration notice of 2023-10-13).
func permanent(c map[string]any) bool {
	v := compact(c)
	return country("CN")(c) && (len(v) == 18 && v[0] == '9' || len(v) == 15 && v[0] >= 'A' && v[0] <= 'Z')
}

func Of(part string) (Source, error) {
	s, ok := Sources[part]
	if !ok {
		return Source{}, fmt.Errorf("no case source for part %q in bench/cases", part)
	}
	return s, nil
}

func (s Source) Read(part, root string) ([]map[string]any, []string, error) {
	var out []map[string]any
	var echo []string
	if s.File != "" {
		b, err := os.ReadFile(filepath.Join(root, "tests", "cases", s.File))
		if err != nil {
			return nil, nil, err
		}
		var f struct {
			Echo  []string         `json:"echo"`
			Cases []map[string]any `json:"cases"`
		}
		if err := casejson.Decode(b, &f); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", s.File, err)
		}
		echo = f.Echo
		for _, c := range f.Cases {
			c = casejson.ForBuild(c)
			if s.Select == nil || s.Select(c) {
				out = append(out, c)
			}
		}
	}
	if s.Generate != nil {
		out = append(out, s.Generate()...)
	}
	if len(out) == 0 {
		return nil, nil, fmt.Errorf("%s: no cases selected from the file %q and none generated", part, s.File)
	}
	return out, echo, nil
}
