package ops

import (
	"math/rand/v2"
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/ZhijieGears/identifier/gen"
)

var refProvinces = map[string]bool{
	"11": true, "12": true, "13": true, "14": true, "15": true,
	"21": true, "22": true, "23": true,
	"31": true, "32": true, "33": true, "34": true, "35": true, "36": true, "37": true,
	"41": true, "42": true, "43": true, "44": true, "45": true, "46": true,
	"50": true, "51": true, "52": true, "53": true, "54": true,
	"61": true, "62": true, "63": true, "64": true, "65": true,
	"71": true, "81": true, "82": true, "83": true,
}

func refIDCheckChar(body string) byte {
	sum := 0
	for i := 0; i < 17; i++ {
		sum += int(body[i]-'0') * idWeights[i]
	}
	return idCheckChars[sum%11]
}

var refEarliestBirth = time.Date(1800, 1, 1, 0, 0, 0, 0, time.UTC)

// refCnResidentID is the reference for CnResidentID: map lookup and time.Parse, plain to read.
func refCnResidentID(value string, today time.Time) gen.PersonalIdResult {
	r := gen.PersonalIdResult{Value: value, Problems: []gen.ValueProblem{}}
	v := compact(value, "")
	var ps problems
	switch {
	case v == "":
		ps.add(ProblemEmpty)
	case len(v) != 18 && len(v) != 15:
		ps.add(ProblemLength)
	case len(v) == 15 && !allDigits(v), len(v) == 18 && (!allDigits(v[:17]) || !(allDigits(v[17:]) || v[17] == 'X')):
		ps.add(ProblemCharset)
	}
	if len(ps) > 0 {
		r.Problems = ps
		return r
	}
	from15 := len(v) == 15
	full := v
	if from15 {
		body := v[:6] + "19" + v[6:]
		full = body + string(refIDCheckChar(body))
	}
	if !refProvinces[full[:2]] {
		ps.add(ProblemRegionCode)
	}
	birth, err := time.Parse("20060102", full[6:14])
	todayDate := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	if err != nil || birth.Before(refEarliestBirth) || birth.After(todayDate) {
		ps.add(ProblemBirthDate)
	}
	if !from15 && refIDCheckChar(full) != full[17] {
		ps.add(ProblemChecksum)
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

// TestCnResidentIDMatchesReference is the differential test against the reference: random values
// shaped like ID numbers, so most reach the region, date and checksum checks.
func TestCnResidentIDMatchesReference(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	today := time.Date(2026, 12, 4, 15, 0, 0, 0, time.UTC)
	prefixes := []string{"11", "44", "65", "71", "81", "83", "00", "10", "99"}
	digits := func(n int) string {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte('0' + rng.IntN(10))
		}
		return string(b)
	}
	date := func(century bool) string {
		y := 1790 + rng.IntN(250)
		s := strconv.Itoa(y)
		if !century {
			s = s[2:]
		}
		return s + strconv.Itoa(100 + rng.IntN(14))[1:] + strconv.Itoa(100 + rng.IntN(33))[1:]
	}
	for i := range 300000 {
		var v string
		p := prefixes[rng.IntN(len(prefixes))]
		switch i % 6 {
		case 0, 1, 2:
			body := p + digits(4) + date(true) + digits(3)
			if rng.IntN(2) == 0 {
				v = body + string(refIDCheckChar(body))
			} else {
				v = body + string("0123456789X"[rng.IntN(11)])
			}
		case 3:
			v = p + digits(4) + date(false) + digits(3)
		case 4:
			v = digits(rng.IntN(20))
		default:
			v = " " + p + digits(4) + date(true) + digits(4) + "x "[rng.IntN(2):]
		}
		if got, want := CnResidentID(v, today), refCnResidentID(v, today); !reflect.DeepEqual(got, want) {
			t.Fatalf("%q:\n got  %+v\n want %+v", v, got, want)
		}
	}
}
