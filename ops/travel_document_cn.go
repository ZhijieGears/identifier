package ops

import "github.com/ZhijieGears/identifier/v3/gen"

// National Immigration Administration, 出入境证件简明手册 (2019): the second character of the e-passport
// numbers since April 2017 and of the Hong Kong and Macao permit numbers since December 2018 is a
// letter used in order, I and O excepted.
func cnSerialLetter(c byte) bool { return c >= 'A' && c <= 'Z' && c != 'I' && c != 'O' }

func cnTravelDocument(v string) (travelDoc, gen.ValueProblem) {
	switch len(v) {
	case 8, 10:
		if isLetter(v[0]) {
			return travelDoc{}, ProblemLength
		}
		if !allDigits(v) {
			return travelDoc{}, ProblemCharset
		}
		d := travelDoc{scheme: TravelCnTaiwanResidentPermit, number: v[:8]}
		if len(v) == 10 {
			d.count, d.hasCount = decimal([]byte(v[8:])), true
		}
		return d, ""
	case 9, 11:
	default:
		return travelDoc{}, ProblemLength
	}
	region := ""
	switch v[0] {
	case 'H':
		region = "HK"
	case 'M':
		region = "MO"
	}
	if len(v) == 11 {
		if region == "" || !allDigits(v[1:]) {
			return travelDoc{}, ProblemCharset
		}
		return travelDoc{
			scheme: TravelCnHomeReturnPermit, number: v[:9], region: region,
			count: decimal([]byte(v[9:])), hasCount: true,
		}, ""
	}
	eight := allDigits(v[1:])
	lettered := cnSerialLetter(v[1]) && allDigits(v[2:])
	switch {
	case v[0] == 'E' && (eight || lettered):
		return travelDoc{scheme: TravelCnPassport, number: v}, ""
	case v[0] == 'G' && eight:
		return travelDoc{scheme: TravelCnPassportG, number: v}, ""
	case v[0] == 'C' && (eight || lettered):
		return travelDoc{scheme: TravelCnHkMacaoPermit, number: v}, ""
	case v[0] == 'L' && eight:
		return travelDoc{scheme: TravelCnTaiwanPermit, number: v}, ""
	case v[0] == 'T' && eight:
		return travelDoc{scheme: TravelCnTaiwanPermitT, number: v}, ""
	case region != "" && eight:
		return travelDoc{scheme: TravelCnHomeReturnPermit, number: v, region: region}, ""
	case region != "" && v[1] == 'A' && allDigits(v[2:]):
		return travelDoc{scheme: TravelCnHomeReturnPermitForeign, number: v, region: region}, ""
	}
	return travelDoc{}, ProblemCharset
}
