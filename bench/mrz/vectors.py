# Writes what mrz 0.6.2 (https://github.com/Arg0s1080/mrz, GPL-3.0, run apart and never part of the Gear) says of
# the values of tests/cases/mrz.json, as the vectors tests/sources/mrz/mrz.json that the Gear's tests compare with.
# mrz reads the zone as ICAO 9303 prints it, so each value is given as the contract prepares it (the case's
# normalized, where the case has one); its checker is chosen by the lines' count and length and the document code (a
# visa, V, of 44 or 36 characters is MRV-A or MRV-B). Run from bench/:
#   uv run --no-project --with mrz==0.6.2 python -I mrz/vectors.py ..
import json
import os
import platform
import sys

from mrz.checker.mrva import MRVACodeChecker
from mrz.checker.mrvb import MRVBCodeChecker
from mrz.checker.td1 import TD1CodeChecker
from mrz.checker.td2 import TD2CodeChecker
from mrz.checker.td3 import TD3CodeChecker

root = sys.argv[1]


def checker(zone):
    lines = zone.split('\n')
    visa = zone.startswith('V')
    match len(lines), len(lines[0]):
        case 3, 30:
            return TD1CodeChecker
        case 2, 36:
            return MRVBCodeChecker if visa else TD2CodeChecker
        case 2, 44:
            return MRVACodeChecker if visa else TD3CodeChecker
    return None


def valid(zone):
    check = checker(zone)
    if check is None:
        return False
    try:
        return bool(check(zone))
    except Exception:  # mrz 0.6.2 raises on a zone of the wrong length or alphabet: it does not read it
        return False


with open(os.path.join(root, 'tests', 'cases', 'mrz.json')) as f:
    cases = json.load(f)['cases']
vectors = [{'value': c['value'], 'valid': valid(c.get('normalized', c['value']))} for c in cases]
reference = {'name': 'mrz', 'version': '0.6.2',
             'runtime': platform.python_implementation() + ' ' + platform.python_version(),
             'settings': 'bool of mrz.checker TD1CodeChecker, TD2CodeChecker, TD3CodeChecker, MRVACodeChecker or '
                         'MRVBCodeChecker, expiry not checked, on the case\'s normalized zone or else its value'}
out_dir = os.path.join(root, 'tests', 'sources', 'mrz')
os.makedirs(out_dir, exist_ok=True)
with open(os.path.join(out_dir, 'mrz.json'), 'w') as f:
    json.dump({'reference': reference, 'vectors': vectors}, f, indent=1, ensure_ascii=False)
    f.write('\n')
