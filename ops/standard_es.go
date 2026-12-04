package ops

// esStandard reads a UNE designation: a national number, or UNE- and the adopted European or international
// designation, with UNE's own modifications (1M) and errata, and the marks IN (report) and EX (experimental), as the
// BOE's monthly lists of UNE standards write them (BOE-A-2026-12595, BOE-A-2022-16739, BOE-A-2013-5608).
func esStandard(c *scan, d *standard) bool {
	c.lit("UNE")
	hyphen := c.lit("-")
	c.spaces()
	var inner standard
	adopted, ok := true, false
	switch c.word() {
	case "ISO", "IEC", "IWA":
		ok = intlStandard(c, &inner)
	case "EN", "HD", "CEN", "CLC", "CWA":
		ok = euroStandard(c, &inner)
	default:
		adopted = false
	}
	switch {
	case adopted:
		if !ok {
			return false
		}
		*d = inner
		d.adopts = append([]string{inner.base()}, inner.adopts...)
		d.equivalence = "idt"
		d.prefix = "UNE-" + inner.prefix
	case hyphen:
		return false
	default:
		d.prefix, d.kind, d.style = "UNE", KindStandard, styleEN
		if !c.numberPartYear(d) {
			return false
		}
	}
	d.scheme, d.une = StdEsUne, true
	if !supplements(c, d) {
		return false
	}
	switch {
	case c.lit(" IN"):
		d.suffix = "IN"
		if d.kind == KindStandard {
			d.kind = KindTechReport
		}
	case c.lit(" EX"):
		d.suffix = "EX"
		if d.kind == KindStandard {
			d.kind = KindTechSpec
		}
	}
	return true
}
