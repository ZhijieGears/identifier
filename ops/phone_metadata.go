package ops

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"sync"
)

// PhoneTerritory is one territory of libphonenumber v9.0.45's PhoneNumberMetadata.xml, as its BuildMetadataFromXml leaves
// it: patterns without whitespace, $NP and $FG substituted in the formatting rules, the international formats only
// when one of the formats defines its own, and a type's possible lengths empty when they are the general ones.
type PhoneTerritory struct {
	Region                      string        `json:"region"`
	CallingCode                 int           `json:"calling_code"`
	Main                        bool          `json:"main,omitempty"`
	LeadingDigits               string        `json:"leading_digits,omitempty"`
	InternationalPrefix         string        `json:"international_prefix,omitempty"`
	NationalPrefixForParsing    string        `json:"national_prefix_for_parsing,omitempty"`
	NationalPrefixTransformRule string        `json:"national_prefix_transform_rule,omitempty"`
	PreferredExtnPrefix         string        `json:"preferred_extn_prefix,omitempty"`
	SameMobileAndFixedLine      bool          `json:"same_mobile_and_fixed_line,omitempty"`
	General                     PhoneDesc     `json:"general"`
	Types                       PhoneTypeDesc `json:"types"`
	Formats                     []PhoneFormat `json:"formats,omitempty"`
	IntlFormats                 []PhoneFormat `json:"intl_formats,omitempty"`
}

// PhoneTypeDesc: a type the territory does not have has the possible length -1, as in libphonenumber v9.0.45.
type PhoneTypeDesc struct {
	FixedLine      PhoneDesc `json:"fixed_line"`
	Mobile         PhoneDesc `json:"mobile"`
	TollFree       PhoneDesc `json:"toll_free"`
	PremiumRate    PhoneDesc `json:"premium_rate"`
	SharedCost     PhoneDesc `json:"shared_cost"`
	Voip           PhoneDesc `json:"voip"`
	PersonalNumber PhoneDesc `json:"personal_number"`
	Pager          PhoneDesc `json:"pager"`
	Uan            PhoneDesc `json:"uan"`
	Voicemail      PhoneDesc `json:"voicemail"`
}

type PhoneDesc struct {
	Pattern   string `json:"pattern,omitempty"`
	Lengths   []int  `json:"lengths,omitempty"`
	LocalOnly []int  `json:"local_only,omitempty"`
	full      *regexp.Regexp
}

// PhoneFormat keeps only the last leading-digits pattern: libphonenumber v9.0.45 chooses a format by that one
// (PhoneNumberUtil.chooseFormattingPatternForNumber).
type PhoneFormat struct {
	Pattern            string `json:"pattern"`
	Format             string `json:"format"`
	LeadingDigits      string `json:"leading_digits,omitempty"`
	NationalPrefixRule string `json:"national_prefix_rule,omitempty"`
	full, find         *regexp.Regexp
	leading            *regexp.Regexp
	template           string
	nationalTemplate   string
}

type phoneRegexps struct {
	leading, idd, nationalPrefix *regexp.Regexp
	transform                    string
}

type phoneTerritory struct {
	PhoneTerritory
	phoneRegexps
}

type Phones struct {
	Release  string
	byRegion map[string]*lazyTerritory
	byCode   map[int][]*lazyTerritory
}

type lazyTerritory struct {
	region string
	get    func() (*phoneTerritory, error)
}

type PhoneEntry struct {
	Region      string
	CallingCode int
	Main        bool
	Metadata    func() string
}

// NewPhones takes the entries in the order of PhoneNumberMetadata.xml: as in libphonenumber v9.0.45, the regions of a calling code are tried in
// that order after the main one (BuildMetadataFromXml.buildCountryCodeToRegionCodeMap).
func NewPhones(release string, entries []PhoneEntry) *Phones {
	p := &Phones{Release: release, byRegion: map[string]*lazyTerritory{}, byCode: map[int][]*lazyTerritory{}}
	for _, e := range entries {
		l := &lazyTerritory{region: e.Region, get: sync.OnceValues(func() (*phoneTerritory, error) {
			return decodeTerritory(e.Metadata())
		})}
		if e.Region != phoneNonGeoRegion {
			p.byRegion[e.Region] = l
		}
		if e.Main {
			p.byCode[e.CallingCode] = append([]*lazyTerritory{l}, p.byCode[e.CallingCode]...)
		} else {
			p.byCode[e.CallingCode] = append(p.byCode[e.CallingCode], l)
		}
	}
	return p
}

func decodeTerritory(s string) (*phoneTerritory, error) {
	t := &phoneTerritory{}
	if err := json.Unmarshal([]byte(s), &t.PhoneTerritory); err != nil {
		return nil, fmt.Errorf("%w: %w", errPhoneBrokenRecord, err)
	}
	var err error
	compile := func(pattern, wrap string) *regexp.Regexp {
		if pattern == "" || err != nil {
			return nil
		}
		var re *regexp.Regexp
		re, err = regexp.Compile(fmt.Sprintf(wrap, pattern))
		return re
	}
	// Java's Matcher.matches() needs the whole input, lookingAt() a prefix (https://docs.oracle.com/en/java/javase/21/docs/api/java.base/java/util/regex/Matcher.html).
	const whole, prefix, anywhere = `^(?:%s)$`, `^(?:%s)`, `%s`
	t.leading = compile(t.LeadingDigits, prefix)
	t.idd = compile(t.InternationalPrefix, prefix)
	t.nationalPrefix = compile(t.NationalPrefixForParsing, prefix)
	t.transform = goTemplate(t.NationalPrefixTransformRule)
	t.General.full = compile(t.General.Pattern, whole)
	for _, d := range t.descs() {
		d.full = compile(d.Pattern, whole)
	}
	for _, fs := range [][]PhoneFormat{t.Formats, t.IntlFormats} {
		for i := range fs {
			f := &fs[i]
			f.full = compile(f.Pattern, whole)
			f.find = compile(f.Pattern, anywhere)
			f.leading = compile(f.LeadingDigits, prefix)
			f.template = goTemplate(f.Format)
			if f.NationalPrefixRule != "" {
				f.nationalTemplate = goTemplate(withNationalPrefix(f.Format, f.NationalPrefixRule))
			}
		}
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %w", errPhoneBrokenRecord, t.Region, err)
	}
	return t, nil
}

func (t *phoneTerritory) descs() []*PhoneDesc {
	d := &t.Types
	return []*PhoneDesc{
		&d.FixedLine, &d.Mobile, &d.TollFree, &d.PremiumRate, &d.SharedCost, &d.Voip, &d.PersonalNumber, &d.Pager,
		&d.Uan, &d.Voicemail,
	}
}

var javaGroup = regexp.MustCompile(`\$(\d)`)

// goTemplate writes Java's $1 as ${1}: Go would read $1x as a group named 1x (https://pkg.go.dev/regexp#Regexp.Expand).
func goTemplate(s string) string { return javaGroup.ReplaceAllString(s, "$${$1}") }

// withNationalPrefix replaces the first group reference of a format with the national prefix formatting rule, whose
// $1 stands for that reference (libphonenumber v9.0.45 PhoneNumberUtil.formatNsnUsingPattern).
func withNationalPrefix(format, rule string) string {
	loc := javaGroup.FindStringIndex(format)
	if loc == nil {
		return format
	}
	return format[:loc[0]] + strings.ReplaceAll(rule, "$1", format[loc[0]:loc[1]]) + format[loc[1]:]
}
