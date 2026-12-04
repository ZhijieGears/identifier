package ops

import (
	"strings"
	"time"

	"golang.org/x/text/language"

	"github.com/ZhijieGears/identifier/gen"
)

// Three-letter codes ICAO 9303-3 section 5 adds to ISO 3166-1 alpha-3, deprecated ISO codes it keeps for
// backward compatibility included.
var icaoCodes = map[string]bool{
	"D": true, "GBD": true, "GBN": true, "GBO": true, "GBP": true, "GBS": true, "RKS": true, "EUE": true,
	"UNO": true, "UNA": true, "UNK": true, "XBA": true, "XIM": true, "XCC": true, "XCE": true, "XCO": true,
	"XEC": true, "XPO": true, "XES": true, "XMP": true, "XOM": true, "XDC": true, "XXA": true, "XXB": true,
	"XXC": true, "XXX": true, "ANT": true, "NTZ": true, "UTO": true,
}

func icaoCode(field string) bool {
	c := strings.TrimRight(field, "<")
	if icaoCodes[c] {
		return true
	}
	r, err := language.ParseRegion(c)
	return err == nil && len(c) == 3 && r.ISO3() == c && countryAssigned(r.String())
}

func mrzValue(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'A' && c <= 'Z':
		return int(c-'A') + 10
	}
	return 0
}

// mrzCheck is the ICAO 9303-3 check digit: weights 7, 3, 1 repeated, letters 10 to 35, the filler 0.
func mrzCheck(s string) byte {
	weights := [3]int{7, 3, 1}
	sum := 0
	for i := 0; i < len(s); i++ {
		sum += mrzValue(s[i]) * weights[i%3]
	}
	return byte('0' + sum%10)
}

func mrzCheckOK(data string, digit byte) bool { return mrzCheck(data) == digit }

// mrzLines splits a normalised MRZ into its lines: by line breaks, or by length when concatenated.
func mrzLines(v string) []string {
	if strings.Contains(v, "\n") {
		var lines []string
		for _, l := range strings.Split(v, "\n") {
			if l = strings.TrimSpace(l); l != "" {
				lines = append(lines, l)
			}
		}
		return lines
	}
	for _, layout := range [][2]int{{3, 30}, {2, 36}, {2, 44}} {
		if len(v) == layout[0]*layout[1] {
			lines := make([]string, layout[0])
			for i := range lines {
				lines[i] = v[i*layout[1] : (i+1)*layout[1]]
			}
			return lines
		}
	}
	return []string{v}
}

// mrzDate reads YYMMDD. Unknown parts are fillers: the date is then absent and not a problem.
func mrzDate(s string, today time.Time, birth bool) (gen.OptDate, bool) {
	if strings.Contains(s, "<") {
		return gen.OptDate{}, allDigits(strings.ReplaceAll(s, "<", "0"))
	}
	if !allDigits(s) {
		return gen.OptDate{}, false
	}
	yy := int(s[0]-'0')*10 + int(s[1]-'0')
	mm := int(s[2]-'0')*10 + int(s[3]-'0')
	dd := int(s[4]-'0')*10 + int(s[5]-'0')
	year := 2000 + yy
	if birth && year > today.Year() || !birth && year > today.Year()+50 {
		year -= 100
	}
	d := time.Date(year, time.Month(mm), dd, 0, 0, 0, 0, time.UTC)
	if d.Month() != time.Month(mm) || d.Day() != dd {
		return gen.OptDate{}, false
	}
	if birth && d.After(today) {
		d = d.AddDate(-100, 0, 0)
	}
	return gen.NewOptDate(d), true
}

func mrzText(s string) string { return strings.TrimSpace(strings.ReplaceAll(s, "<", " ")) }

// mrzFields are the positions shared by every layout, taken from the line that holds them.
type mrzFields struct {
	docNum, docCheck, birth, birthCheck, sex, expiry, expiryCheck, nationality, optional string
}

// Mrz parses and checks one machine readable zone (ICAO 9303 parts 3 to 7).
func Mrz(value string, today time.Time) gen.MrzResult {
	r := gen.MrzResult{Value: value}
	v := strings.ToUpper(strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(value), "\r", ""), " ", "<"))
	if v == "" {
		r.Problems = []gen.ValueProblem{ProblemEmpty}
		return r
	}
	lines := mrzLines(v)
	n, width := len(lines), len(lines[0])
	for _, l := range lines {
		if len(l) != width {
			width = 0
		}
	}
	var format gen.MrzResultFormat
	switch {
	case n == 3 && width == 30:
		format = gen.MrzResultFormatTd1
	case n == 2 && width == 36 && lines[0][0] == 'V':
		format = gen.MrzResultFormatMrvB
	case n == 2 && width == 36:
		format = gen.MrzResultFormatTd2
	case n == 2 && width == 44 && lines[0][0] == 'V':
		format = gen.MrzResultFormatMrvA
	case n == 2 && width == 44:
		format = gen.MrzResultFormatTd3
	default:
		r.Problems = []gen.ValueProblem{ProblemLength}
		return r
	}
	for _, l := range lines {
		for i := 0; i < len(l); i++ {
			if !isUpperAlnum(l[i]) && l[i] != '<' {
				r.Problems = []gen.ValueProblem{ProblemCharset}
				return r
			}
		}
	}
	r.Normalized = gen.NewOptString(strings.Join(lines, "\n"))
	r.Format = gen.NewOptMrzResultFormat(format)

	var f mrzFields
	var name, composite string
	var compositeCheck byte
	l1, l2 := lines[0], lines[1]
	if format == gen.MrzResultFormatTd1 {
		f = mrzFields{l1[5:14], l1[14:15], l2[0:6], l2[6:7], l2[7:8], l2[8:14], l2[14:15], l2[15:18], l1[15:30]}
		name = lines[2]
		composite, compositeCheck = l1[5:30]+l2[0:7]+l2[8:15]+l2[18:29], l2[29]
		r.OptionalData2 = optText(l2[18:29])
	} else {
		f = mrzFields{l2[0:9], l2[9:10], l2[13:19], l2[19:20], l2[20:21], l2[21:27], l2[27:28], l2[10:13], ""}
		name = l1[5:]
		switch format {
		case gen.MrzResultFormatTd2:
			f.optional = l2[28:35]
			composite, compositeCheck = l2[0:10]+l2[13:20]+l2[21:35], l2[35]
		case gen.MrzResultFormatTd3:
			f.optional = l2[28:42]
			composite, compositeCheck = l2[0:10]+l2[13:20]+l2[21:43], l2[43]
		default:
			f.optional = l2[28:]
		}
	}
	// A TD1 or TD2 number longer than nine characters continues in the optional data, followed by its
	// check digit and a filler.
	docData, docCheck := f.docNum, f.docCheck
	if f.docCheck == "<" && (format == gen.MrzResultFormatTd1 || format == gen.MrzResultFormatTd2) {
		if end := strings.IndexByte(f.optional, '<'); end >= 2 {
			docData, docCheck = f.docNum+f.optional[:end-1], f.optional[end-1:end]
			f.optional = f.optional[end+1:]
		}
	}

	var ps problems
	checks := gen.MrzCheckDigits{
		DocumentNumber: mrzCheckOK(docData, docCheck[0]),
		BirthDate:      mrzCheckOK(f.birth, f.birthCheck[0]),
		ExpiryDate:     mrzCheckOK(f.expiry, f.expiryCheck[0]),
	}
	all := checks.DocumentNumber && checks.BirthDate && checks.ExpiryDate
	if format == gen.MrzResultFormatTd3 {
		// An unused personal number may have 0 or a filler as its check digit.
		ok := mrzCheckOK(f.optional, l2[42]) || l2[42] == '<' && strings.Trim(f.optional, "<") == ""
		checks.OptionalData = gen.NewOptBool(ok)
		all = all && ok
	}
	if composite != "" {
		ok := mrzCheckOK(composite, compositeCheck)
		checks.Composite = gen.NewOptBool(ok)
		all = all && ok
	}
	r.CheckDigits = gen.NewOptMrzCheckDigits(checks)
	if !all {
		ps.add(ProblemChecksum)
	}

	birth, birthOK := mrzDate(f.birth, today, true)
	expiry, expiryOK := mrzDate(f.expiry, today, false)
	if !birthOK || !expiryOK {
		ps.add(ProblemDate)
	}
	if !icaoCode(l1[2:5]) || !icaoCode(f.nationality) {
		ps.add(ProblemCountry)
	}

	r.DocumentCode = gen.NewOptString(strings.TrimRight(l1[0:2], "<"))
	r.IssuingState = gen.NewOptString(strings.TrimRight(l1[2:5], "<"))
	primary, secondary, _ := strings.Cut(strings.TrimRight(name, "<"), "<<")
	r.PrimaryIdentifier = gen.NewOptString(mrzText(primary))
	if s := mrzText(secondary); s != "" {
		r.SecondaryIdentifier = gen.NewOptString(s)
	}
	r.DocumentNumber = gen.NewOptString(strings.ReplaceAll(docData, "<", ""))
	r.Nationality = gen.NewOptString(strings.TrimRight(f.nationality, "<"))
	r.BirthDate, r.ExpiryDate = birth, expiry
	switch f.sex {
	case "M":
		r.Sex = gen.NewOptMrzResultSex(gen.MrzResultSexMale)
	case "F":
		r.Sex = gen.NewOptMrzResultSex(gen.MrzResultSexFemale)
	default:
		r.Sex = gen.NewOptMrzResultSex(gen.MrzResultSexUnspecified)
	}
	r.OptionalData = optText(f.optional)
	r.Problems = ps
	if r.Problems == nil {
		r.Problems = []gen.ValueProblem{}
	}
	r.Valid = len(ps) == 0
	return r
}

func optText(s string) gen.OptString {
	if t := strings.Trim(s, "<"); t != "" {
		return gen.NewOptString(strings.ReplaceAll(t, "<", " "))
	}
	return gen.OptString{}
}
