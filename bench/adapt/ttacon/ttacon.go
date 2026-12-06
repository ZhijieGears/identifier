package ttacon

import (
	"github.com/ttacon/libphonenumber"

	"github.com/ZhijieGears/identifier/v3/bench/adapt/value"
)

var Prepare = value.Prepare

var types = map[libphonenumber.PhoneNumberType]string{
	libphonenumber.FIXED_LINE: "fixed_line", libphonenumber.MOBILE: "mobile",
	libphonenumber.FIXED_LINE_OR_MOBILE: "fixed_line_or_mobile", libphonenumber.TOLL_FREE: "toll_free",
	libphonenumber.PREMIUM_RATE: "premium_rate", libphonenumber.SHARED_COST: "shared_cost",
	libphonenumber.VOIP: "voip", libphonenumber.PERSONAL_NUMBER: "personal_number", libphonenumber.PAGER: "pager",
	libphonenumber.UAN: "uan", libphonenumber.VOICEMAIL: "voicemail",
}

// Run answers as the Gear does; libphonenumber v9.0.45's region 001 (non-geographic entities) is no country.
func Run(in any) any {
	v := value.Of(in)
	n, err := libphonenumber.Parse(v.Value, v.Country)
	if err != nil || !libphonenumber.IsValidNumber(n) {
		return "invalid"
	}
	region := libphonenumber.GetRegionCodeForNumber(n)
	if region == "001" {
		region = ""
	}
	return value.Phone(libphonenumber.Format(n, libphonenumber.E164), libphonenumber.Format(n, libphonenumber.INTERNATIONAL),
		libphonenumber.Format(n, libphonenumber.NATIONAL), libphonenumber.Format(n, libphonenumber.RFC3966),
		types[libphonenumber.GetNumberType(n)], region)
}
