package ops

import (
	"strings"
	"time"

	"github.com/ZhijieGears/identifier/gen"
	"golang.org/x/text/language"
)

// Province-level codes of GB/T 2260, and 81, 82 and 83 of the residence permits for Hong Kong, Macao
// and Taiwan residents. A switch and a hand-checked date, not a map and time.Parse: bench/lang measured
// that version at about twice the time per value (0.25 against 0.12 µs in batches of 1000).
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
		r.Scheme = gen.NewOptString(PersonalCnResidencePermit)
	} else {
		r.Scheme = gen.NewOptString(PersonalCnResidentID)
	}
	return r
}

// The province where a foreign permanent resident card is applied for is on the mainland: not Taiwan (71)
// nor the codes 81 to 83 of the residence permits.
func cnApplicationProvince(a, b byte) bool { return cnProvince(a, b) && a != '7' && a != '8' }

func isoCountry(code string) string {
	r, err := language.ParseRegion(code)
	if err != nil || !countryAssigned(r.String()) {
		return ""
	}
	if a3 := r.ISO3(); allDigits(code) || a3 == code {
		return a3
	}
	return ""
}

func CnPermanentResident(value string, today time.Time) gen.PersonalIdResult {
	r := gen.PersonalIdResult{Value: value, Problems: []gen.ValueProblem{}}
	v := []byte(strings.TrimSpace(value))
	if v[17] == 'x' {
		v[17] = 'X'
	}
	if !allDigits(string(v[:17])) || !(isDigit(v[17]) || v[17] == 'X') {
		r.Problems = []gen.ValueProblem{ProblemCharset}
		return r
	}
	var ps problems
	if !cnApplicationProvince(v[1], v[2]) {
		ps.add(ProblemRegionCode)
	}
	nationality := isoCountry(string(v[3:6]))
	if nationality == "" {
		ps.add(ProblemCountry)
	}
	y, m, d := decimal(v[6:10]), decimal(v[10:12]), decimal(v[12:14])
	ty, tm, td := today.Date()
	if m < 1 || m > 12 || d < 1 || d > daysIn(y, m) || y < 1800 || y*10000+m*100+d > ty*10000+int(tm)*100+td {
		ps.add(ProblemBirthDate)
	}
	if idCheckChar(v) != v[17] {
		ps.add(ProblemChecksum)
	}
	if len(ps) > 0 {
		r.Problems = ps
		return r
	}
	r.Valid = true
	r.Normalized = gen.NewOptString(string(v))
	r.Scheme = gen.NewOptString(PersonalCnForeignPermanentResident)
	r.RegionCode = gen.NewOptString(string(v[1:3]))
	r.Nationality = gen.NewOptString(nationality)
	r.BirthDate = gen.NewOptDate(time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC))
	return r
}

// National Immigration Administration, notice of 2023-10-13 on the new card: the 15-character number of
// the earlier cards ends in a check digit whose algorithm it does not publish.
func CnPermanentResident15(value string) gen.PersonalIdResult {
	r := gen.PersonalIdResult{Value: value, Problems: []gen.ValueProblem{}}
	v := strings.ToUpper(strings.TrimSpace(value))
	if !isLetter(v[1]) || !isLetter(v[2]) || !allDigits(v[3:]) {
		r.Problems = []gen.ValueProblem{ProblemCharset}
		return r
	}
	var ps problems
	nationality := isoCountry(v[:3])
	if nationality == "" {
		ps.add(ProblemCountry)
	}
	if !cnApplicationProvince(v[3], v[4]) {
		ps.add(ProblemRegionCode)
	}
	yy, m, d := decimal([]byte(v[7:9])), decimal([]byte(v[9:11])), decimal([]byte(v[11:13]))
	if m < 1 || m > 12 || d < 1 || d > max(daysIn(1900+yy, m), daysIn(2000+yy, m)) {
		ps.add(ProblemBirthDate)
	}
	if len(ps) > 0 {
		r.Problems = ps
		return r
	}
	r.Valid = true
	r.Normalized = gen.NewOptString(v)
	r.Scheme = gen.NewOptString(PersonalCnForeignPermanentResident15)
	r.RegionCode = gen.NewOptString(v[3:7])
	r.Nationality = gen.NewOptString(nationality)
	return r
}
