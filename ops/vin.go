package ops

import "github.com/ZhijieGears/identifier/gen"

// ISO 3779 transliteration of VIN characters to numbers; I, O and Q are not used.
var vinValues = func() [256]int {
	var t [256]int
	for i := range t {
		t[i] = -1
	}
	for c := '0'; c <= '9'; c++ {
		t[c] = int(c - '0')
	}
	for i, c := range "ABCDEFGH" {
		t[c] = i + 1
	}
	for i, c := range "JKLMN" {
		t[c] = i + 1
	}
	t['P'] = 7
	t['R'] = 9
	for i, c := range "STUVWXYZ" {
		t[c] = i + 2
	}
	return t
}()

var vinWeights = [17]int{8, 7, 6, 5, 4, 3, 2, 10, 0, 9, 8, 7, 6, 5, 4, 3, 2}

// Vin checks a vehicle identification number. With requireCheckDigit the
// ninth character must be the ISO 3779 check digit.
func Vin(value string, requireCheckDigit bool) gen.VinResult {
	r := gen.VinResult{Value: value, Problems: []gen.ValueProblem{}}
	v := compact(value, "")
	var ps problems
	switch {
	case v == "":
		ps.add(gen.ValueProblemEmpty)
	case len(v) != 17:
		ps.add(gen.ValueProblemLength)
	default:
		sum := 0
		for i := 0; i < 17; i++ {
			n := vinValues[v[i]]
			if n < 0 {
				ps.add(gen.ValueProblemCharset)
				break
			}
			sum += n * vinWeights[i]
		}
		if len(ps) == 0 && requireCheckDigit {
			check := byte('0' + sum%11)
			if sum%11 == 10 {
				check = 'X'
			}
			if check != v[8] {
				ps.add(gen.ValueProblemChecksum)
			}
		}
	}
	if len(ps) > 0 {
		r.Problems = ps
		return r
	}
	r.Valid = true
	r.Normalized = gen.NewOptString(v)
	r.Wmi = gen.NewOptString(v[0:3])
	r.Vds = gen.NewOptString(v[3:9])
	r.Vis = gen.NewOptString(v[9:17])
	r.ModelYearCode = gen.NewOptString(v[9:10])
	return r
}
