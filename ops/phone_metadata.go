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
	Release string
	src     PhoneSource
	mu      sync.RWMutex
	rows    map[int]*lazyTerritory
	codes   map[int][]*lazyTerritory
}

type lazyTerritory struct {
	region string
	get    func() (*phoneTerritory, error)
}

// PhoneSource finds the territories' rows in the phonemeta package, which stays where it is mapped. Code gives the
// rows of a calling code in the order libphonenumber v9.0.45 tries them: the main region first, then the order of
// PhoneNumberMetadata.xml (BuildMetadataFromXml.buildCountryCodeToRegionCodeMap).
type PhoneSource interface {
	Region(code string) (row int, ok bool)
	Code(cc int) []int
	RegionOf(row int) string
	Metadata(row int) string
}

// NewPhones builds nothing from the package: a territory is decoded when a number first needs it and kept for the
// next ones (launchpad docs/platform/gears.md section 3.3).
func NewPhones(release string, src PhoneSource) *Phones {
	syntax()
	return &Phones{Release: release, src: src, rows: map[int]*lazyTerritory{}, codes: map[int][]*lazyTerritory{}}
}

func (p *Phones) territory(row int) *lazyTerritory {
	p.mu.RLock()
	l, ok := p.rows[row]
	p.mu.RUnlock()
	if ok {
		return l
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.territoryLocked(row)
}

func (p *Phones) territoryLocked(row int) *lazyTerritory {
	if l, ok := p.rows[row]; ok {
		return l
	}
	l := &lazyTerritory{region: p.src.RegionOf(row), get: sync.OnceValues(func() (*phoneTerritory, error) {
		return decodeTerritory(p.src.Metadata(row))
	})}
	p.rows[row] = l
	return l
}

func (p *Phones) code(cc int) []*lazyTerritory {
	p.mu.RLock()
	list, ok := p.codes[cc]
	p.mu.RUnlock()
	if ok {
		return list
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if list, ok := p.codes[cc]; ok {
		return list
	}
	for _, row := range p.src.Code(cc) {
		list = append(list, p.territoryLocked(row))
	}
	p.codes[cc] = list
	return list
}

func decodeTerritory(s string) (*phoneTerritory, error) {
	t := &phoneTerritory{}
	if err := json.Unmarshal([]byte(s), &t.PhoneTerritory); err != nil {
		return nil, fmt.Errorf("%w: %w", errPhoneBrokenRecord, err)
	}
	if len(t.General.Lengths) == 0 {
		return nil, fmt.Errorf("%w: %s: no possible lengths", errPhoneBrokenRecord, t.Region)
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

// javaGroup finds the first group reference ($0 to $9, java.util.regex.Matcher.appendReplacement in Java 21) at or
// after i, -1 if none.
func javaGroup(s string, i int) int {
	for ; i+1 < len(s); i++ {
		if s[i] == '$' && s[i+1] >= '0' && s[i+1] <= '9' {
			return i
		}
	}
	return -1
}

// goTemplate writes Java's $1 as ${1}: Go would read $1x as a group named 1x (https://pkg.go.dev/regexp#Regexp.Expand).
func goTemplate(s string) string {
	var b strings.Builder
	last := 0
	for i := javaGroup(s, 0); i >= 0; i = javaGroup(s, i+2) {
		b.WriteString(s[last:i])
		b.WriteString("${")
		b.WriteByte(s[i+1])
		b.WriteByte('}')
		last = i + 2
	}
	if last == 0 {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

// withNationalPrefix replaces the first group reference of a format with the national prefix formatting rule, whose
// $1 stands for that reference (libphonenumber v9.0.45 PhoneNumberUtil.formatNsnUsingPattern).
func withNationalPrefix(format, rule string) string {
	i := javaGroup(format, 0)
	if i < 0 {
		return format
	}
	return format[:i] + strings.ReplaceAll(rule, "$1", format[i:i+2]) + format[i+2:]
}
