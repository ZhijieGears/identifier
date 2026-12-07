// Command vectors writes what jbub/banking v0.8.0, the reference for IBAN, says of the SWIFT IBAN Registry's
// examples and of every one-character change of them, as tests/sources/jbub-banking/iban.json: per example the
// changed values it accepts. Run from bench/: go run ./vectors ../tests/sources
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	bankcountry "github.com/jbub/banking/country"
	bankiban "github.com/jbub/banking/iban"
)

// The SWIFT IBAN Registry's examples as schwifty 2026.11.4 lists them (tests/test_iban.py, MIT,
// https://github.com/mdomke/schwifty).
var registryExamples = []string{
	"AL47212110090000000235698741", "AD1200012030200359100100", "AT611904300234573201", "AZ21NABZ00000000137010001944",
	"BH67BMAG00001299123456", "BE68539007547034", "BA391290079401028494", "BR9700360305000010009795493P1",
	"BR1800000000141455123924100C2", "BG80BNBG96611020345678", "CR05015202001026284066", "HR1210010051863000160",
	"CY17002001280000001200527600", "CZ6508000000192000145399", "CZ9455000000001011038930", "DK5000400440116243",
	"FO6264600001631634", "GL8964710001000206", "DO28BAGR00000001212453611324", "EE382200221020145685",
	"FI2112345600000785", "FR1420041010050500013M02606", "GE29NB0000000101904917", "DE89370400440532013000",
	"GI75NWBK000000007099453", "GR1601101250000000012300695", "GT82TRAJ01020000001210029690",
	"HU42117730161111101800000000", "IS140159260076545510730339", "IE29AIBK93115212345678", "IL620108000000099999999",
	"IT60X0542811101000000123456", "JO94CBJO0010000000000131000302", "KZ86125KZT5004100100", "XK051212012345678906",
	"KW81CBKU0000000000001234560101", "LV80BANK0000435195001", "LB62099900000001001901229114", "LI21088100002324013AA",
	"LT121000011101001000", "LU280019400644750000", "MK07250120000058984", "MT84MALT011000012345MTLCAST001S",
	"MR1300020001010000123456753", "MU17BOMM0101101030300200000MUR", "MD24AG000225100013104168",
	"MC5811222000010123456789030", "ME25505000012345678951", "NL91ABNA0417164300", "NO9386011117947",
	"PK36SCBL0000001123456702", "PS92PALS000000000400123456702", "PL61109010140000071219812874",
	"PT50000201231234567890154", "QA58DOHB00001234567890ABCDEFG", "RO49AAAA1B31007593840000",
	"LC55HEMM000100010012001200023015", "SM86U0322509800000000270100", "ST68000100010051845310112",
	"SA0380000000608010167519", "RS35260005601001611379", "SC18SSCB11010000000000001497USD",
	"SK3112000000198742637541", "SI56191000000123438", "ES9121000418450200051332", "SE4550000000058398257466",
	"CH9300762011623852957", "TL380080012345678910157", "TN5910006035183598478831", "TR330006100519786457841326",
	"UA213996220000026007233566001", "AE070331234567890123456", "GB29NWBK60161331926819", "VG96VPVG0000012345678901",
	"BY13NBRB3600900000002Z00AB00", "SV62CENR00000000000000700025", "IQ98NBIQ850123456789012",
}

// differs names the countries whose BBAN structure in jbub/banking v0.8.0 (country/data.go) differs from the
// registry's as schwifty 2026.11.4 extracted it: stricter in BH, BR, LC and PK (digits where the registry allows
// letters), looser in AE, BG, MU, TN and VG (letters where the registry has digits); it lacks ST and SV.
func differs(country string) string {
	switch {
	case !bankcountry.Exists(country):
		return "jbub/banking v0.8.0 does not know the country"
	case country == "AE" || country == "BG" || country == "BH" || country == "BR" || country == "LC" ||
		country == "MU" || country == "PK" || country == "TN" || country == "VG":
		return "jbub/banking v0.8.0 structures the BBAN differently from the registry"
	}
	return ""
}

const Alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"

type example struct {
	Example  string   `json:"example"`
	Skip     string   `json:"skip,omitempty"`
	Accepted []string `json:"accepted"`
}

// reference names jbub/banking exactly as candidates.yaml does, with its version and runtime (launchpad
// docs/platform/gears.md section 2.4).
var reference = map[string]string{
	"name": "jbub/banking iban", "version": "v0.8.0", "runtime": "Go 1.27", "settings": "iban.Validate of github.com/jbub/banking",
}

func main() {
	var out []example
	for _, e := range registryExamples {
		x := example{Example: e, Skip: differs(e[:2]), Accepted: []string{}}
		if x.Skip == "" {
			for i := range len(e) {
				for _, c := range Alphabet {
					if v := e[:i] + string(c) + e[i+1:]; bankiban.Validate(v) == nil {
						x.Accepted = append(x.Accepted, v)
					}
				}
			}
			if v := e[:len(e)-1]; bankiban.Validate(v) == nil {
				x.Accepted = append(x.Accepted, v)
			}
		}
		out = append(out, x)
	}
	b, err := json.MarshalIndent(map[string]any{"reference": reference, "examples": out}, "", " ")
	if err == nil {
		dir := filepath.Join(os.Args[1], "jbub-banking")
		if err = os.MkdirAll(dir, 0o750); err == nil {
			err = os.WriteFile(filepath.Join(dir, "iban.json"), append(b, '\n'), 0o600)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
