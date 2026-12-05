package ops

import (
	"strings"
	"unicode/utf8"
)

// GA 36-2018 table 2.
const cnProvinces = "京津冀晋蒙辽吉黑沪苏浙皖闽赣鲁豫鄂湘粤桂琼渝川贵云藏陕甘青宁新"

// GA 36-2018 5.10: the suffixes of special plates.
func cnSuffix(r rune) string {
	switch r {
	case '学':
		return PlateCnCoach
	case '警':
		return PlateCnPolice
	case '挂':
		return PlateCnTrailer
	case '港':
		return PlateCnHongKong
	case '澳':
		return PlateCnMacao
	case '试':
		return PlateCnTest
	case '超':
		return PlateCnOversize
	}
	return ""
}

// New energy serial letters: GA 36-2018 table 5 (large, last position) and table 6 as amended by
// amendment No. 2 (small, first position).
const (
	cnLargeElectric    = "DABCE"
	cnLargeNonElectric = "FGHJK"
	cnSmallElectric    = "DABCEPQRST"
	cnSmallNonElectric = "FGHJKLMN"
)

func serialLetter(c byte) bool { return c >= 'A' && c <= 'Z' && c != 'I' && c != 'O' }

// GA 36-2018 table 3: 4 or 5 characters, at most two letters, never I or O.
func cnSerial(s string) bool {
	letters := 0
	for i := 0; i < len(s); i++ {
		switch {
		case digit(s[i]):
		case serialLetter(s[i]):
			letters++
		default:
			return false
		}
	}
	return letters <= 2
}

func cnPlate(v string) (scheme, region, authority, serial, energy string, ps problems) {
	first, size := utf8.DecodeRuneInString(v)
	if !strings.ContainsRune(cnProvinces, first) {
		if first >= 0x80 {
			return "", "", "", "", "", problems{ProblemRegionCode}
		}
		return "", "", "", "", "", problems{ProblemCharset}
	}
	rest := v[size:]
	if rest == "" || rest[0] < 'A' || rest[0] > 'Z' {
		return "", "", "", "", "", problems{ProblemCharset}
	}
	region, authority, rest = string(first), rest[:1], rest[1:]
	last, lsize := utf8.DecodeLastRuneInString(rest)
	if s := cnSuffix(last); s != "" {
		serial = rest[:len(rest)-lsize]
		if len(serial) != 4 && len(serial) != 5 {
			return "", "", "", "", "", problems{ProblemLength}
		}
		if !cnSerial(serial) {
			return "", "", "", "", "", problems{ProblemCharset}
		}
		return s, region, authority, serial, "", nil
	}
	serial = rest
	switch len(serial) {
	case 5:
		if !cnSerial(serial) {
			return "", "", "", "", "", problems{ProblemCharset}
		}
		return PlateCnOrdinary, region, authority, serial, "", nil
	case 6:
		switch {
		case allDigits(serial[:5]) && strings.IndexByte(cnLargeElectric, serial[5]) >= 0:
			return PlateCnNewEnergyLarge, region, authority, serial, "electric", nil
		case allDigits(serial[:5]) && strings.IndexByte(cnLargeNonElectric, serial[5]) >= 0:
			return PlateCnNewEnergyLarge, region, authority, serial, "non_electric", nil
		case allDigits(serial[2:]) && (digit(serial[1]) || serialLetter(serial[1])):
			if strings.IndexByte(cnSmallElectric, serial[0]) >= 0 {
				return PlateCnNewEnergySmall, region, authority, serial, "electric", nil
			}
			if strings.IndexByte(cnSmallNonElectric, serial[0]) >= 0 {
				return PlateCnNewEnergySmall, region, authority, serial, "non_electric", nil
			}
		}
		return "", "", "", "", "", problems{ProblemCharset}
	}
	return "", "", "", "", "", problems{ProblemLength}
}
