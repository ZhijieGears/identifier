package ops

import "github.com/ZhijieGears/identifier/v3/gen"

// PRADO ESP-AO-04001: since June 2009 the passport number is three letters and six digits.
func esTravelDocument(v string) (travelDoc, gen.ValueProblem) {
	if len(v) != 9 {
		return travelDoc{}, ProblemLength
	}
	for i := range 3 {
		if v[i] < 'A' || v[i] > 'Z' {
			return travelDoc{}, ProblemCharset
		}
	}
	if !allDigits(v[3:]) {
		return travelDoc{}, ProblemCharset
	}
	return travelDoc{scheme: TravelEsPassport, number: v}, ""
}
