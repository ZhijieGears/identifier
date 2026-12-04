package ops

import "github.com/ZhijieGears/identifier/gen"

func s10Check(serial string) byte {
	weights := [8]int{8, 6, 4, 2, 3, 5, 9, 7}
	sum := 0
	for i := 0; i < 8; i++ {
		sum += weights[i] * int(serial[i]-'0')
	}
	switch c := 11 - sum%11; c {
	case 10:
		return '0'
	case 11:
		return '5'
	default:
		return byte('0' + c)
	}
}

func letters(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 'A' || s[i] > 'Z' {
			return false
		}
	}
	return true
}

// Waybill checks a UPU S10 item identifier (13 characters, starting with letters) or an IATA air waybill
// number (11 digits); the first character tells which.
func Waybill(value string) gen.WaybillResult {
	r := gen.WaybillResult{Value: value}
	v := compact(value, " -")
	var ps problems
	s10 := v != "" && v[0] >= 'A' && v[0] <= 'Z'
	switch {
	case v == "":
		ps.add(ProblemEmpty)
	case s10 && len(v) != 13, !s10 && len(v) != 11:
		ps.add(ProblemLength)
	case s10 && (!letters(v[:2]) || !allDigits(v[2:11]) || !letters(v[11:])), !s10 && !allDigits(v):
		ps.add(ProblemCharset)
	case s10 && s10Check(v[2:10]) != v[10]:
		ps.add(ProblemChecksum)
	case s10 && !countryAssigned(v[11:]):
		ps.add(ProblemCountry)
	case !s10 && awbCheck(v[3:10]) != v[10]:
		ps.add(ProblemChecksum)
	}
	r.Normalized, r.Problems, r.Valid = result(v, ps)
	if !r.Valid {
		return r
	}
	if s10 {
		r.Scheme = gen.NewOptWaybillResultScheme(gen.WaybillResultSchemeUpuS10)
		r.ServiceIndicator = gen.NewOptString(v[:2])
		r.Serial = gen.NewOptString(v[2:10])
		r.Country = gen.NewOptString(v[11:])
	} else {
		r.Scheme = gen.NewOptWaybillResultScheme(gen.WaybillResultSchemeIataAwb)
		r.AirlinePrefix = gen.NewOptString(v[:3])
		r.Serial = gen.NewOptString(v[3:])
	}
	return r
}

// awbCheck is the air waybill check digit: the first seven serial digits modulo 7.
func awbCheck(seven string) byte {
	n := 0
	for i := 0; i < 7; i++ {
		n = (n*10 + int(seven[i]-'0')) % 7
	}
	return byte('0' + n)
}
