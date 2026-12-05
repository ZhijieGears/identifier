package ops

import "github.com/ZhijieGears/identifier/v3/gen"

// ibanBBAN gives a country's BBAN format from the SWIFT IBAN Registry, as schwifty 2026.11.4 extracted it from the
// registry's TXT release (schwifty/iban_registry/generated.json at commit c9ab014, MIT,
// https://github.com/mdomke/schwifty): a length and a class per segment, n digits, a upper-case letters, c letters
// and digits. Territories the registry lists under another country's code (AX under FI, GG under GB, the French
// overseas ones under FR) have no IBAN code of their own. A switch, not a map: nothing is built at package
// initialization (launchpad docs/platform/performance.md section 2).
func ibanBBAN(country string) string {
	switch country {
	case "AD":
		return "4n4n12c"
	case "AE":
		return "3n16n"
	case "AL":
		return "8n16c"
	case "AT", "LT":
		return "5n11n"
	case "AZ":
		return "4a20c"
	case "BA":
		return "3n3n8n2n"
	case "BE":
		return "3n7n2n"
	case "BG":
		return "4a4n2n8c"
	case "BH":
		return "4a14c"
	case "BI", "DJ", "MR":
		return "5n5n11n2n"
	case "BR":
		return "8c5n10n1c1c"
	case "BY":
		return "4c4n16c"
	case "CH", "LI":
		return "5n12c"
	case "CR":
		return "4n14n"
	case "CY":
		return "3n5n16c"
	case "CZ":
		return "4n16n"
	case "DE":
		return "8n10n"
	case "DK", "FO", "GL":
		return "4n9n1n"
	case "DO":
		return "4c20n"
	case "EE":
		return "2n14n"
	case "EG":
		return "4n4n17n"
	case "ES":
		return "4n4n1n1n10n"
	case "FI":
		return "3n11n"
	case "FK":
		return "2a12n"
	case "FR", "MC":
		return "5n5n11c2n"
	case "GB", "IE":
		return "4a6n8n"
	case "GE":
		return "2a16n"
	case "GI":
		return "4a15c"
	case "GR":
		return "3n4n16c"
	case "GT":
		return "4c20c"
	case "HN", "NI", "SV":
		return "4a20n"
	case "HR":
		return "7n10n"
	case "HU":
		return "3n4n1n15n1n"
	case "IL":
		return "3n3n13n"
	case "IQ":
		return "4a3n12n"
	case "IS":
		return "4n2n6n10n"
	case "IT", "SM":
		return "1a5n5n12c"
	case "JO", "YE":
		return "4a4n18c"
	case "KW":
		return "4a22c"
	case "KZ", "LU":
		return "3n13c"
	case "LB":
		return "4n20c"
	case "LC":
		return "4a24c"
	case "LV":
		return "4a13c"
	case "LY":
		return "3n3n15n"
	case "MD":
		return "2c18c"
	case "ME", "RS":
		return "3n13n2n"
	case "MK":
		return "3n10c2n"
	case "MN":
		return "4n12n"
	case "MT":
		return "4a5n18c"
	case "MU":
		return "4a2n2n12n3n3a"
	case "NL":
		return "4a10n"
	case "NO":
		return "4n6n1n"
	case "OM":
		return "3n16c"
	case "PK", "RO":
		return "4a16c"
	case "PL":
		return "8n16n"
	case "PS", "QA":
		return "4a21c"
	case "PT", "ST":
		return "4n4n11n2n"
	case "RU":
		return "9n5n15c"
	case "SA":
		return "2n18c"
	case "SC":
		return "4a2n2n16n3a"
	case "SD":
		return "2n12n"
	case "SE":
		return "3n16n1n"
	case "SI":
		return "5n8n2n"
	case "SK":
		return "4n6n10n"
	case "SO":
		return "4n3n12n"
	case "TL":
		return "3n14n2n"
	case "TN":
		return "2n3n13n2n"
	case "TR":
		return "5n1n16c"
	case "UA":
		return "6n19c"
	case "VA":
		return "3n15n"
	case "VG":
		return "4a16n"
	case "XK":
		return "4n10n2n"
	}
	return ""
}

// ibanBBANLength is the BBAN length of an ibanBBAN format.
func ibanBBANLength(format string) int {
	total, n := 0, 0
	for i := 0; i < len(format); i++ {
		if c := format[i]; isDigit(c) {
			n = n*10 + int(c-'0')
		} else {
			total, n = total+n, 0
		}
	}
	return total
}

func ibanBBANValid(bban, format string) bool {
	at, n := 0, 0
	for i := 0; i < len(format); i++ {
		c := format[i]
		if isDigit(c) {
			n = n*10 + int(c-'0')
			continue
		}
		for _, b := range []byte(bban[at : at+n]) {
			switch {
			case c == 'n' && !isDigit(b), c == 'a' && (b < 'A' || b > 'Z'), c == 'c' && !isUpperAlnum(b):
				return false
			}
		}
		at, n = at+n, 0
	}
	return true
}

// ibanMod97 is ISO 7064 MOD 97-10 over the IBAN with its first four characters moved to the end and letters as
// 10 to 35 (ISO 13616-1:2020 annex B); value is upper-case letters and digits.
func ibanMod97(v string) int {
	m := 0
	for i := range len(v) {
		c := v[(i+4)%len(v)]
		if isDigit(c) {
			m = (m*10 + int(c-'0')) % 97
		} else {
			m = (m*100 + int(c-'A') + 10) % 97
		}
	}
	return m
}

// ibanMinLength is the shortest IBAN of the SWIFT IBAN Registry (Norway, 15 characters): shorter values are
// reported as a length problem before their country is looked at.
const ibanMinLength = 15

func Iban(value string) gen.IbanResult {
	r := gen.IbanResult{Value: value, Problems: []gen.ValueProblem{}}
	v := compact(value, " ")
	var ps problems
	format := ""
	switch {
	case v == "":
		ps.add(ProblemEmpty)
	case !allUpperAlnum(v):
		ps.add(ProblemCharset)
	case len(v) < ibanMinLength:
		ps.add(ProblemLength)
	default:
		format = ibanBBAN(v[:2])
		switch {
		case format == "":
			ps.add(ProblemCountry)
		case len(v)-4 != ibanBBANLength(format):
			ps.add(ProblemLength)
		case !ibanBBANValid(v[4:], format):
			ps.add(ProblemCharset)
		// ISO 13616-1:2020 annex B: check digits are 02 to 98.
		case !isDigit(v[2]) || !isDigit(v[3]) || v[2:4] == "00" || v[2:4] == "01" || v[2:4] == "99" || ibanMod97(v) != 1:
			ps.add(ProblemChecksum)
		}
	}
	if len(ps) > 0 {
		r.Problems = ps
		return r
	}
	r.Valid = true
	r.Normalized = gen.NewOptString(v)
	r.Country = gen.NewOptString(v[:2])
	r.Bban = gen.NewOptString(v[4:])
	return r
}
