#!/usr/bin/env python3
"""Check the vector set against SPEC.md, with no implementation. README.md in this folder gives the rules."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import sys

sys.path.insert(0, str(Path(__file__).resolve().parent))
from run import HERE, SetError, input_bytes, inputs, load_vectors  # noqa: E402


def spec_codes(text, start, end):
    """Give the codes in the first column of the table between two clauses."""
    table = text.split('**%s.**' % start, 1)[1].split('**%s.**' % end, 1)[0]
    return re.findall(r'^\| `([a-z-]+)` \|', table, flags=re.MULTILINE)


def warning_codes(expected):
    """Give the warning codes of a result: the warnings (X-2) and the warning changes of compare (V-7)."""
    codes = []
    for name in ('warnings', 'warning_changes'):
        warnings = expected.get(name)
        codes += [x.get('code') for x in warnings if isinstance(x, dict)] if isinstance(warnings, list) else []
    return codes


def check(root, spec_path, complete):
    text = spec_path.read_text(encoding='utf-8')
    clauses = re.findall(r'^\*\*([A-Z]-[0-9]+)\.\*\*', text, flags=re.MULTILINE)
    reasons = spec_codes(text, 'X-9', 'X-10')
    warnings = spec_codes(text, 'X-10', 'N-1')
    vectors = load_vectors(root)
    by_id = {vector['id']: vector for vector in vectors}
    errors = []
    for vector in vectors:
        name, expected = vector['id'], vector['expected']
        digests = {}
        for part in inputs(vector):
            try:
                digests[part] = 'sha256:' + hashlib.sha256(input_bytes(vector[part], root)).hexdigest()
            except SetError as error:
                errors.append('%s: %s: %s' % (name, part, error))
        errors += ['%s: %s is not a clause of SPEC.md' % (name, x) for x in vector['clauses'] if x not in clauses]
        errors += ['%s: %s is not a warning code of X-10' % (name, x) for x in warning_codes(expected) if x not in warnings]
        if expected['status'] == 'refused':
            pair = by_id.get(vector['pair'])
            if expected.get('reason') not in reasons:
                errors.append('%s: %s is not a reason code of X-9' % (name, expected.get('reason')))
            if pair is None or pair['expected']['status'] != 'ok' or pair['operation'] != vector['operation']:
                errors.append('%s: the pair must be a vector of the same operation with the status ok' % name)
        elif vector['operation'] == 'rank':
            # D-5: the receipt of rank has the digests of the two files of the call.
            receipt = expected.get('receipt') if isinstance(expected.get('receipt'), dict) else {}
            if [receipt.get('graph'), receipt.get('table')] != [digests.get('graph'), digests.get('table')]:
                errors.append('%s: the digests of the receipt are not the digests of the inputs' % name)
        elif vector['operation'] == 'compare':
            # V-11: the members a and b have the digests of the files of the two versions.
            versions = [expected.get(x) if isinstance(expected.get(x), dict) else {} for x in ('a', 'b')]
            found = [[v.get('graph'), v.get('table')] for v in versions]
            wanted = [[digests.get('graph_' + x), digests.get('table_' + x)] for x in ('a', 'b')]
            if found != wanted:
                errors.append('%s: the digests of a and b are not the digests of the inputs' % name)
    cited = {clause for vector in vectors for clause in vector['clauses']}
    refused = {vector['expected'].get('reason') for vector in vectors}
    warned = {code for vector in vectors for code in warning_codes(vector['expected'])}
    missing = {'clauses_without_vector': [x for x in clauses if x not in cited],
               'reason_codes_without_refusal': [x for x in reasons if x not in refused],
               'warning_codes_without_vector': [x for x in warnings if x not in warned]}
    if complete:
        errors += ['%s: %s' % (name, ', '.join(values)) for name, values in missing.items() if values]
    folders = {}
    for vector in vectors:
        folders[vector['folder']] = folders.get(vector['folder'], 0) + 1
    return {'passed': not errors, 'vectors': len(vectors), 'by_folder': folders, **missing, 'errors': errors,
            'scope': 'The form of the set and its cover of SPEC.md only. No result of an implementation.'}


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--set', default=str(HERE), help='the folder of the vector set')
    parser.add_argument('--spec', default=str(HERE.parent / 'SPEC.md'), help='the specification file')
    parser.add_argument('--complete', action='store_true',
                        help='fail if a clause, a reason code or a warning code has no vector')
    args = parser.parse_args(argv)
    try:
        report = check(Path(args.set), Path(args.spec), args.complete)
    except (SetError, OSError, IndexError) as error:
        report = {'passed': False, 'errors': [str(error)]}
    print(json.dumps(report, indent=2))
    return 0 if report['passed'] else 1


if __name__ == '__main__':
    sys.exit(main())
