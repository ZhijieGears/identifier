package ops

import (
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"github.com/ZhijieGears/identifier/v3/gen"
)

// The parsing, validation and formatting below follow libphonenumber v9.0.45's PhoneNumberUtil
// (https://github.com/google/libphonenumber/blob/v9.0.45/java/libphonenumber/src/com/google/i18n/phonenumbers/PhoneNumberUtil.java);
// names in comments are its methods and constants.

const (
	PhoneNonGeoRegion = "001"
	phoneMinNSN       = 2
	phoneMaxNSN       = 17
	phoneMaxInput     = 250
)

var PhoneTypes = []string{
	"fixed_line", "mobile", "fixed_line_or_mobile", "toll_free", "premium_rate", "shared_cost", "voip",
	"personal_number", "pager", "uan", "voicemail",
}

type phoneType int

const (
	phoneUnknown phoneType = iota
	phoneFixedLine
	phoneMobile
	phoneFixedLineOrMobile
	phoneTollFree
	phonePremiumRate
	phoneSharedCost
	phoneVoip
	phonePersonalNumber
	phonePager
	phoneUan
	phoneVoicemail
)

func (t phoneType) String() string { return PhoneTypes[t-1] }

// libphonenumber v9.0.45 patterns rewritten for RE2 (https://github.com/google/re2/wiki/Syntax): the possessive [+＋]*+ of VALID_PHONE_NUMBER as a plain *, and the class
// intersection of UNWANTED_END_CHARS as one negated class.
const (
	phonePunctuation = `\-x\x{2010}-\x{2015}\x{2212}\x{30FC}\x{FF0D}-\x{FF0F} \x{00A0}\x{00AD}\x{200B}\x{2060}\x{3000}()\x{FF08}\x{FF09}\x{FF3B}\x{FF3D}.\[\]/~\x{2053}\x{223C}\x{FF5E}`
	phonePlus        = `+\x{FF0B}`
	phoneAlpha       = `A-Za-z`
)

func extnDigits(n int) string { return `(\p{Nd}{1,` + strconv.Itoa(n) + `})` }

// libphonenumber v9.0.45 createExtnPattern(true).
func phoneExtnForParsing() string {
	sep := `[ \x{00A0}\t,]*`
	after := `[:\.\x{FF0E}]?[ \x{00A0}\t,-]*`
	explicit := `(?:e?xt(?:ensi(?:o\x{0301}?|\x{00F3}))?n?|\x{FF45}?\x{FF58}\x{FF54}\x{FF4E}?|\x{0434}\x{043E}\x{0431}|anexo)`
	ambiguous := `(?:[x\x{FF58}#\x{FF03}~\x{FF5E}]|int|\x{FF49}\x{FF4E}\x{FF54})`
	sepNoComma := `[ \x{00A0}\t]*`
	return strings.Join([]string{
		`;ext=` + extnDigits(20),
		sep + explicit + after + extnDigits(20) + `#?`,
		sep + ambiguous + after + extnDigits(9) + `#?`,
		`[- ]+` + extnDigits(6) + `#`,
		sepNoComma + `(?:,{2}|;)` + after + extnDigits(15) + `#?`,
		sepNoComma + `(?:,)+` + after + extnDigits(9) + `#?`,
	}, "|")
}

// phoneSyntax holds the number-independent patterns of libphonenumber v9.0.45 PhoneNumberUtil. They compile
// once, when the phonemeta unit loads (NewPhones), not at package initialization: compiled at init they took
// about 290 KiB (GODEBUG=inittrace=1, Go 1.27.4; launchpad docs/platform/performance.md section 2).
type phoneSyntax struct {
	validStart, unwantedEnd, secondNumber, plusChars, separators, leadSeparator *regexp.Regexp
	threeAlpha, extn, viable, contextGlobal, contextDomain                      *regexp.Regexp
}

var (
	phoneSyntaxOnce sync.Once
	phoneSyntaxOf   *phoneSyntax
)

func syntax() *phoneSyntax {
	phoneSyntaxOnce.Do(func() {
		extn := phoneExtnForParsing()
		phoneSyntaxOf = &phoneSyntax{
			validStart:    regexp.MustCompile(`[` + phonePlus + `\p{Nd}]`),
			unwantedEnd:   regexp.MustCompile(`[^\p{N}\p{L}#]+$`),
			secondNumber:  regexp.MustCompile(`[\\/] *x`),
			plusChars:     regexp.MustCompile(`^[` + phonePlus + `]+`),
			separators:    regexp.MustCompile(`[` + phonePunctuation + `]+`),
			leadSeparator: regexp.MustCompile(`^[` + phonePunctuation + `]+`),
			threeAlpha:    regexp.MustCompile(`^(?:.*?[A-Za-z]){3}.*$`),
			extn:          regexp.MustCompile(`(?i)(?:` + extn + `)$`),
			viable: regexp.MustCompile(`(?i)^(?:\p{Nd}{2}|[` + phonePlus + `]*(?:[` + phonePunctuation + `*]*\p{Nd}){3,}[` +
				phonePunctuation + `*` + phoneAlpha + `\p{Nd}]*(?:` + extn + `)?)$`),
			contextGlobal: regexp.MustCompile(`^\+(\p{Nd}|[\-\.\(\)]?)*\p{Nd}(\p{Nd}|[\-\.\(\)]?)*$`),
			contextDomain: regexp.MustCompile(`^([` + phoneAlpha + `\p{Nd}]+(\-+[` + phoneAlpha + `\p{Nd}]+)*\.)*[` + phoneAlpha +
				`][` + phoneAlpha + `\p{Nd}]*(\-+[` + phoneAlpha + `\p{Nd}]+)*\.?$`),
		}
	})
	return phoneSyntaxOf
}

var (
	errPhoneNotANumber   = errors.New("not a number")
	errPhoneCountryCode  = errors.New("invalid country code")
	errPhoneTooShortIDD  = errors.New("too short after IDD")
	errPhoneTooShortNSN  = errors.New("too short")
	errPhoneTooLong      = errors.New("too long")
	errPhoneBrokenRecord = errors.New("phone data package is corrupt")
)

type phoneNumber struct {
	cc  int
	nsn string
	ext string
}

type lengthResult int

const (
	isPossible lengthResult = iota
	isPossibleLocalOnly
	tooShort
	tooLong
	invalidLength
)

func Phone(p *Phones, defaultRegion, value string) (gen.PhoneResult, error) {
	r := gen.PhoneResult{Value: value, Problems: []gen.ValueProblem{}}
	if strings.TrimSpace(value) == "" {
		r.Problems = []gen.ValueProblem{ProblemEmpty}
		return r, nil
	}
	n, err := p.parse(value, defaultRegion)
	switch {
	case errors.Is(err, errPhoneBrokenRecord):
		return r, err
	case errors.Is(err, errPhoneNotANumber):
		r.Problems = []gen.ValueProblem{ProblemFormat}
		return r, nil
	case errors.Is(err, errPhoneCountryCode):
		r.Problems = []gen.ValueProblem{ProblemCountry}
		return r, nil
	case err != nil:
		r.Problems = []gen.ValueProblem{ProblemLength}
		return r, nil
	}
	region, meta, err := p.regionOf(n)
	if err != nil {
		return r, err
	}
	typ := phoneUnknown
	if meta != nil {
		typ = numberType(n.nsn, meta)
	}
	formatting, err := p.code(n.cc)[0].get()
	if err != nil {
		return r, err
	}
	if typ == phoneUnknown {
		if testNumberLength(n.nsn, formatting) == isPossible {
			r.Problems = []gen.ValueProblem{ProblemNumberingPlan}
		} else {
			r.Problems = []gen.ValueProblem{ProblemLength}
		}
		return r, nil
	}
	r.Valid = true
	r.Normalized = gen.NewOptString(format(n, formatting, formatE164))
	r.International = gen.NewOptString(format(n, formatting, formatInternational))
	r.National = gen.NewOptString(format(n, formatting, formatNational))
	r.Rfc3966 = gen.NewOptString(format(n, formatting, formatRFC3966))
	r.CountryCallingCode = gen.NewOptInt(n.cc)
	r.NationalNumber = gen.NewOptString(n.nsn)
	if n.ext != "" {
		r.Extension = gen.NewOptString(n.ext)
	}
	if region != PhoneNonGeoRegion {
		r.Country = gen.NewOptString(region)
	}
	r.Type = gen.NewOptString(typ.String())
	return r, nil
}

func (p *Phones) region(code string) (*phoneTerritory, error) {
	row, ok := p.src.Region(code)
	if !ok {
		return nil, nil
	}
	return p.territory(row).get()
}

// libphonenumber v9.0.45 parseHelper with checkRegion and without keeping the raw input.
func (p *Phones) parse(value, defaultRegion string) (phoneNumber, error) {
	if len(value) > phoneMaxInput {
		return phoneNumber{}, errPhoneTooLong
	}
	national, err := nationalNumberForParsing(value)
	if err != nil {
		return phoneNumber{}, err
	}
	if !viable(national) {
		return phoneNumber{}, errPhoneNotANumber
	}
	meta, err := p.region(defaultRegion)
	if err != nil {
		return phoneNumber{}, err
	}
	if meta == nil && !syntax().plusChars.MatchString(national) {
		return phoneNumber{}, errPhoneCountryCode
	}
	var n phoneNumber
	national, n.ext = stripExtension(national)
	cc, normalized, err := p.extractCountryCode(national, meta)
	if errors.Is(err, errPhoneCountryCode) {
		if loc := syntax().plusChars.FindStringIndex(national); loc != nil {
			cc, normalized, err = p.extractCountryCode(national[loc[1]:], meta)
			if err == nil && cc == 0 {
				err = errPhoneCountryCode
			}
		}
	}
	if err != nil {
		return phoneNumber{}, err
	}
	if cc != 0 {
		main := p.code(cc)[0]
		if main.region != defaultRegion {
			if meta, err = main.get(); err != nil {
				return phoneNumber{}, err
			}
		}
	} else {
		normalized = normalizePhone(national)
		cc = meta.CallingCode
	}
	// equivalent mutant: CONDITIONALS_BOUNDARY: no plan of the archived PhoneNumberMetadata.xml has a possible length of 2 (data TestEquivalentMutantPremises), so a national number of 2 digits reports length whether it stops here or at the length check.
	if len(normalized) < phoneMinNSN {
		return phoneNumber{}, errPhoneTooShortNSN
	}
	if meta != nil {
		if stripped, ok := stripNationalPrefix(normalized, meta); ok {
			if l := testNumberLength(stripped, meta); l == isPossible || l == tooLong {
				normalized = stripped
			}
		}
	}
	switch {
	// equivalent mutant: CONDITIONALS_BOUNDARY: no plan of the archived PhoneNumberMetadata.xml has a possible length of 2 (data TestEquivalentMutantPremises), so a national number of 2 digits reports length whether it stops here or at the length check.
	case len(normalized) < phoneMinNSN:
		return phoneNumber{}, errPhoneTooShortNSN
	case len(normalized) > phoneMaxNSN:
		return phoneNumber{}, errPhoneTooLong
	}
	n.cc, n.nsn = cc, normalized
	return n, nil
}

// libphonenumber v9.0.45 buildNationalNumberForParsing.
func nationalNumberForParsing(s string) (string, error) {
	var national string
	if i := strings.Index(s, ";phone-context="); i >= 0 {
		context := s[i+len(";phone-context="):]
		// equivalent mutant: CONDITIONALS_BOUNDARY: at j == 0 the mutant keeps the context ";…", which neither context pattern of RFC 3966 section 3 allows, so it is not a number either way.
		if j := strings.IndexByte(context, ';'); j >= 0 {
			context = context[:j]
		}
		if context == "" || !syntax().contextGlobal.MatchString(context) && !syntax().contextDomain.MatchString(context) {
			return "", errPhoneNotANumber
		}
		if context[0] == '+' {
			national = context
		}
		start := 0
		if k := strings.Index(s, "tel:"); k >= 0 {
			start = k + len("tel:")
		}
		if start > i {
			return "", errPhoneNotANumber
		}
		national += s[start:i]
	} else {
		national = extractPossibleNumber(s)
	}
	// equivalent mutant: CONDITIONALS_BOUNDARY: at k == 0 the number is ";isub=…" or, cut, empty: neither is viable (VALID_PHONE_NUMBER of libphonenumber v9.0.45 has no ;), so it is not a number either way.
	if k := strings.Index(national, ";isub="); k > 0 {
		national = national[:k]
	}
	return national, nil
}

func extractPossibleNumber(s string) string {
	loc := syntax().validStart.FindStringIndex(s)
	if loc == nil {
		return ""
	}
	s = s[loc[0]:]
	if loc := syntax().unwantedEnd.FindStringIndex(s); loc != nil {
		s = s[:loc[0]]
	}
	if loc := syntax().secondNumber.FindStringIndex(s); loc != nil {
		s = s[:loc[0]]
	}
	return s
}

func viable(s string) bool {
	return len(s) >= phoneMinNSN && syntax().viable.MatchString(s)
}

// libphonenumber v9.0.45 maybeStripExtension: the first group that matched is the extension.
func stripExtension(s string) (string, string) {
	m := syntax().extn.FindStringSubmatchIndex(s)
	if m == nil || !viable(s[:m[0]]) {
		return s, ""
	}
	// equivalent mutant: CONDITIONALS_BOUNDARY: every alternative of libphonenumber v9.0.45's extension pattern captures its digits, so a match sets a group and the loop returns before g reaches len(m).
	for g := 2; g < len(m); g += 2 {
		// equivalent mutant: CONDITIONALS_BOUNDARY: a group cannot start at 0, since the extension follows a viable number of at least 2 characters (MIN_LENGTH_FOR_NSN of libphonenumber v9.0.45).
		if m[g] >= 0 {
			return s[:m[0]], s[m[g]:m[g+1]]
		}
	}
	return s, ""
}

// digitValue gives the value of a decimal digit of any script as an ASCII digit: Unicode encodes the digits of a
// script as a run of ten from zero (Unicode 16.0 section 4.6), and the runs that touch each other are whole runs.
func digitValue(r rune) (byte, bool) {
	if !unicode.Is(unicode.Nd, r) {
		return 0, false
	}
	zero := r
	for unicode.Is(unicode.Nd, zero-1) {
		zero--
	}
	return "0123456789"[(r-zero)%10], true
}

var phoneAlphaKeys = [26]byte{
	'2', '2', '2', '3', '3', '3', '4', '4', '4', '5', '5', '5', '6', '6', '6', '7', '7', '7', '7', '8', '8', '8', '9', '9',
	'9', '9',
}

// libphonenumber v9.0.45 normalize: with three letters or more, letters become their keypad digits and only ASCII digits are kept;
// otherwise digits of any script are kept as ASCII digits.
func normalizePhone(s string) string {
	var b strings.Builder
	if syntax().threeAlpha.MatchString(s) {
		for _, r := range s {
			switch u := unicode.ToUpper(r); {
			case u >= '0' && u <= '9':
				b.WriteRune(u)
			case u >= 'A' && u <= 'Z':
				b.WriteByte(phoneAlphaKeys[u-'A'])
			}
		}
		return b.String()
	}
	for _, r := range s {
		if d, ok := digitValue(r); ok {
			b.WriteByte(d)
		}
	}
	return b.String()
}

// libphonenumber v9.0.45 maybeExtractCountryCode: the calling code and the national number after it, or 0 when the number carries none.
func (p *Phones) extractCountryCode(s string, meta *phoneTerritory) (int, string, error) {
	if s == "" {
		return 0, "", nil
	}
	full, withPrefix := "", false
	if loc := syntax().plusChars.FindStringIndex(s); loc != nil {
		full, withPrefix = normalizePhone(s[loc[1]:]), true
	} else {
		full = normalizePhone(s)
		if meta != nil && meta.idd != nil {
			full, withPrefix = stripIDD(meta.idd, full)
		}
	}
	if withPrefix {
		if len(full) <= phoneMinNSN {
			return 0, "", errPhoneTooShortIDD
		}
		if full[0] != '0' {
			// equivalent mutant: INVERT_LOGICAL: country calling codes have at most three digits (ITU-T E.164 section 6.2.1), so longer prefixes find no code; len(full) is at least 3 here, so i <= 3 already keeps i within it.
			for i := 1; i <= 3 && i <= len(full); i++ {
				cc, _ := strconv.Atoi(full[:i])
				if len(p.code(cc)) > 0 {
					return cc, full[i:], nil
				}
			}
		}
		return 0, "", errPhoneCountryCode
	}
	if meta != nil {
		code := strconv.Itoa(meta.CallingCode)
		if rest, ok := strings.CutPrefix(full, code); ok {
			potential := rest
			if stripped, ok := stripNationalPrefix(rest, meta); ok {
				potential = stripped
			}
			if !matchPattern(full, &meta.General) && matchPattern(potential, &meta.General) ||
				testNumberLength(full, meta) == tooLong {
				return meta.CallingCode, potential, nil
			}
		}
	}
	return 0, "", nil
}

// libphonenumber v9.0.45 parsePrefixAsIdd: an international prefix followed by 0 is not one, since no calling code starts with 0.
func stripIDD(idd *regexp.Regexp, s string) (string, bool) {
	loc := idd.FindStringIndex(s)
	if loc == nil {
		return s, false
	}
	if rest := s[loc[1]:]; rest != "" && rest[0] == '0' {
		return s, false
	}
	return s[loc[1]:], true
}

// libphonenumber v9.0.45 maybeStripNationalPrefixAndCarrierCode, without the carrier code.
func stripNationalPrefix(s string, meta *phoneTerritory) (string, bool) {
	if s == "" || meta.nationalPrefix == nil {
		return s, false
	}
	m := meta.nationalPrefix.FindStringSubmatchIndex(s)
	if m == nil {
		return s, false
	}
	viableOriginal := matchPattern(s, &meta.General)
	groups := meta.nationalPrefix.NumSubexp()
	// equivalent mutant: CONDITIONALS_BOUNDARY, ARITHMETIC_BASE: with groups == 0, m[0] is the start of the match and never negative, so groups >= 0 decides the same; 2/groups is 2*groups for one group, and for more the mutant reads m[1] or m[0], the bounds of the whole match, never negative, so it transforms where the last group did not take part, which gives the plain strip when the rule is that group (true of every such plan in the archived PhoneNumberMetadata.xml, data TestEquivalentMutantPremises).
	if meta.transform == "" || groups > 0 && m[2*groups] < 0 {
		if viableOriginal && !matchPattern(s[m[1]:], &meta.General) {
			return s, false
		}
		return s[m[1]:], true
	}
	transformed := string(meta.nationalPrefix.ExpandString(nil, meta.transform, s, m)) + s[m[1]:]
	if viableOriginal && !matchPattern(transformed, &meta.General) {
		return s, false
	}
	return transformed, true
}

// libphonenumber v9.0.45 RegexBasedMatcher.matchNationalNumber: the pattern alone, no lengths.
func matchPattern(s string, d *PhoneDesc) bool { return d.full != nil && d.full.MatchString(s) }

// libphonenumber v9.0.45 isNumberMatchingDesc.
func matchDesc(s string, d *PhoneDesc) bool {
	if len(d.Lengths) > 0 && !slices.Contains(d.Lengths, len(s)) {
		return false
	}
	return matchPattern(s, d)
}

// libphonenumber v9.0.45 testNumberLength for the unknown type: the general lengths, never empty (decodeTerritory).
func testNumberLength(s string, meta *phoneTerritory) lengthResult {
	lengths := meta.General.Lengths
	n := len(s)
	switch {
	case slices.Contains(meta.General.LocalOnly, n):
		return isPossibleLocalOnly
	case lengths[0] == n:
		return isPossible
	// equivalent mutant: CONDITIONALS_BOUNDARY: lengths[0] == n returned isPossible in the case above.
	case lengths[0] > n:
		return tooShort
	case lengths[len(lengths)-1] < n:
		return tooLong
	case slices.Contains(lengths[1:], n):
		return isPossible
	}
	return invalidLength
}

// libphonenumber v9.0.45 getNumberTypeHelper.
func numberType(nsn string, meta *phoneTerritory) phoneType {
	if !matchDesc(nsn, &meta.General) {
		return phoneUnknown
	}
	d := &meta.Types
	for _, t := range []struct {
		desc *PhoneDesc
		typ  phoneType
	}{
		{&d.PremiumRate, phonePremiumRate},
		{&d.TollFree, phoneTollFree},
		{&d.SharedCost, phoneSharedCost},
		{&d.Voip, phoneVoip},
		{&d.PersonalNumber, phonePersonalNumber},
		{&d.Pager, phonePager},
		{&d.Uan, phoneUan},
		{&d.Voicemail, phoneVoicemail},
	} {
		if matchDesc(nsn, t.desc) {
			return t.typ
		}
	}
	if matchDesc(nsn, &d.FixedLine) {
		if meta.SameMobileAndFixedLine || matchDesc(nsn, &d.Mobile) {
			return phoneFixedLineOrMobile
		}
		return phoneFixedLine
	}
	if !meta.SameMobileAndFixedLine && matchDesc(nsn, &d.Mobile) {
		return phoneMobile
	}
	return phoneUnknown
}

// libphonenumber v9.0.45 getRegionCodeForNumber with the metadata of that region; "" and nil when no region of the code matches.
func (p *Phones) regionOf(n phoneNumber) (string, *phoneTerritory, error) {
	list := p.code(n.cc)
	if len(list) == 1 {
		t, err := list[0].get()
		return list[0].region, t, err
	}
	for _, l := range list {
		t, err := l.get()
		if err != nil {
			return "", nil, err
		}
		if t.leading != nil {
			if t.leading.MatchString(n.nsn) {
				return l.region, t, nil
			}
		} else if numberType(n.nsn, t) != phoneUnknown {
			return l.region, t, nil
		}
	}
	return "", nil, nil
}

type phoneFormat int

const (
	formatE164 phoneFormat = iota
	formatInternational
	formatNational
	formatRFC3966
)

// libphonenumber v9.0.45 format, with the metadata of the main region of the number's calling code.
func format(n phoneNumber, meta *phoneTerritory, kind phoneFormat) string {
	if kind == formatE164 {
		return "+" + strconv.Itoa(n.cc) + n.nsn
	}
	s := formatNSN(n.nsn, meta, kind)
	if n.ext != "" {
		switch {
		case kind == formatRFC3966:
			s += ";ext=" + n.ext
		case meta.PreferredExtnPrefix != "":
			s += meta.PreferredExtnPrefix + n.ext
		default:
			s += " ext. " + n.ext
		}
	}
	if kind == formatInternational {
		return "+" + strconv.Itoa(n.cc) + " " + s
	}
	if kind == formatRFC3966 {
		return "tel:+" + strconv.Itoa(n.cc) + "-" + s
	}
	return s
}

// libphonenumber v9.0.45 formatNsn and formatNsnUsingPattern, without carrier codes.
func formatNSN(nsn string, meta *phoneTerritory, kind phoneFormat) string {
	formats := meta.IntlFormats
	if len(formats) == 0 || kind == formatNational {
		formats = meta.Formats
	}
	for i := range formats {
		f := &formats[i]
		if f.leading != nil && !f.leading.MatchString(nsn) || !f.full.MatchString(nsn) {
			continue
		}
		template := f.template
		if kind == formatNational && f.nationalTemplate != "" {
			template = f.nationalTemplate
		}
		s := f.find.ReplaceAllString(nsn, template)
		if kind == formatRFC3966 {
			s = syntax().separators.ReplaceAllString(syntax().leadSeparator.ReplaceAllString(s, ""), "-")
		}
		return s
	}
	return nsn
}
