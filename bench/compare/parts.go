package compare

import (
	"fmt"
	"slices"

	"github.com/ZhijieGears/devkit/go/bench"

	"github.com/ZhijieGears/identifier/v3/bench/adapt/banking"
	"github.com/ZhijieGears/identifier/v3/bench/adapt/checkdigit"
	"github.com/ZhijieGears/identifier/v3/bench/adapt/chinaid"
	"github.com/ZhijieGears/identifier/v3/bench/adapt/corfin"
	"github.com/ZhijieGears/identifier/v3/bench/adapt/finident"
	"github.com/ZhijieGears/identifier/v3/bench/adapt/gmrtd"
	"github.com/ZhijieGears/identifier/v3/bench/adapt/idvalidator"
	"github.com/ZhijieGears/identifier/v3/bench/adapt/mimir"
	"github.com/ZhijieGears/identifier/v3/bench/adapt/nyaruka"
	"github.com/ZhijieGears/identifier/v3/bench/adapt/own"
	"github.com/ZhijieGears/identifier/v3/bench/adapt/skowalakisbn"
	"github.com/ZhijieGears/identifier/v3/bench/adapt/spanishdni"
	"github.com/ZhijieGears/identifier/v3/bench/adapt/standards"
	"github.com/ZhijieGears/identifier/v3/bench/adapt/trisalei"
	"github.com/ZhijieGears/identifier/v3/bench/adapt/ttacon"
	"github.com/ZhijieGears/identifier/v3/bench/adapt/value"
	"github.com/ZhijieGears/identifier/v3/bench/adapt/webfilter"
	"github.com/ZhijieGears/identifier/v3/bench/cases"
	"github.com/ZhijieGears/identifier/v3/internal/casejson"
)

const Own = "自己写"

type Candidate struct {
	Name      string
	Footprint string
	Prepare   func(c map[string]any) any
	Run       func(in any) any
	Same      bool
}

func (c Candidate) Input(k map[string]any) any {
	if c.Prepare == nil {
		return k
	}
	return c.Prepare(k)
}

type Part struct {
	Name       string
	Input      []string
	Candidates []Candidate
	Check      func(got any, k map[string]any) bool
}

// valid compares a candidate's verdict: most libraries say only whether a value is valid.
func valid(got any, k map[string]any) bool { return got == k["valid"] }

func phone(got any, k map[string]any) bool { return got == value.PhoneWant(k) }

func c(name, footprint string, run func(any) any) Candidate {
	return Candidate{Name: name, Footprint: footprint, Prepare: value.Prepare, Run: run}
}

// Parts lists, for the parts timed under the gate of launchpad docs/platform/gears.md section 2.3 (at least two
// candidates pass fit), only those candidates, each with its footprint program; the other parts list every
// candidate without one, for their case counts.
var Parts = []Part{
	{Name: "中国居民身份证", Check: valid, Candidates: []Candidate{
		c(Own, "own-cn-resident", own.PersonalID), c("guanguans/id-validator", "idvalidator", idvalidator.Run),
	}},
	{Name: "中国港澳台居民居住证", Check: valid, Candidates: []Candidate{c(Own, "", own.PersonalID)}},
	{Name: "中国外国人永久居留身份证", Check: valid, Candidates: []Candidate{
		c(Own, "", own.PersonalID), c("issue9/webfilter gb11643", "", webfilter.GB11643),
		c("guanguans/id-validator", "", idvalidator.Run), c("sleagon/chinaid", "", chinaid.Run),
	}},
	{Name: "西班牙 DNI 与 NIE", Check: valid, Candidates: []Candidate{
		c(Own, "own-es-person", own.PersonalID), c("criptalia/spanish_dni_validator", "spanishdni-person", spanishdni.Person),
	}},
	{Name: "中国统一社会信用代码", Check: valid, Candidates: []Candidate{
		c(Own, "", own.BusinessID), c("issue9/webfilter gb32100", "", webfilter.GB32100),
	}},
	{Name: "中国组织机构代码", Check: valid, Candidates: []Candidate{c(Own, "", own.BusinessID)}},
	{Name: "西班牙 NIF（含 CIF）", Check: valid, Candidates: []Candidate{
		c(Own, "", own.BusinessID), c("criptalia/spanish_dni_validator", "", spanishdni.Nif),
	}},
	{Name: "卡号校验", Check: valid, Candidates: []Candidate{
		c(Own, "", own.BankCard), c("issue9/webfilter luhn", "", webfilter.Luhn), c("vdlbk/mimir", "", mimir.Card),
	}},
	{Name: "IBAN", Check: valid, Candidates: []Candidate{
		c(Own, "", own.Iban), c("jbub/banking iban", "", banking.Iban), c("mavolin/standards iban", "", standards.Iban),
		c("vdlbk/mimir", "", mimir.Iban),
	}},
	{Name: "SWIFT BIC", Check: valid, Candidates: []Candidate{
		c(Own, "", own.Bic), c("mavolin/standards bic", "", standards.Bic), c("jbub/banking swift", "", banking.Swift),
	}},
	{Name: "ISBN", Check: valid, Candidates: []Candidate{
		c(Own, "own-isbn", own.Isbn), c("skowalak/isbn", "skowalakisbn", skowalakisbn.Run),
	}},
	{Name: "IMEI", Check: valid, Candidates: []Candidate{
		c(Own, "", own.Imei), c("osamingo/checkdigit", "", checkdigit.Imei),
	}},
	{Name: "LEI", Check: valid, Candidates: []Candidate{
		c(Own, "own-lei", own.Lei), c("trisacrypto/lei", "trisalei", trisalei.Run),
	}},
	{Name: "ISIN", Check: valid, Candidates: []Candidate{
		c(Own, "", own.Isin), c("robfordww/finident", "", finident.Isin), c("cmdscale.com/corfin", "", corfin.Run),
	}},
	{Name: "运单号", Check: valid, Candidates: []Candidate{c(Own, "", own.Waybill)}},
	{Name: "中国车牌号", Check: valid, Candidates: []Candidate{c(Own, "", own.Plate)}},
	{Name: "西班牙车牌号", Check: valid, Candidates: []Candidate{c(Own, "", own.Plate)}},
	{Name: "中国证件号码", Check: valid, Candidates: []Candidate{c(Own, "", own.TravelDocument)}},
	{Name: "西班牙护照号码", Check: valid, Candidates: []Candidate{c(Own, "", own.TravelDocument)}},
	{Name: "机读区（MRZ）", Check: valid, Candidates: []Candidate{c(Own, "", own.Mrz), c("gmrtd/gmrtd mrz", "", gmrtd.Run)}},
	{Name: "VIN", Check: valid, Candidates: []Candidate{c(Own, "", own.Vin)}},
	{Name: "集装箱号", Check: valid, Candidates: []Candidate{c(Own, "", own.Container)}},
	{Name: "电话号码", Check: phone, Candidates: []Candidate{
		{Name: Own, Prepare: own.PreparePhone, Run: own.Phone}, c("nyaruka/phonenumbers", "", nyaruka.Run),
		c("ttacon/libphonenumber", "", ttacon.Run),
	}},
	{Name: "标准号", Check: valid, Candidates: []Candidate{c(Own, "", own.Standard)}},
}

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

func (p Part) OwnIndex() int {
	return slices.IndexFunc(p.Candidates, func(c Candidate) bool { return c.Name == Own })
}

func (p Part) Cases(root string) ([]map[string]any, []string, error) {
	src, err := cases.Of(p.Name)
	if err != nil {
		return nil, nil, err
	}
	return src.Read(p.Name, root)
}

func (p Part) BenchCandidates(cs []map[string]any, echo []string) []bench.Candidate {
	out := make([]bench.Candidate, len(p.Candidates))
	for i, c := range p.Candidates {
		out[i] = bench.Candidate{Calls: make([]func(), len(cs)), Pass: make([]bool, len(cs)), Same: c.Same}
		for j, k := range cs {
			in := c.Input(k)
			out[i].Calls[j] = func() { c.Run(in) }
			out[i].Pass[j] = p.Passes(c, in, k, echo)
		}
	}
	return out
}

func (p Part) Passes(c Candidate, in any, k map[string]any, echo []string) (pass bool) {
	defer func() {
		if recover() != nil {
			pass = false
		}
	}()
	if p.Check != nil {
		return p.Check(c.Run(in), k)
	}
	return casejson.Matches(c.Run(in), k, p.Input, echo)
}
