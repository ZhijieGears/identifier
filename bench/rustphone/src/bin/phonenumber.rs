use phonenumber::{Mode, Type, country};
use rustphone::{Counting, answer, run};

#[global_allocator]
static A: Counting = Counting;

fn typ(t: Type) -> &'static str {
    match t {
        Type::FixedLine => "fixed_line",
        Type::Mobile => "mobile",
        Type::FixedLineOrMobile => "fixed_line_or_mobile",
        Type::TollFree => "toll_free",
        Type::PremiumRate => "premium_rate",
        Type::SharedCost => "shared_cost",
        Type::Voip => "voip",
        Type::PersonalNumber => "personal_number",
        Type::Pager => "pager",
        Type::Uan => "uan",
        Type::Voicemail => "voicemail",
        _ => "",
    }
}

fn main() {
    run(|c, value| {
        let id = c.and_then(|c| c.parse::<country::Id>().ok());
        let Ok(n) = phonenumber::parse(id, value) else { return "invalid".into() };
        if !phonenumber::is_valid(&n) {
            return "invalid".into();
        }
        let r = n.country().id().map(|i| i.as_ref().to_string()).unwrap_or_default();
        answer(
            &n.format().mode(Mode::E164).to_string(),
            &n.format().mode(Mode::International).to_string(),
            &n.format().mode(Mode::National).to_string(),
            &n.format().mode(Mode::Rfc3966).to_string(),
            typ(n.number_type(&phonenumber::metadata::DATABASE)),
            &r,
        )
    });
}
