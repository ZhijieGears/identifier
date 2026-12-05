package ops

import (
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/ZhijieGears/identifier/v3/gen"
)

const (
	StdInternational = "international"
	StdEuropean      = "european"
	StdCnNational    = "cn_national"
	StdCnIndustry    = "cn_industry"
	StdCnLocal       = "cn_local"
	StdCnGroup       = "cn_group"
	StdEsUne         = "es_une"
)

var StandardSchemes = []string{StdInternational, StdEuropean, StdCnNational, StdCnIndustry, StdCnLocal, StdCnGroup, StdEsUne}

const (
	KindStandard         = "standard"
	KindTechSpec         = "technical_specification"
	KindTechReport       = "technical_report"
	KindPAS              = "publicly_available_specification"
	KindGuide            = "guide"
	KindWorkshop         = "workshop_agreement"
	KindHarmonization    = "harmonization_document"
	KindGuidanceDocument = "guidance_document"
)

var StandardKinds = []string{
	KindStandard, KindTechSpec, KindTechReport, KindPAS, KindGuide, KindWorkshop,
	KindHarmonization, KindGuidanceDocument,
}

const (
	StatusCurrent   = "current"
	StatusUpcoming  = "upcoming"
	StatusWithdrawn = "withdrawn"
)

var StandardStatuses = []string{StatusCurrent, StatusUpcoming, StatusWithdrawn}

const (
	SuppAmendment   = "amendment"
	SuppCorrigendum = "corrigendum"
	SuppErratum     = "erratum"
)

var StandardSupplementTypes = []string{SuppAmendment, SuppCorrigendum, SuppErratum}

const (
	styleISO = iota
	styleIEC
	styleEN
	styleCN
)

type supplement struct {
	typ          string
	une          bool
	number       int
	year, month  int
	consolidated bool
}

type standard struct {
	scheme, prefix, kind string
	mandatory            int8
	number, part         string
	partSep              byte
	year, month          int
	style                int
	une                  bool
	supps                []supplement
	csv                  bool
	suffix               string
	adopts               []string
	equivalence          string
	adoption             string
}

func (d *standard) base() string {
	s := d.prefix + " " + d.number
	if d.part != "" {
		s += string(d.partSep) + d.part
	}
	return s
}

func (d *standard) edition() string {
	s := d.base()
	if d.year == 0 {
		return s
	}
	if d.style == styleCN {
		return s + "-" + strconv.Itoa(d.year)
	}
	s += ":" + strconv.Itoa(d.year)
	if d.month > 0 {
		s += "-" + twoDigits(d.month)
	}
	return s
}

func (d *standard) full() string {
	var b strings.Builder
	b.WriteString(d.edition())
	for _, s := range d.supps {
		b.WriteString(d.supplementText(s))
	}
	if d.csv {
		b.WriteString(" CSV")
	}
	if d.suffix != "" {
		b.WriteString(" " + d.suffix)
	}
	return b.String()
}

func (d *standard) normalized() string { return d.full() + d.adoption }

func (d *standard) supplementText(s supplement) string {
	sep := "/"
	if s.consolidated {
		sep = "+"
	}
	n := strconv.Itoa(s.number)
	date := ""
	if s.year > 0 {
		date = ":" + strconv.Itoa(s.year)
		if s.month > 0 {
			date += "-" + twoDigits(s.month)
		}
	}
	switch {
	case s.une:
		return sep + n + "M" + date
	case s.typ == SuppErratum:
		return sep + "ERRATUM" + date
	case d.style == styleCN:
		if s.year > 0 {
			return sep + "XG" + n + "-" + strconv.Itoa(s.year)
		}
		return sep + "XG" + n
	case d.style == styleEN && s.typ == SuppAmendment:
		return sep + "A" + n + date
	case d.style == styleEN:
		return sep + "AC" + date
	case d.style == styleIEC && s.typ == SuppAmendment:
		return sep + "AMD" + n + date
	case d.style == styleIEC:
		return sep + "COR" + n + date
	case s.typ == SuppAmendment:
		return sep + "Amd " + n + date
	default:
		return sep + "Cor " + n + date
	}
}

func twoDigits(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

func prepStandard(v string) string {
	var b strings.Builder
	b.Grow(len(v))
	space := false
	var last rune
	for _, r := range v {
		switch {
		case r >= 0xFF01 && r <= 0xFF5E:
			r -= 0xFEE0
		case r == 0x3000:
			r = ' '
		case r >= 0x2010 && r <= 0x2015, r == 0x2212:
			r = '-'
		}
		if unicode.IsSpace(r) {
			space = true
			continue
		}
		if space && b.Len() > 0 && !isStdSep(last) && !isStdSep(r) {
			b.WriteByte(' ')
		}
		space = false
		if r >= 'a' && r <= 'z' {
			r -= 'a' - 'A'
		}
		b.WriteRune(r)
		last = r
	}
	return b.String()
}

func isStdSep(r rune) bool { return strings.ContainsRune(":/+-,()", r) }

type scan struct {
	s string
	i int
}

func (c *scan) done() bool { return c.i >= len(c.s) }

func (c *scan) peek() byte {
	if c.done() {
		return 0
	}
	return c.s[c.i]
}

func (c *scan) spaces() {
	for c.peek() == ' ' {
		c.i++
	}
}

func (c *scan) lit(t string) bool {
	if strings.HasPrefix(c.s[c.i:], t) {
		c.i += len(t)
		return true
	}
	return false
}

func (c *scan) digits() string {
	j := c.i
	for c.i < len(c.s) && isDigit(c.s[c.i]) {
		c.i++
	}
	return c.s[j:c.i]
}

func (c *scan) letters() string {
	j := c.i
	for c.i < len(c.s) && c.s[c.i] >= 'A' && c.s[c.i] <= 'Z' {
		c.i++
	}
	return c.s[j:c.i]
}

func (c *scan) word() string {
	j := c.i
	w := c.letters()
	c.i = j
	return w
}

func (c *scan) number() (string, bool) {
	n := c.digits()
	return n, n != "" && n[0] != '0' && len(n) <= 6
}

func (c *scan) year() (int, bool) {
	y := c.digits()
	if len(y) != 4 {
		return 0, false
	}
	n, _ := strconv.Atoi(y)
	return n, true
}

func (c *scan) yearMonth() (int, int, bool) {
	if !c.lit(":") {
		return 0, 0, false
	}
	y, ok := c.year()
	if !ok {
		return 0, 0, false
	}
	if c.peek() == '-' && c.i+3 <= len(c.s) && isDigit(c.s[c.i+1]) && isDigit(c.s[c.i+2]) &&
		(c.i+3 == len(c.s) || !isDigit(c.s[c.i+3])) {
		m := int(c.s[c.i+1]-'0')*10 + int(c.s[c.i+2]-'0')
		if m < 1 || m > 12 {
			return 0, 0, false
		}
		c.i += 3
		return y, m, true
	}
	return y, 0, true
}

func (c *scan) numberPartYear(d *standard) bool {
	c.spaces()
	n, ok := c.number()
	if !ok {
		return false
	}
	d.number, d.partSep = n, '-'
	for c.peek() == '-' && c.i+1 < len(c.s) && isDigit(c.s[c.i+1]) {
		c.i++
		p := c.digits()
		if d.part != "" {
			d.part += "-"
		}
		d.part += p
	}
	if c.peek() == ':' {
		y, m, ok := c.yearMonth()
		if !ok {
			return false
		}
		d.year, d.month = y, m
	}
	return true
}

func Standard(value string, today time.Time, statuses *StandardIndex) gen.StandardResult {
	r := gen.StandardResult{Value: value, Problems: []gen.ValueProblem{}}
	v := prepStandard(value)
	if v == "" {
		r.Problems = []gen.ValueProblem{ProblemEmpty}
		return r
	}
	d, p := parseStandard(v, today)
	if p != "" {
		r.Problems = []gen.ValueProblem{p}
		return r
	}
	r.Valid = true
	r.Normalized = gen.NewOptString(d.normalized())
	r.Scheme = gen.NewOptString(d.scheme)
	r.Prefix = gen.NewOptString(d.prefix)
	r.Kind = gen.NewOptString(d.kind)
	if d.mandatory > 0 {
		r.Mandatory = gen.NewOptBool(d.mandatory == 2)
	}
	r.Number = gen.NewOptString(d.number)
	if d.part != "" {
		r.Part = gen.NewOptString(d.part)
	}
	if d.year > 0 {
		r.Year = gen.NewOptInt(d.year)
	}
	for _, s := range d.supps {
		g := gen.StandardSupplement{Type: s.typ, Consolidated: s.consolidated}
		if s.number > 0 {
			g.Number = gen.NewOptInt(s.number)
		}
		if s.year > 0 {
			g.Year = gen.NewOptInt(s.year)
		}
		r.Supplements = append(r.Supplements, g)
	}
	if len(d.adopts) > 0 {
		r.Adopts = d.adopts
		r.Equivalence = gen.NewOptStandardResultEquivalence(gen.StandardResultEquivalence(d.equivalence))
	}
	statuses.apply(&d, &r)
	return r
}

func parseStandard(v string, today time.Time) (standard, gen.ValueProblem) {
	c := &scan{s: v}
	var d standard
	var ok bool
	w := c.word()
	switch {
	case w == "UNE":
		ok = esStandard(c, &d)
	case w == "ISO" || w == "IEC" || w == "IWA":
		ok = intlStandard(c, &d) && supplements(c, &d)
	case w == "EN" || w == "HD" || w == "CEN" || w == "CLC" || w == "CWA":
		ok = euroStandard(c, &d) && supplements(c, &d)
	case w == "GB" || w == "DB" || w == "T" && strings.HasPrefix(v[1:], "/") || len(w) == 2:
		var p gen.ValueProblem
		if d, p = cnStandard(c); p != "" {
			return d, p
		}
		ok = true
	default:
		return d, ProblemBody
	}
	if !ok || !c.done() {
		return d, ProblemFormat
	}
	if d.year > 0 && (d.year < 1900 || d.year > today.Year()) {
		return d, ProblemYear
	}
	for _, s := range d.supps {
		if s.year > 0 && (s.year < d.year || s.year > today.Year()) {
			return d, ProblemYear
		}
	}
	return d, ""
}

// intlStandard reads an ISO or IEC designation up to its supplements (ISO/IEC Directives Part 2, 10.4 and 10.5).
func intlStandard(c *scan, d *standard) bool {
	d.scheme, d.kind, d.style = StdInternational, KindStandard, styleISO
	if c.lit("IWA") {
		d.prefix, d.kind = "IWA", KindWorkshop
		return c.numberPartYear(d)
	}
	orgs, typ := intlPrefix(c)
	if orgs == "" {
		return false
	}
	if strings.HasPrefix(orgs, "IEC") {
		d.style = styleIEC
	}
	d.prefix = orgs
	switch typ {
	case "TS", "TR", "PAS":
		// ISO writes ISO/TS 16949, joint documents ISO/IEC TR 20000-11 and IEC alone IEC TS 62436 (the canonical
		// forms of pubid-testsuite 0fe86cf, reference-docs/iec, https://github.com/pubid/pubid-testsuite).
		if strings.Contains(orgs, "/") || d.style == styleIEC {
			d.prefix += " " + typ
		} else {
			d.prefix += "/" + typ
		}
		d.kind = map[string]string{"TS": KindTechSpec, "TR": KindTechReport, "PAS": KindPAS}[typ]
	case "GUIDE":
		d.prefix += " Guide"
		d.kind = KindGuide
	}
	return c.numberPartYear(d)
}

func intlOrg(w string) bool {
	switch w {
	case "ISO", "IEC", "IEEE", "ASTM", "SAE", "CIE":
		return true
	}
	return false
}

func intlPrefix(c *scan) (orgs, typ string) {
	first := c.letters()
	if first != "ISO" && first != "IEC" {
		return "", ""
	}
	orgs = first
	for c.peek() == '/' {
		j := c.i
		c.i++
		w := c.letters()
		switch {
		case intlOrg(w) && typ == "":
			orgs += "/" + w
			continue
		case w == "TS" || w == "TR" || w == "PAS" || w == "GUIDE":
			typ = w
		default:
			c.i = j
		}
		break
	}
	if typ == "" {
		j := c.i
		c.spaces()
		switch w := c.letters(); w {
		case "TS", "TR", "PAS", "GUIDE":
			typ = w
		default:
			c.i = j
		}
	}
	return orgs, typ
}

// euroStandard reads a CEN or CENELEC designation up to its supplements. ENs identical to an international standard
// carry its number (CEN-CENELEC Internal Regulations Part 2:2026, 12.1); EN ISO, EN IEC, CEN ISO/TS and CLC IEC/TS
// name it.
func euroStandard(c *scan, d *standard) bool {
	d.scheme, d.kind, d.style = StdEuropean, KindStandard, styleEN
	var intl string
	switch w := c.letters(); w {
	case "EN":
		d.prefix = "EN"
		j := c.i
		c.spaces()
		if w := c.word(); w == "ISO" || w == "IEC" {
			orgs, typ := intlPrefix(c)
			if typ != "" {
				return false
			}
			intl = orgs
			d.prefix += " " + orgs
		} else {
			c.i = j
		}
	case "HD":
		d.prefix, d.kind = "HD", KindHarmonization
	case "CWA":
		d.prefix, d.kind = "CWA", KindWorkshop
	case "CEN", "CLC":
		d.prefix = w
		if w == "CEN" && c.lit("/CLC") {
			d.prefix += "/CLC"
		}
		j := c.i
		c.spaces()
		if org := c.word(); (org == "ISO" || org == "IEC") && c.i > j {
			orgs, typ := intlPrefix(c)
			if typ != "TS" && typ != "TR" || strings.Contains(orgs, "/") {
				return false
			}
			intl = orgs + "/" + typ
			d.prefix += " " + intl
			d.kind = map[string]string{"TS": KindTechSpec, "TR": KindTechReport}[typ]
			break
		}
		c.i = j
		switch {
		case c.lit("/TS"):
			d.prefix += "/TS"
			d.kind = KindTechSpec
		case c.lit("/TR"):
			d.prefix += "/TR"
			d.kind = KindTechReport
		default:
			return false
		}
	default:
		return false
	}
	if !c.numberPartYear(d) {
		return false
	}
	if intl != "" {
		a := standard{prefix: intl, number: d.number, part: d.part, partSep: '-'}
		d.adopts, d.equivalence = []string{a.base()}, "idt"
	}
	return true
}

// Amendments and corrigenda: ISO/IEC Directives Part 2:2021, 10.5 (ISO /Amd 1:2017, IEC /AMD1:2011); CEN BOSS,
// updating of CEN publications 2.3.3 (EN 12345:2005+A1:2006) and corrigenda 1.5 (dated, not numbered: /AC:2009).
func supplements(c *scan, d *standard) bool {
	for c.peek() == '/' || c.peek() == '+' {
		if d.year == 0 {
			return false
		}
		s := supplement{consolidated: c.peek() == '+'}
		c.i++
		c.spaces()
		if !supplement1(c, d, &s) {
			return false
		}
		d.supps = append(d.supps, s)
	}
	if d.style == styleIEC && c.lit(" CSV") {
		for _, s := range d.supps {
			if s.consolidated {
				d.csv = true
			}
		}
		if !d.csv {
			return false
		}
	}
	return true
}

func supplement1(c *scan, d *standard, s *supplement) bool {
	if d.une {
		if n := c.digits(); n != "" {
			if !c.lit("M") || n[0] == '0' || s.consolidated {
				return false
			}
			s.typ, s.une, s.number = SuppAmendment, true, atoi(n)
			return dated(c, s)
		}
		if c.lit("ERRATUM") {
			s.typ = SuppErratum
			return !s.consolidated && dated(c, s)
		}
	}
	w := c.letters()
	switch d.style {
	case styleEN:
		switch w {
		case "A":
			s.typ = SuppAmendment
		case "AC":
			s.typ = SuppCorrigendum
			return !s.consolidated && dated(c, s)
		default:
			return false
		}
	default:
		switch w {
		case "AMD":
			s.typ = SuppAmendment
		case "COR":
			s.typ = SuppCorrigendum
			if s.consolidated {
				return false
			}
		default:
			return false
		}
		c.spaces()
	}
	n, ok := c.number()
	if !ok {
		return false
	}
	s.number = atoi(n)
	return dated(c, s)
}

func dated(c *scan, s *supplement) bool {
	y, m, ok := c.yearMonth()
	s.year, s.month = y, m
	return ok
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

type StandardIndex struct {
	full    map[string]int
	base    map[string][]int
	entries []indexed
}

type indexed struct {
	status, designation, replacedBy string
	year                            int
}

func NewStandardIndex(list []gen.StandardStatus, today time.Time) *StandardIndex {
	if len(list) == 0 {
		return nil
	}
	x := &StandardIndex{full: map[string]int{}, base: map[string][]int{}}
	for _, e := range list {
		d, p := parseStandard(prepStandard(e.Designation), today)
		if p != "" || d.year == 0 {
			continue
		}
		key := d.full()
		if _, dup := x.full[key]; dup {
			continue
		}
		in := indexed{status: string(e.Status), designation: d.normalized(), year: d.year}
		if r, ok := e.ReplacedBy.Get(); ok {
			in.replacedBy = strings.TrimSpace(r)
			if rd, p := parseStandard(prepStandard(r), today); p == "" {
				in.replacedBy = rd.normalized()
			}
		}
		x.full[key] = len(x.entries)
		if len(d.supps) == 0 {
			x.base[d.base()] = append(x.base[d.base()], len(x.entries))
		}
		x.entries = append(x.entries, in)
	}
	return x
}

func (x *StandardIndex) apply(d *standard, r *gen.StandardResult) {
	if x == nil {
		return
	}
	var e indexed
	if d.year == 0 {
		var ok bool
		if e, ok = x.latest(d.base()); !ok {
			return
		}
		if e.status == StatusCurrent {
			r.CurrentEdition = gen.NewOptString(e.designation)
		}
	} else {
		i, ok := x.full[d.full()]
		if !ok && len(d.supps) > 0 {
			i, ok = x.full[d.edition()]
		}
		if !ok {
			return
		}
		e = x.entries[i]
	}
	r.Status = gen.NewOptString(e.status)
	switch e.status {
	case StatusWithdrawn:
		r.Valid = false
		r.Problems = []gen.ValueProblem{ProblemWithdrawn}
		if e.replacedBy != "" {
			r.ReplacedBy = gen.NewOptString(e.replacedBy)
		}
	case StatusUpcoming:
		r.Valid = false
		r.Problems = []gen.ValueProblem{ProblemNotInForce}
	}
}

func statusRank(s string) int {
	switch s {
	case StatusCurrent:
		return 3
	case StatusUpcoming:
		return 2
	case StatusWithdrawn:
		return 1
	}
	return 0
}

func (x *StandardIndex) latest(base string) (indexed, bool) {
	var best indexed
	found := false
	for _, i := range x.base[base] {
		e := x.entries[i]
		if !found || statusRank(e.status) > statusRank(best.status) || statusRank(e.status) == statusRank(best.status) && e.year > best.year {
			best, found = e, true
		}
	}
	return best, found
}
