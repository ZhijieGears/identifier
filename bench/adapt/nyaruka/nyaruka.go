package nyaruka

import (
	"github.com/nyaruka/phonenumbers"

	"github.com/ZhijieGears/identifier/v3/bench/adapt/value"
)

var Prepare = value.Prepare

var types = map[phonenumbers.PhoneNumberType]string{
	phonenumbers.FIXED_LINE: "fixed_line", phonenumbers.MOBILE: "mobile",
	phonenumbers.FIXED_LINE_OR_MOBILE: "fixed_line_or_mobile", phonenumbers.TOLL_FREE: "toll_free",
	phonenumbers.PREMIUM_RATE: "premium_rate", phonenumbers.SHARED_COST: "shared_cost", phonenumbers.VOIP: "voip",
	phonenumbers.PERSONAL_NUMBER: "personal_number", phonenumbers.PAGER: "pager", phonenumbers.UAN: "uan",
	phonenumbers.VOICEMAIL: "voicemail",
}

// Run answers as the Gear does; libphonenumber v9.0.45's region 001 (non-geographic entities) is no country.
func Run(in any) any {
	v := value.Of(in)
	n, err := phonenumbers.Parse(v.Value, v.Country)
	if err != nil || !phonenumbers.IsValidNumber(n) {
		return "invalid"
	}
	region := phonenumbers.GetRegionCodeForNumber(n)
	if region == "001" {
		region = ""
	}
	return value.Phone(phonenumbers.Format(n, phonenumbers.E164), phonenumbers.Format(n, phonenumbers.INTERNATIONAL),
		phonenumbers.Format(n, phonenumbers.NATIONAL), phonenumbers.Format(n, phonenumbers.RFC3966),
		types[phonenumbers.GetNumberType(n)], region)
}
