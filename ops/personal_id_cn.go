package ops

import (
	"strings"
	"time"

	"github.com/ZhijieGears/identifier/gen"
)

// cnProvince reports whether two digits are a province-level code that can start a resident ID
// number (GB/T 2260), or 81, 82 and 83, used by residence permits for Hong Kong, Macao and Taiwan
// residents. A switch, not a map: bench/lang measured the map and time.Parse version at about twice
// the time per value (0.25 against 0.12 µs in batches of 1000).
func cnProvince(a, b byte) bool {
	switch string([]byte{a, b}) {
	case "11", "12", "13", "14", "15", "21", "22", "23", "31", "32", "33", "34", "35", "36", "37",
		"41", "42", "43", "44", "45", "46", "50", "51", "52", "53", "54", "61", "62", "63", "64", "65",
		"71", "81", "82", "83":
		return true
	}
	return false
}

var idWeights = [17]int{7, 9, 10, 5, 8, 4, 2, 1, 6, 3, 7, 9, 10, 5, 8, 4, 2}

const idCheckChars = "10X98765432"

func idCheckChar(body []byte) byte {
	sum := 0
	for i := 0; i < 17; i++ {
		sum += int(body[i]-'0') * idWeights[i]
	}
	return idCheckChars[sum%11]
}

func decimal(s []byte) int {
	n := 0
	for _, c := range s {
		n = n*10 + int(c-'0')
	}
	return n
}

func daysIn(y, m int) int {
	switch m {
	case 4, 6, 9, 11:
		return 30
	case 2:
		if y%4 == 0 && (y%100 != 0 || y%400 == 0) {
			return 29
		}
		return 28
	}
	return 31
}

// CnResidentID checks an 18-digit resident ID number or a 15-digit one issued before 1999, which is
// converted to 18 digits.
func CnResidentID(value string, today time.Time) gen.PersonalIdResult {
	r := gen.PersonalIdResult{Value: value, Problems: []gen.ValueProblem{}}
	v := strings.TrimSpace(value)
	var ps problems
	switch {
	case v == "":
		ps.add(ProblemEmpty)
	case len(v) != 18 && len(v) != 15:
		ps.add(ProblemLength)
	case len(v) == 15 && !allDigits(v), len(v) == 18 && (!allDigits(v[:17]) || !(allDigits(v[17:]) || v[17]|0x20 == 'x')):
		ps.add(ProblemCharset)
	}
	if len(ps) > 0 {
		r.Problems = ps
		return r
	}
	from15 := len(v) == 15
	var full [18]byte
	if from15 {
		copy(full[:], v[:6])
		copy(full[6:], "19")
		copy(full[8:], v[6:])
		full[17] = idCheckChar(full[:])
	} else {
		copy(full[:], v)
		if full[17] == 'x' {
			full[17] = 'X'
		}
	}
	if !cnProvince(full[0], full[1]) {
		ps.add(ProblemRegionCode)
	}
	y, m, d := decimal(full[6:10]), decimal(full[10:12]), decimal(full[12:14])
	ty, tm, td := today.Date()
	if m < 1 || m > 12 || d < 1 || d > daysIn(y, m) || y < 1800 || y*10000+m*100+d > ty*10000+int(tm)*100+td {
		ps.add(ProblemBirthDate)
	}
	if !from15 && idCheckChar(full[:]) != full[17] {
		ps.add(ProblemChecksum)
	}
	if len(ps) > 0 {
		r.Problems = ps
		return r
	}
	n := string(full[:])
	r.Valid = true
	r.Normalized = gen.NewOptString(n)
	r.RegionCode = gen.NewOptString(n[:6])
	r.BirthDate = gen.NewOptDate(time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC))
	if (full[16]-'0')%2 == 1 {
		r.Gender = gen.NewOptPersonalIdResultGender(gen.PersonalIdResultGenderMale)
	} else {
		r.Gender = gen.NewOptPersonalIdResultGender(gen.PersonalIdResultGenderFemale)
	}
	r.From15Digits = gen.NewOptBool(from15)
	if full[0] == '8' {
		r.Scheme = gen.NewOptPersonalIdResultScheme(gen.PersonalIdResultSchemeCnResidencePermit)
	} else {
		r.Scheme = gen.NewOptPersonalIdResultScheme(gen.PersonalIdResultSchemeCnResidentID)
	}
	return r
}
