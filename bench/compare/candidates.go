package compare

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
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

	"github.com/ZhijieGears/identifier/v3/gen"
	"github.com/ZhijieGears/identifier/v3/ops"
)

type Candidate struct {
	Name      string
	Answer    func(in Input) string
	Footprint string
}

type Input struct {
	Value   string
	Country string
}

const Own = "自己写"

type Part struct {
	Name       string
	File       string
	Cases      func(c map[string]any) bool
	Normalise  func(string) string
	Candidates []Candidate
}

var wants = map[string]func(c map[string]any) string{}

func valid(f func(v string) bool) func(Input) string {
	return func(in Input) string { return strconv.FormatBool(f(in.Value)) }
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

func noParams(c map[string]any) bool {
	_, ok := c["params"]
	return !ok
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func permit(c map[string]any) bool {
	v := upper(str(c["value"]))
	return country("CN")(c) && len(v) >= 2 && (v[:2] == "81" || v[:2] == "82" || v[:2] == "83")
}

func permanent(c map[string]any) bool {
	v := upper(str(c["value"]))
	return country("CN")(c) && (len(v) == 18 && v[0] == '9' || len(v) == 15 && v[0] >= 'A' && v[0] <= 'Z')
}

func both(a, b func(map[string]any) bool) func(map[string]any) bool {
	return func(c map[string]any) bool { return a(c) && b(c) }
}

func not(f func(map[string]any) bool) func(map[string]any) bool {
	return func(c map[string]any) bool { return !f(c) }
}

func long(n int) func(map[string]any) bool {
	return func(c map[string]any) bool { return len(drop(" -")(str(c["value"]))) == n }
}

const cn, es = gen.CountryCheckRequestCountryCN, gen.CountryCheckRequestCountryES

var Parts = []Part{
	{"中国居民身份证", "personal-id.json", both(country("CN"), both(not(permit), not(permanent))), upper, []Candidate{
		{Own, valid(func(v string) bool { return ops.PersonalID(cn, v, today).Valid }), "own"},
		// issue9/webfilter v0.9.0 IsValid writes into its argument, so it gets its own copy.
		{"issue9/webfilter gb11643", valid(func(v string) bool { return webgb11643.IsValid([]byte(v)) }), "webfilter-gb11643"},
		{"guanguans/id-validator", valid(func(v string) bool { return idvalidator.IsValid(v, false) }), "id-validator"},
		{"sleagon/chinaid", valid(func(v string) bool { return chinaid.IDCard(v).Valid() }), "chinaid"},
	}},
	{"中国港澳台居民居住证", "personal-id.json", permit, upper, []Candidate{
		{Own, valid(func(v string) bool { return ops.PersonalID(cn, v, today).Valid }), "own"},
	}},
	{"中国外国人永久居留身份证", "personal-id.json", permanent, upper, []Candidate{
		{Own, valid(func(v string) bool { return ops.PersonalID(cn, v, today).Valid }), "own"},
		{"issue9/webfilter gb11643", valid(func(v string) bool { return webgb11643.IsValid([]byte(v)) }), "webfilter-gb11643"},
		{"guanguans/id-validator", valid(func(v string) bool { return idvalidator.IsValid(v, false) }), "id-validator"},
		{"sleagon/chinaid", valid(func(v string) bool { return chinaid.IDCard(v).Valid() }), "chinaid"},
	}},

	{"西班牙 DNI 与 NIE", "personal-id.json", country("ES"), drop(" -."), []Candidate{
		{Own, valid(func(v string) bool { return ops.PersonalID(es, v, today).Valid }), "own"},
		{"criptalia/spanish_dni_validator", valid(func(v string) bool { return esnif.IsValidDni(v) || esnif.IsValidNie(v) }), "spanish-dni-validator"},
	}},
	{"中国统一社会信用代码", "business-id.json", both(country("CN"), not(long(9))), upper, []Candidate{
		{Own, valid(func(v string) bool { return ops.BusinessID(cn, v).Valid }), "own"},
		{"issue9/webfilter gb32100", valid(func(v string) bool { return webgb32100.IsValid([]byte(v)) }), "webfilter-gb32100"},
	}},
	{"中国组织机构代码", "business-id.json", both(country("CN"), long(9)), upper, []Candidate{
		{Own, valid(func(v string) bool { return ops.BusinessID(cn, v).Valid }), "own"},
	}},
	{"西班牙 NIF（含 CIF）", "business-id.json", country("ES"), drop(" -."), []Candidate{
		{Own, valid(func(v string) bool { return ops.BusinessID(es, v).Valid }), "own"},
		{"criptalia/spanish_dni_validator", valid(esnif.IsValid), "spanish-dni-validator"},
	}},
	{"卡号校验", "bank-card.json", all, drop(" -"), []Candidate{
		{Own, valid(func(v string) bool { return ops.BankCard(v).Valid }), "own"},
		{"issue9/webfilter luhn", valid(func(v string) bool { return webluhn.IsValid([]byte(v)) }), "webfilter-luhn"},
		{"vdlbk/mimir", valid(func(v string) bool {
			want, got, err := mimir.GetPaymentCardCheckDigits(v)
			return err == nil && want == got
		}), "mimir"},
	}},
	{"IBAN", "iban.json", all, drop(" "), []Candidate{
		{Own, valid(func(v string) bool { return ops.Iban(v).Valid }), "own"},
		{"jbub/banking iban", valid(func(v string) bool { return bankiban.Validate(v) == nil }), "banking-iban"},
		{"mavolin/standards iban", valid(maviban.IsValid), "standards-iban"},
		{"vdlbk/mimir", valid(func(v string) bool { return mimir.IsIBANValid(v) == nil }), "mimir"},
	}},
	{"SWIFT BIC", "bic.json", all, upper, []Candidate{
		{Own, valid(func(v string) bool { return ops.Bic(v).Valid }), "own"},
		{"mavolin/standards bic", valid(mavbic.IsValid), "standards-bic"},
		{"jbub/banking swift", valid(func(v string) bool { return bankswift.Validate(v) == nil }), "banking-swift"},
	}},
	{"ISBN", "isbn.json", all, drop(" -"), []Candidate{
		{Own, valid(func(v string) bool { return ops.Isbn(v).Valid }), "own"},
		{"moraes/isbn", valid(moraesisbn.Validate), "moraes-isbn"},
		{"lukasaron/isbn", valid(func(v string) bool { return lukasisbn.NewISBN(v).IsValid() }), "lukasaron-isbn"},
		{"skowalak/isbn", valid(func(v string) bool {
			if len(v) == 10 {
				_, err := skowalakisbn.ISBN10(v)
				return err == nil
			}
			_, err := skowalakisbn.ISBN13(v)
			return err == nil
		}), "skowalak-isbn"},
		{"osamingo/checkdigit", valid(func(v string) bool {
			if len(v) == 10 {
				return checkdigit.NewISBN10().Verify(v)
			}
			return checkdigit.NewISBN13().Verify(v)
		}), "checkdigit"},
	}},
	{"IMEI", "imei.json", all, drop(" -/"), []Candidate{
		{Own, valid(func(v string) bool { return ops.Imei(v).Valid }), "own"},
		{"osamingo/checkdigit", valid(func(v string) bool { return len(v) == 15 && checkdigit.NewLuhn().Verify(v) }), "checkdigit"},
	}},
	{"LEI", "lei.json", all, drop(" "), []Candidate{
		{Own, valid(func(v string) bool { return ops.Lei(v).Valid }), "own"},
		{"robfordww/finident", valid(func(v string) bool { ok, _ := finident.ValidateLEI(v); return ok }), "finident"},
		{"trisacrypto/lei", valid(func(v string) bool { _, err := trisalei.Parse(v); return err == nil }), "trisacrypto-lei"},
	}},
	{"ISIN", "isin.json", all, drop(" "), []Candidate{
		{Own, valid(func(v string) bool { return ops.Isin(v).Valid }), "own"},
		{"robfordww/finident", valid(func(v string) bool { ok, _ := finident.ValidateISIN(v); return ok }), "finident"},
		{"cmdscale.com/corfin", valid(func(v string) bool { _, err := corfin.NewISIN(v); return err == nil }), "corfin"},
	}},
	{"运单号", "waybill.json", all, drop(" -"), []Candidate{
		{Own, valid(func(v string) bool { return ops.Waybill(v).Valid }), "own"},
	}},
	{"中国车牌号", "plate.json", country("CN"), func(v string) string { return v }, []Candidate{
		{Own, valid(func(v string) bool { return ops.Plate(cn, v).Valid }), "own"},
	}},
	{"西班牙车牌号", "plate.json", country("ES"), func(v string) string { return v }, []Candidate{
		{Own, valid(func(v string) bool { return ops.Plate(es, v).Valid }), "own"},
	}},
	{"中国证件号码", "travel-document.json", country("CN"), drop(" -"), []Candidate{
		{Own, valid(func(v string) bool { return ops.TravelDocument(cn, v).Valid }), "own"},
	}},
	{"西班牙护照号码", "travel-document.json", country("ES"), drop(" -"), []Candidate{
		{Own, valid(func(v string) bool { return ops.TravelDocument(es, v).Valid }), "own"},
	}},
	{"机读区（MRZ）", "mrz.json", all, mrzConcat, []Candidate{
		{Own, valid(func(v string) bool { return ops.Mrz(v, today).Valid }), "own"},
		{"gmrtd/gmrtd mrz", valid(func(v string) bool { _, err := gmrtdmrz.MrzDecode(v); return err == nil }), "gmrtd-mrz"},
	}},
	{"VIN", "vin.json", noParams, upper, []Candidate{
		{Own, valid(func(v string) bool { return ops.Vin(v, true).Valid }), "own"},
	}},
	{"集装箱号", "container.json", all, upper, []Candidate{
		{Own, valid(func(v string) bool { return ops.Container(v).Valid }), "own"},
	}},
	{"电话号码", "phone.json", all, func(v string) string { return v }, []Candidate{
		{Own, ownPhone, "own-phone"},
		{"nyaruka/phonenumbers", nyarukaPhone, "nyaruka-phonenumbers"},
		{"ttacon/libphonenumber", ttaconPhone, "ttacon-libphonenumber"},
	}},
	{"标准号", "standard.json", noParams, func(v string) string { return v }, []Candidate{
		{Own, valid(func(v string) bool { return ops.Standard(v, today, nil).Valid }), "own"},
	}},
}

func (p Part) Input(c Candidate) func(Input) string {
	if c.Name == Own {
		return c.Answer
	}
	return func(in Input) string { return c.Answer(Input{Value: p.Normalise(in.Value), Country: in.Country}) }
}

func (p Part) WantOf(c map[string]any) string {
	if want, ok := wants[p.File]; ok {
		return want(c)
	}
	v, _ := c["valid"].(bool)
	return strconv.FormatBool(v)
}

func InputOf(c map[string]any) Input {
	p, _ := c["params"].(map[string]any)
	country, _ := p["country"].(string)
	return Input{Value: str(c["value"]), Country: country}
}

func BenchPart(name string) string { return strings.ReplaceAll(name, " ", "_") }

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
