# Writes what python-stdnum 2.2 (https://github.com/arthurdejong/python-stdnum) says of the values of the case files
# it covers, as the vectors tests/sources/python-stdnum/<file> that the Gear's tests compare with. Run from bench/:
#   uv run --no-project --with python-stdnum==2.2 python -I stdnum/vectors.py ..
import json
import os
import platform
import sys

import stdnum
from stdnum import imei, isbn, isin, lei
from stdnum.es import dni, nie, nif

root = sys.argv[1]


def es(check):
    return lambda c: c.get('params', {}).get('country') == 'ES' and check(c['value'])


files = {
    'personal-id.json': es(lambda v: dni.is_valid(v) or nie.is_valid(v)),
    'business-id.json': es(nif.is_valid),
    'imei.json': lambda c: imei.is_valid(c['value']),
    'isbn.json': lambda c: isbn.is_valid(c['value']),
    'isin.json': lambda c: isin.is_valid(c['value']),
    'lei.json': lambda c: lei.is_valid(c['value']),
}
reference = {'name': 'python-stdnum', 'version': stdnum.__version__,
             'runtime': platform.python_implementation() + ' ' + platform.python_version(),
             'settings': 'is_valid of stdnum.imei, isbn, isin, lei and stdnum.es.dni, nie (personal-id), nif (business-id)'}
out_dir = os.path.join(root, 'tests', 'sources', 'python-stdnum')
os.makedirs(out_dir, exist_ok=True)
for name, valid in files.items():
    with open(os.path.join(root, 'tests', 'cases', name)) as f:
        cases = json.load(f)['cases']
    if name in ('personal-id.json', 'business-id.json'):
        cases = [c for c in cases if c['params']['country'] == 'ES']
    vectors = [dict(**({'params': c['params']} if 'params' in c else {}), value=c['value'], valid=bool(valid(c)))
               for c in cases]
    with open(os.path.join(out_dir, name), 'w') as f:
        json.dump({'reference': reference, 'vectors': vectors}, f, indent=1, ensure_ascii=False)
        f.write('\n')
