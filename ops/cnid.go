package ops

import (
	"time"

	"github.com/ZhijieGears/identifier/gen"
)

// Province-level codes that can start a resident ID number (GB/T 2260), plus
// 81, 82 and 83, used by residence permits for Hong Kong, Macao and Taiwan residents.
var provinces = map[string]bool{
	"11": true, "12": true, "13": true, "14": true, "15": true,
	"21": true, "22": true, "23": true,
	"31": true, "32": true, "33": true, "34": true, "35": true, "36": true, "37": true,
	"41": true, "42": true, "43": true, "44": true, "45": true, "46": true,
	"50": true, "51": true, "52": true, "53": true, "54": true,
	"61": true, "62": true, "63": true, "64": true, "65": true,
	"71": true, "81": true, "82": true, "83": true,
}

var idWeights = [17]int{7, 9, 10, 5, 8, 4, 2, 1, 6, 3, 7, 9, 10, 5, 8, 4, 2}

const idCheckChars = "10X98765432"

func idCheckChar(body string) byte {
	sum := 0
	for i := 0; i < 17; i++ {
		sum += int(body[i]-'0') * idWeights[i]
	}
	return idCheckChars[sum%11]
}

var earliestBirth = time.Date(1800, 1, 1, 0, 0, 0, 0, time.UTC)

func CnResidentID(value string, today time.Time) gen.PersonalIdResult {
	r := gen.PersonalIdResult{Value: value, Problems: []gen.ValueProblem{}}
	v := compact(value, "")
	var ps problems
	switch {
	case v == "":
		ps.add(gen.ValueProblemEmpty)
	case len(v) != 18 && len(v) != 15:
		ps.add(gen.ValueProblemLength)
	case len(v) == 15 && !allDigits(v), len(v) == 18 && (!allDigits(v[:17]) || !(allDigits(v[17:]) || v[17] == 'X')):
		ps.add(gen.ValueProblemCharset)
	}
	if len(ps) > 0 {
		r.Problems = ps
		return r
	}
	from15 := len(v) == 15
	full := v
	if from15 {
		body := v[:6] + "19" + v[6:]
		full = body + string(idCheckChar(body))
	}
	if !provinces[full[:2]] {
		ps.add(gen.ValueProblemRegionCode)
	}
	birth, err := time.Parse("20060102", full[6:14])
	todayDate := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	if err != nil || birth.Before(earliestBirth) || birth.After(todayDate) {
		ps.add(gen.ValueProblemBirthDate)
	}
	if !from15 && idCheckChar(full) != full[17] {
		ps.add(gen.ValueProblemChecksum)
	}
	if len(ps) > 0 {
		r.Problems = ps
		return r
	}
	r.Valid = true
	r.Normalized = gen.NewOptString(full)
	r.RegionCode = gen.NewOptString(full[:6])
	r.BirthDate = gen.NewOptDate(birth)
	if (full[16]-'0')%2 == 1 {
		r.Gender = gen.NewOptPersonalIdResultGender(gen.PersonalIdResultGenderMale)
	} else {
		r.Gender = gen.NewOptPersonalIdResultGender(gen.PersonalIdResultGenderFemale)
	}
	r.From15Digits = gen.NewOptBool(from15)
	switch full[:2] {
	case "81", "82", "83":
		r.Scheme = gen.NewOptPersonalIdResultScheme(gen.PersonalIdResultSchemeCnResidencePermit)
	default:
		r.Scheme = gen.NewOptPersonalIdResultScheme(gen.PersonalIdResultSchemeCnResidentID)
	}
	return r
}
