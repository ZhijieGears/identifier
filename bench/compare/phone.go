package compare

import (
	"path/filepath"
	"strings"
	"sync"

	"github.com/nyaruka/phonenumbers"
	ttacon "github.com/ttacon/libphonenumber"

	"github.com/ZhijieGears/identifier/v3/ops"

	"github.com/ZhijieGears/identifier/v3/bench/phonepack"
)

var phones = sync.OnceValue(func() *ops.Phones { return phonepack.Open(filepath.Join("..", "..")) })

func phoneAnswer(e164, intl, national, rfc3966, typ, country string) string {
	return strings.Join([]string{e164, intl, national, rfc3966, typ, country}, "|")
}

func phoneWant(c map[string]any) string {
	if v, _ := c["valid"].(bool); !v {
		return "invalid"
	}
	return phoneAnswer(str(c["normalized"]), str(c["international"]), str(c["national"]), str(c["rfc3966"]),
		str(c["type"]), str(c["country"]))
}

func ownPhone(in Input) string {
	r, err := ops.Phone(phones(), in.Country, in.Value)
	if err != nil {
		panic(err)
	}
	if !r.Valid {
		return "invalid"
	}
	return phoneAnswer(r.Normalized.Value, r.International.Value, r.National.Value, r.Rfc3966.Value, r.Type.Value,
		r.Country.Value)
}

var nyarukaTypes = map[phonenumbers.PhoneNumberType]string{
	phonenumbers.FIXED_LINE: "fixed_line", phonenumbers.MOBILE: "mobile",
	phonenumbers.FIXED_LINE_OR_MOBILE: "fixed_line_or_mobile", phonenumbers.TOLL_FREE: "toll_free",
	phonenumbers.PREMIUM_RATE: "premium_rate", phonenumbers.SHARED_COST: "shared_cost", phonenumbers.VOIP: "voip",
	phonenumbers.PERSONAL_NUMBER: "personal_number", phonenumbers.PAGER: "pager", phonenumbers.UAN: "uan",
	phonenumbers.VOICEMAIL: "voicemail",
}

func nyarukaPhone(in Input) string {
	n, err := phonenumbers.Parse(in.Value, in.Country)
	if err != nil || !phonenumbers.IsValidNumber(n) {
		return "invalid"
	}
	region := phonenumbers.GetRegionCodeForNumber(n)
	if region == "001" {
		region = ""
	}
	return phoneAnswer(phonenumbers.Format(n, phonenumbers.E164), phonenumbers.Format(n, phonenumbers.INTERNATIONAL),
		phonenumbers.Format(n, phonenumbers.NATIONAL), phonenumbers.Format(n, phonenumbers.RFC3966),
		nyarukaTypes[phonenumbers.GetNumberType(n)], region)
}

var ttaconTypes = map[ttacon.PhoneNumberType]string{
	ttacon.FIXED_LINE: "fixed_line", ttacon.MOBILE: "mobile", ttacon.FIXED_LINE_OR_MOBILE: "fixed_line_or_mobile",
	ttacon.TOLL_FREE: "toll_free", ttacon.PREMIUM_RATE: "premium_rate", ttacon.SHARED_COST: "shared_cost",
	ttacon.VOIP: "voip", ttacon.PERSONAL_NUMBER: "personal_number", ttacon.PAGER: "pager", ttacon.UAN: "uan",
	ttacon.VOICEMAIL: "voicemail",
}

func ttaconPhone(in Input) string {
	n, err := ttacon.Parse(in.Value, in.Country)
	if err != nil || !ttacon.IsValidNumber(n) {
		return "invalid"
	}
	region := ttacon.GetRegionCodeForNumber(n)
	if region == "001" {
		region = ""
	}
	return phoneAnswer(ttacon.Format(n, ttacon.E164), ttacon.Format(n, ttacon.INTERNATIONAL),
		ttacon.Format(n, ttacon.NATIONAL), ttacon.Format(n, ttacon.RFC3966), ttaconTypes[ttacon.GetNumberType(n)], region)
}

func init() { wants["phone.json"] = phoneWant }
