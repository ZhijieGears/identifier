use std::str::FromStr;

use rlibphonenumber::{PHONE_NUMBER_UTIL, PhoneNumberFormat, PhoneNumberType, enums::Region};
use rustphone::{Counting, answer, run};

#[global_allocator]
static A: Counting = Counting;

fn typ(t: PhoneNumberType) -> &'static str {
    match t {
        PhoneNumberType::FixedLine => "fixed_line",
        PhoneNumberType::Mobile => "mobile",
        PhoneNumberType::FixedLineOrMobile => "fixed_line_or_mobile",
        PhoneNumberType::TollFree => "toll_free",
        PhoneNumberType::PremiumRate => "premium_rate",
        PhoneNumberType::SharedCost => "shared_cost",
        PhoneNumberType::VoIP => "voip",
        PhoneNumberType::PersonalNumber => "personal_number",
        PhoneNumberType::Pager => "pager",
        PhoneNumberType::UAN => "uan",
        PhoneNumberType::VoiceMail => "voicemail",
        _ => "",
    }
}

fn main() {
    run(|country, value| {
        let region = country.and_then(|c| Region::from_str(c).ok());
        let Ok(n) = PHONE_NUMBER_UTIL.parse(value, region) else { return "invalid".into() };
        if !n.is_valid() {
            return "invalid".into();
        }
        let r = n.get_region_code().map(|r| r.to_string()).unwrap_or_default();
        let r = if r == "001" { String::new() } else { r };
        answer(
            &n.format_as(PhoneNumberFormat::E164),
            &n.format_as(PhoneNumberFormat::International),
            &n.format_as(PhoneNumberFormat::National),
            &n.format_as(PhoneNumberFormat::RFC3966),
            typ(n.get_type()),
            &r,
        )
    });
}
