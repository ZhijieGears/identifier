# Writes what phonenumbers 9.0.45 (https://github.com/daviddrysdale/python-phonenumbers, the Python port of
# libphonenumber v9.0.45 with the same PhoneNumberMetadata.xml) says of phone numbers, as the vectors
# tests/sources/python-phonenumbers/phone.json that the Gear's tests compare with: the values of tests/cases/phone.json,
# then every example number of every territory written the ways people write it (national, international, E.164 read
# in another country, RFC 3966, after another country's international prefix, the national number with and without its
# calling code) and one digit short and long. Run from bench/:
#   uv run --no-project --with phonenumbers==9.0.45 python -I phonenumbers/vectors.py ..
import json
import os
import platform
import sys

import phonenumbers as pn
from phonenumbers import NumberParseException, PhoneNumberFormat, PhoneNumberType, ValidationResult

root = sys.argv[1]

types = {
    PhoneNumberType.FIXED_LINE: 'fixed_line', PhoneNumberType.MOBILE: 'mobile',
    PhoneNumberType.FIXED_LINE_OR_MOBILE: 'fixed_line_or_mobile', PhoneNumberType.TOLL_FREE: 'toll_free',
    PhoneNumberType.PREMIUM_RATE: 'premium_rate', PhoneNumberType.SHARED_COST: 'shared_cost',
    PhoneNumberType.VOIP: 'voip', PhoneNumberType.PERSONAL_NUMBER: 'personal_number', PhoneNumberType.PAGER: 'pager',
    PhoneNumberType.UAN: 'uan', PhoneNumberType.VOICEMAIL: 'voicemail',
}

# NumberParseException's reasons (phonenumbers 9.0.45) as the contract's problems (contract/openapi.yaml, PhoneResult).
parse_problems = {
    NumberParseException.INVALID_COUNTRY_CODE: 'country',
    NumberParseException.NOT_A_NUMBER: 'format',
    NumberParseException.TOO_SHORT_AFTER_IDD: 'length',
    NumberParseException.TOO_SHORT_NSN: 'length',
    NumberParseException.TOO_LONG: 'length',
}


def check(value, country):
    if value.strip() == '':
        return {'valid': False, 'problems': ['empty']}
    try:
        n = pn.parse(value, country)
    except NumberParseException as e:
        return {'valid': False, 'problems': [parse_problems[e.error_type]]}
    if not pn.is_valid_number(n):
        possible = pn.is_possible_number_with_reason(n) == ValidationResult.IS_POSSIBLE
        return {'valid': False, 'problems': ['numbering_plan' if possible else 'length']}
    out = {
        'valid': True, 'problems': [],
        'normalized': pn.format_number(n, PhoneNumberFormat.E164),
        'international': pn.format_number(n, PhoneNumberFormat.INTERNATIONAL),
        'national': pn.format_number(n, PhoneNumberFormat.NATIONAL),
        'rfc3966': pn.format_number(n, PhoneNumberFormat.RFC3966),
        'country_calling_code': n.country_code,
        'national_number': pn.national_significant_number(n),
        'type': types[pn.number_type(n)],
    }
    if n.extension:
        out['extension'] = n.extension
    region = pn.region_code_for_number(n)
    if region and region != '001':
        out['country'] = region
    return out


with open(os.path.join(root, 'tests', 'cases', 'phone.json')) as f:
    cases = json.load(f)['cases']
inputs = [(c['value'], c.get('params', {}).get('country')) for c in cases]


def written(n, region):
    nsn = pn.national_significant_number(n)
    cc = str(n.country_code)
    national = pn.format_number(n, PhoneNumberFormat.NATIONAL)
    yield national, region
    yield pn.format_number(n, PhoneNumberFormat.INTERNATIONAL), None
    yield pn.format_number(n, PhoneNumberFormat.E164), 'US' if region != 'US' else 'CH'
    yield pn.format_number(n, PhoneNumberFormat.RFC3966), None
    for frm in ('US', 'CH', 'JP'):
        if frm != region:
            yield pn.format_out_of_country_calling_number(n, frm), frm
    yield nsn, region
    yield cc + nsn, region
    yield national[:-1], region
    yield national + '5', region
    yield '+' + cc + nsn[:-1], None
    yield '+' + cc + nsn + '5', None


regions = sorted(pn.SUPPORTED_REGIONS) + ['001:' + str(c) for c in sorted(pn.COUNTRY_CODES_FOR_NON_GEO_REGIONS)]
for r in regions:
    for t in sorted(types, key=lambda t: types[t]):
        if r.startswith('001:'):
            n = pn.example_number_for_non_geo_entity(int(r[4:]))
            if t != PhoneNumberType.FIXED_LINE:
                continue
            region = None
        else:
            n = pn.example_number_for_type(r, t)
            region = r
        if n is None:
            continue
        for value, country in written(n, region):
            inputs.append((value, country if country is not None else None))
seen = set()
vectors = []
for value, country in inputs:
    if (value, country) in seen or len(value) > 64:
        continue
    seen.add((value, country))
    v = dict(**({'params': {'country': country}} if country else {}), value=value)
    v.update(check(value, country))
    vectors.append(v)
out_dir = os.path.join(root, 'tests', 'sources', 'python-phonenumbers')
os.makedirs(out_dir, exist_ok=True)
with open(os.path.join(out_dir, 'phone.json'), 'w') as f:
    reference = {'name': 'phonenumbers', 'version': pn.__version__,
                 'runtime': platform.python_implementation() + ' ' + platform.python_version(),
                 'settings': 'parse, is_valid_number, is_possible_number_with_reason, format_number, number_type and region_code_for_number'}
    f.write('{"reference": ' + json.dumps(reference, ensure_ascii=False) + ', "vectors": [\n')
    f.write(',\n'.join(json.dumps(v, ensure_ascii=False) for v in vectors))
    f.write('\n]}\n')
