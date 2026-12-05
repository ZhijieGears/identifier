package compare

import (
	"strings"
	"testing"

	bankcountry "github.com/jbub/banking/country"
	bankiban "github.com/jbub/banking/iban"

	"github.com/ZhijieGears/identifier/v3/ops"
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

// jbubDiffers are the countries whose BBAN structure in jbub/banking v0.8.0 (country/data.go) differs from the
// registry's as schwifty 2026.11.4 extracted it: stricter in BH, BR, LC and PK (digits where the registry allows
// letters), looser in AE, BG, MU, TN and VG (letters where the registry has digits). The own check follows the
// registry there; the differences were read one by one from this test's output.
func jbubDiffers(country string) bool {
	switch country {
	case "AE", "BG", "BH", "BR", "LC", "MU", "PK", "TN", "VG":
		return true
	}
	return false
}

// TestIbanAgainstJbub compares the own check with jbub/banking v0.8.0, the reference, on the registry's examples
// and on every one-character change of them, for the countries jbub knows (it lacks ST and SV) and structures
// the same way.
func TestIbanAgainstJbub(t *testing.T) {
	const alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	n := 0
	for _, e := range registryExamples {
		if !ops.Iban(e).Valid {
			t.Errorf("%s: own rejects a registry example", e)
		}
		if !bankcountry.Exists(e[:2]) || jbubDiffers(e[:2]) {
			continue
		}
		for i := range len(e) {
			for _, c := range alphabet {
				v := e[:i] + string(c) + e[i+1:]
				if own, ref := ops.Iban(v).Valid, bankiban.Validate(v) == nil; own != ref {
					t.Errorf("%s: own %v, jbub/banking %v", v, own, ref)
				}
				n++
			}
		}
		if own, ref := ops.Iban(strings.TrimSuffix(e, e[len(e)-1:])).Valid, false; own != ref {
			t.Errorf("%s shortened: own accepts it", e)
		}
	}
	t.Logf("%d values compared", n)
}
