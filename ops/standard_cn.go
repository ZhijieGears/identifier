package ops

import "github.com/ZhijieGears/identifier/v3/gen"

// cnStandard reads a Chinese designation: code, sequence number and year. National codes GB, GB/T and GB/Z
// (国家标准管理办法 2022, art. 32); industry codes with /T for recommended standards (行业标准管理办法 2023, art. 17);
// local codes DB and the first two or four digits of the division code (地方标准管理办法 2020, art. 18); group
// standards T/ and the organisation's code (团体标准管理规定 2019). Amendment sheets are announced as 第1号修改单.
func cnStandard(c *scan) (standard, gen.ValueProblem) {
	d := standard{style: styleCN, kind: KindStandard, partSep: '.'}
	recommended, group := false, false
	switch w := c.letters(); w {
	case "GB":
		d.scheme, d.prefix = StdCnNational, "GB"
		switch {
		case c.lit("/T"):
			d.prefix, recommended = "GB/T", true
		case c.lit("/Z"):
			d.prefix, d.kind, recommended = "GB/Z", KindGuidanceDocument, true
		}
	case "DB":
		code := c.digits()
		if len(code) != 2 && len(code) != 4 {
			return d, ProblemFormat
		}
		if !cnApplicationProvince(code[0], code[1]) {
			return d, ProblemRegionCode
		}
		d.scheme, d.prefix = StdCnLocal, "DB"+code
		if c.lit("/T") {
			d.prefix, recommended = d.prefix+"/T", true
		}
	case "T":
		c.lit("/")
		j := c.i
		for c.i < len(c.s) && isUpperAlnum(c.s[c.i]) {
			c.i++
		}
		if c.i == j || isDigit(c.s[j]) || c.peek() != ' ' {
			return d, ProblemFormat
		}
		d.scheme, d.prefix, group = StdCnGroup, "T/"+c.s[j:c.i], true
	default:
		d.scheme, d.prefix = StdCnIndustry, w
		if c.lit("/T") {
			d.prefix, recommended = w+"/T", true
		}
		c.spaces()
		if !isDigit(c.peek()) {
			return d, ProblemBody
		}
	}
	if !group {
		d.mandatory = 2
		if recommended {
			d.mandatory = 1
		}
	}
	c.spaces()
	n := c.digits()
	if n == "" || len(n) > 6 {
		return d, ProblemFormat
	}
	d.number = n
	for c.peek() == '.' && c.i+1 < len(c.s) && isDigit(c.s[c.i+1]) {
		c.i++
		if d.part != "" {
			d.part += "."
		}
		d.part += c.digits()
	}
	if c.lit("-") {
		switch y := c.digits(); len(y) {
		case 4:
			d.year = atoi(y)
		case 2:
			d.year = 1900 + atoi(y)
		default:
			return d, ProblemFormat
		}
	}
	if !cnSupplements(c, &d) || !cnAdoption(c, &d) || !c.done() {
		return d, ProblemFormat
	}
	return d, ""
}

func cnSupplements(c *scan, d *standard) bool {
	for {
		j := c.i
		s := supplement{typ: SuppAmendment}
		if c.lit("/XG") {
			n, ok := c.number()
			if !ok {
				return false
			}
			s.number = atoi(n)
			if c.lit("-") {
				y, ok := c.year()
				if !ok {
					return false
				}
				s.year = y
			}
		} else {
			c.spaces()
			c.lit("《")
			if !c.lit("第") {
				c.i = j
				return true
			}
			c.spaces()
			n, ok := c.number()
			c.spaces()
			if !ok || !c.lit("号修改单") {
				return false
			}
			c.lit("》")
			s.number = atoi(n)
		}
		if d.year == 0 {
			return false
		}
		d.supps = append(d.supps, s)
	}
}

func cnAdoption(c *scan, d *standard) bool {
	paren := c.lit("(")
	if !paren && !c.lit("/") {
		return true
	}
	var a standard
	if !intlStandard(c, &a) || !supplements(c, &a) || a.year == 0 {
		return false
	}
	d.adopts, d.equivalence = []string{a.normalized()}, "idt"
	if !paren {
		d.adoption = "/" + a.normalized()
		return true
	}
	if !c.lit(",") {
		return false
	}
	eq := c.letters()
	switch eq {
	case "IDT", "MOD", "NEQ":
	default:
		return false
	}
	if !c.lit(")") {
		return false
	}
	d.equivalence = map[string]string{"IDT": "idt", "MOD": "mod", "NEQ": "neq"}[eq]
	d.adoption = " (" + a.normalized() + ", " + eq + ")"
	return true
}
