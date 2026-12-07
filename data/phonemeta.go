package data

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/identifier/v3/ops"
)

// libphonenumber (https://github.com/google/libphonenumber, Apache License 2.0) keeps the numbering plans of every
// country in resources/PhoneNumberMetadata.xml; each release is a tag.
const libphonenumberTag = "v9.0.45"

var phonemeta = build.Recipe{
	License: "Apache-2.0",
	Attribution: "libphonenumber " + libphonenumberTag + " metadata (PhoneNumberMetadata.xml), Copyright The " +
		"Libphonenumber Authors, licensed under the Apache License 2.0, whose text is included in the package " +
		"(https://github.com/google/libphonenumber)",
	Snapshot: true,
	// libphonenumber publishes a release about every two weeks: 30 tags from v9.0.16 (2025-10-10) to v9.0.45
	// (2026-12-04), the longest gap 29 days (https://github.com/google/libphonenumber/releases).
	Updates: "P2W",
	Sources: func(time.Time) map[string]string {
		base := "https://raw.githubusercontent.com/google/libphonenumber/" + libphonenumberTag + "/"
		return map[string]string{
			"LICENSE":                 base + "LICENSE",
			"PhoneNumberMetadata.xml": base + "resources/PhoneNumberMetadata.xml",
		}
	},
	Build: buildPhonemeta,
}

// PhonemetaColumns: row 0 is the libphonenumber release, row 1 its licence; then a row per territory with its region
// (001 for the non-geographic entities, as in libphonenumber v9.0.45), calling code and metadata as JSON
// (ops.PhoneTerritory), grouped by calling code in the order libphonenumber v9.0.45 tries the regions of a code: the
// main one, then the others as PhoneNumberMetadata.xml lists them (BuildMetadataFromXml
// .buildCountryCodeToRegionCodeMap). The indexes are searched in place, nothing is built when the package loads
// (launchpad docs/platform/gears.md section 3.3): region_key is the region of a geographic territory, code_key the
// calling code on the first row of its group.
var PhonemetaColumns = []string{"kind", "region", "calling_code", "region_key", "code_key", "value"}

func buildPhonemeta(sources *os.Root, _ []datapack.Source) (datapack.Meta, []datapack.Row, error) {
	fail := func(err error) (datapack.Meta, []datapack.Row, error) { return datapack.Meta{}, nil, err }
	license, err := sources.ReadFile("LICENSE")
	if err != nil {
		return fail(err)
	}
	b, err := sources.ReadFile("PhoneNumberMetadata.xml")
	if err != nil {
		return fail(err)
	}
	territories, err := PhoneTerritories(b)
	if err != nil {
		return fail(err)
	}
	row := func(values map[string]string) datapack.Row {
		return datapack.Row{From: datapack.OpenFrom, To: datapack.OpenTo, Values: values}
	}
	rows := []datapack.Row{
		row(map[string]string{"kind": "release", "value": libphonenumberTag}),
		row(map[string]string{"kind": "license", "value": string(license)}),
	}
	slices.SortStableFunc(territories, func(a, b ops.PhoneTerritory) int {
		if a.CallingCode != b.CallingCode {
			return a.CallingCode - b.CallingCode
		}
		switch {
		case a.Main && !b.Main:
			return -1
		case b.Main && !a.Main:
			return 1
		}
		return 0
	})
	for i, t := range territories {
		j, err := json.Marshal(t)
		if err != nil {
			return fail(err)
		}
		cc := strconv.Itoa(t.CallingCode)
		values := map[string]string{"kind": "territory", "region": t.Region, "calling_code": cc, "value": string(j)}
		if t.Region != ops.PhoneNonGeoRegion {
			values["region_key"] = t.Region
		}
		if i == 0 || territories[i-1].CallingCode != t.CallingCode {
			values["code_key"] = cc
		}
		rows = append(rows, row(values))
	}
	keys := map[string][]string{"region": {"region_key"}, "calling_code": {"code_key"}}
	return datapack.Meta{Columns: PhonemetaColumns, Keys: keys}, rows, nil
}

func PhonesOf(p *datapack.Pack) (*ops.Phones, error) {
	if p.Rows() < 3 || p.Value(0, "kind") != "release" || !p.HasIndex("region") || !p.HasIndex("calling_code") {
		return nil, errors.New("phonemeta: not a package of this recipe (no release row, territories or indexes)")
	}
	return ops.NewPhones(p.Value(0, "value"), phoneRows{p}), nil
}

type phoneRows struct{ p *datapack.Pack }

func (r phoneRows) Region(code string) (int, bool) {
	rows := r.p.Find("region", code, nil)
	if len(rows) == 0 {
		return 0, false
	}
	return rows[0], true
}

func (r phoneRows) Code(cc int) []int {
	key := strconv.Itoa(cc)
	rows := r.p.Find("calling_code", key, nil)
	if len(rows) == 0 {
		return nil
	}
	for i := rows[0] + 1; i < r.p.Rows() && r.p.Value(i, "calling_code") == key; i++ {
		rows = append(rows, i)
	}
	return rows
}

func (r phoneRows) RegionOf(row int) string { return r.p.Value(row, "region") }

func (r phoneRows) Metadata(row int) string { return r.p.Value(row, "value") }

type xmlAttrs []xml.Attr

func (a xmlAttrs) get(name string) (string, bool) {
	for _, x := range a {
		if x.Name.Local == name {
			return x.Value, true
		}
	}
	return "", false
}

type xmlDesc struct {
	Pattern         string `xml:"nationalNumberPattern"`
	Example         string `xml:"exampleNumber"`
	PossibleLengths []struct {
		National  string `xml:"national,attr"`
		LocalOnly string `xml:"localOnly,attr"`
	} `xml:"possibleLengths"`
}

type xmlTerritory struct {
	Attrs   xmlAttrs `xml:",any,attr"`
	Formats []struct {
		Attrs         xmlAttrs `xml:",any,attr"`
		LeadingDigits []string `xml:"leadingDigits"`
		Format        []string `xml:"format"`
		IntlFormat    []string `xml:"intlFormat"`
	} `xml:"availableFormats>numberFormat"`
	General                *xmlDesc `xml:"generalDesc"`
	FixedLine              *xmlDesc `xml:"fixedLine"`
	Mobile                 *xmlDesc `xml:"mobile"`
	TollFree               *xmlDesc `xml:"tollFree"`
	PremiumRate            *xmlDesc `xml:"premiumRate"`
	SharedCost             *xmlDesc `xml:"sharedCost"`
	Voip                   *xmlDesc `xml:"voip"`
	PersonalNumber         *xmlDesc `xml:"personalNumber"`
	Pager                  *xmlDesc `xml:"pager"`
	Uan                    *xmlDesc `xml:"uan"`
	Voicemail              *xmlDesc `xml:"voicemail"`
	NoInternationalDialing *xmlDesc `xml:"noInternationalDialling"`
}

// compactRE drops what RE2's \s matches (https://github.com/google/re2/wiki/Syntax: [\t\n\f\r ]), the layout
// whitespace of PhoneNumberMetadata.xml's patterns.
func compactRE(s string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '\t', '\n', '\f', '\r', ' ':
			return -1
		}
		return r
	}, s)
}

// PhoneTerritories reads PhoneNumberMetadata.xml as libphonenumber's BuildMetadataFromXml does
// (https://github.com/google/libphonenumber/blob/v9.0.45/tools/java/common/src/com/google/i18n/phonenumbers/BuildMetadataFromXml.java),
// leaving out the carrier codes, example numbers and the descriptions only the short-number and formatting
// helpers use.
func PhoneTerritories(b []byte) ([]ops.PhoneTerritory, error) {
	var doc struct {
		Territories []xmlTerritory `xml:"territories>territory"`
	}
	if err := xml.Unmarshal(b, &doc); err != nil {
		return nil, fmt.Errorf("PhoneNumberMetadata.xml: %w", err)
	}
	if len(doc.Territories) == 0 {
		return nil, errors.New("PhoneNumberMetadata.xml has no territories")
	}
	out := make([]ops.PhoneTerritory, 0, len(doc.Territories))
	for _, x := range doc.Territories {
		t, err := phoneTerritory(x)
		if err != nil {
			id, _ := x.Attrs.get("id")
			return nil, fmt.Errorf("territory %s: %w", id, err)
		}
		out = append(out, t)
	}
	return out, nil
}

func phoneTerritory(x xmlTerritory) (ops.PhoneTerritory, error) {
	var t ops.PhoneTerritory
	t.Region, _ = x.Attrs.get("id")
	code, _ := x.Attrs.get("countryCode")
	var err error
	if t.CallingCode, err = strconv.Atoi(code); err != nil {
		return t, fmt.Errorf("countryCode %q", code)
	}
	_, t.Main = x.Attrs.get("mainCountryForCode")
	t.LeadingDigits, _ = x.Attrs.get("leadingDigits")
	t.InternationalPrefix, _ = x.Attrs.get("internationalPrefix")
	t.PreferredExtnPrefix, _ = x.Attrs.get("preferredExtnPrefix")
	nationalPrefix, _ := x.Attrs.get("nationalPrefix")
	if npp, ok := x.Attrs.get("nationalPrefixForParsing"); ok {
		t.NationalPrefixForParsing = compactRE(npp)
		t.NationalPrefixTransformRule, _ = x.Attrs.get("nationalPrefixTransformRule")
	}
	if t.NationalPrefixForParsing == "" {
		t.NationalPrefixForParsing = nationalPrefix
	}
	npRule := func(attrs xmlAttrs) string {
		r, _ := attrs.get("nationalPrefixFormattingRule")
		return strings.Replace(strings.Replace(r, "$NP", nationalPrefix, 1), "$FG", "$1", 1)
	}
	territoryRule := npRule(x.Attrs)
	explicitIntl := false
	for _, f := range x.Formats {
		pattern, _ := f.Attrs.get("pattern")
		if len(f.Format) != 1 || len(f.IntlFormat) > 1 {
			return t, fmt.Errorf("number format %s: %d formats and %d international formats", pattern, len(f.Format), len(f.IntlFormat))
		}
		nf := ops.PhoneFormat{Pattern: pattern, Format: f.Format[0], NationalPrefixRule: territoryRule}
		if _, ok := f.Attrs.get("nationalPrefixFormattingRule"); ok {
			nf.NationalPrefixRule = npRule(f.Attrs)
		}
		if n := len(f.LeadingDigits); n > 0 {
			nf.LeadingDigits = compactRE(f.LeadingDigits[n-1])
		}
		t.Formats = append(t.Formats, nf)
		switch {
		case len(f.IntlFormat) == 0:
			t.IntlFormats = append(t.IntlFormats, ops.PhoneFormat{Pattern: nf.Pattern, Format: nf.Format, LeadingDigits: nf.LeadingDigits})
		case f.IntlFormat[0] == "NA":
			explicitIntl = true
		default:
			explicitIntl = true
			t.IntlFormats = append(t.IntlFormats, ops.PhoneFormat{Pattern: nf.Pattern, Format: f.IntlFormat[0], LeadingDigits: nf.LeadingDigits})
		}
	}
	if !explicitIntl {
		t.IntlFormats = nil
	}
	if x.General == nil {
		return t, errors.New("no generalDesc")
	}
	if len(x.General.PossibleLengths) > 0 {
		return t, errors.New("possible lengths in generalDesc")
	}
	types := []*xmlDesc{x.FixedLine, x.Mobile, x.TollFree, x.PremiumRate, x.SharedCost, x.Voip, x.PersonalNumber, x.Pager, x.Uan, x.Voicemail}
	var all, allLocal []int
	for _, d := range types {
		if d == nil {
			continue
		}
		l, local, err := possibleLengths(d)
		if err != nil {
			return t, err
		}
		all, allLocal = union(all, l), union(allLocal, local)
	}
	if len(all) == 0 {
		return t, errors.New("no possible lengths in any number type")
	}
	t.General = ops.PhoneDesc{Pattern: compactRE(x.General.Pattern), Lengths: all, LocalOnly: without(allLocal, all)}
	descs := []*ops.PhoneDesc{
		&t.Types.FixedLine, &t.Types.Mobile, &t.Types.TollFree, &t.Types.PremiumRate, &t.Types.SharedCost,
		&t.Types.Voip, &t.Types.PersonalNumber, &t.Types.Pager, &t.Types.Uan, &t.Types.Voicemail,
	}
	for i, d := range types {
		if d == nil {
			*descs[i] = ops.PhoneDesc{Lengths: []int{-1}}
			continue
		}
		l, local, _ := possibleLengths(d)
		desc := ops.PhoneDesc{Pattern: compactRE(d.Pattern), LocalOnly: without(local, l)}
		if !slices.Equal(l, all) {
			desc.Lengths = l
		}
		*descs[i] = desc
	}
	t.SameMobileAndFixedLine = t.Types.Mobile.Pattern == t.Types.FixedLine.Pattern
	return t, nil
}

func possibleLengths(d *xmlDesc) ([]int, []int, error) {
	var national, local []int
	for _, p := range d.PossibleLengths {
		n, err := lengthSet(p.National)
		if err != nil {
			return nil, nil, err
		}
		national = union(national, n)
		if p.LocalOnly != "" {
			l, err := lengthSet(p.LocalOnly)
			if err != nil {
				return nil, nil, err
			}
			local = union(local, l)
		}
	}
	return national, local, nil
}

// lengthSet reads the possibleLengths notation of libphonenumber v9.0.45: "4,[6-8],10".
func lengthSet(s string) ([]int, error) {
	var out []int
	for part := range strings.SplitSeq(s, ",") {
		lo, hi := part, part
		if inner, ok := strings.CutPrefix(part, "["); ok {
			var found bool
			if lo, hi, found = strings.Cut(strings.TrimSuffix(inner, "]"), "-"); !found {
				return nil, fmt.Errorf("possible lengths %q", s)
			}
		}
		a, err1 := strconv.Atoi(lo)
		b, err2 := strconv.Atoi(hi)
		if err1 != nil || err2 != nil || a > b {
			return nil, fmt.Errorf("possible lengths %q", s)
		}
		for n := a; n <= b; n++ {
			out = append(out, n)
		}
	}
	return union(nil, out), nil
}

func union(a, b []int) []int {
	out := slices.Concat(a, b)
	slices.Sort(out)
	return slices.Compact(out)
}

func without(a, b []int) []int {
	var out []int
	for _, x := range a {
		if !slices.Contains(b, x) {
			out = append(out, x)
		}
	}
	return out
}
