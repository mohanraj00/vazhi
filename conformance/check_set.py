#!/usr/bin/env python3
"""Check the vector set against SPEC.md, with no implementation. README.md in this folder gives the rules."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import sys

sys.path.insert(0, str(Path(__file__).resolve().parent))
from run import HERE, SetError, input_bytes, inputs, load_json, load_vectors  # noqa: E402

# The tier vector names a vector of the set. The tier unit names a test function: <file>::<function>.
TIERS = ('vector', 'unit')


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


def load_map(path):
    """Give the entries of the requirement map."""
    try:
        data = load_json(path.read_text(encoding='utf-8'))
    except (OSError, ValueError) as error:
        raise SetError('%s: %s' % (path.name, error))
    if not isinstance(data, dict) or set(data) != {'version', 'requirements'} or type(data['version']) is not int \
            or data['version'] != 1 or not isinstance(data['requirements'], dict):
        raise SetError(path.name + ': the map must have the version 1 and an object of requirements')
    return data['requirements']


def is_text(value):
    return isinstance(value, str) and value.strip() != ''


def has_test(tier, test, vector_ids, base):
    """Find the vector or the test function. This does not show that a job runs the test."""
    if tier == 'vector':
        return test in vector_ids
    name, _, function = test.partition('::')
    path = base / name
    if Path(name).is_absolute() or '..' in Path(name).parts or not path.is_file() or not function.lower().startswith('test'):
        return False
    text = path.read_text(encoding='utf-8', errors='replace')
    return re.search(r'^[ \t]*(?:def|func) %s\(' % re.escape(function), text, flags=re.MULTILINE) is not None


def map_errors(entries, clauses, vector_ids, base):
    """Give the faults of the entries. An entry has a test and its fault, or a reason and its issue."""
    errors = []
    for clause, entry in entries.items():
        if clause not in clauses:
            errors.append('requirements.json: %s is not a clause of SPEC.md' % clause)
        members = set(entry) if isinstance(entry, dict) else set()
        if members == {'reason', 'issue'}:
            if not is_text(entry['reason']) or not is_text(entry['issue']) or not re.fullmatch('#[1-9][0-9]*', entry['issue']):
                errors.append('requirements.json: %s: an exception needs a reason and an issue, for example #12' % clause)
        elif members == {'tests', 'fault'}:
            if not is_text(entry['fault']):
                errors.append('requirements.json: %s: the fault must be a text' % clause)
            if not isinstance(entry['tests'], list) or not entry['tests']:
                errors.append('requirements.json: %s: tests must be an array of one or more tests' % clause)
                continue
            for test in entry['tests']:
                if not isinstance(test, dict) or set(test) != {'tier', 'test'} or test['tier'] not in TIERS or not is_text(test['test']):
                    errors.append('requirements.json: %s: a test needs a tier of %s and a test' % (clause, ', '.join(TIERS)))
                elif not has_test(test['tier'], test['test'], vector_ids, base):
                    errors.append('requirements.json: %s: the test %s does not exist' % (clause, test['test']))
        else:
            errors.append('requirements.json: %s: the members must be tests and fault, or reason and issue' % clause)
    return errors


def check(root, spec_path, complete):
    text = spec_path.read_text(encoding='utf-8')
    clauses = re.findall(r'^\*\*([A-Z]-[0-9]+)\.\*\*', text, flags=re.MULTILINE)
    reasons = spec_codes(text, 'X-9', 'X-10')
    warnings = spec_codes(text, 'X-10', 'N-1')
    vectors = load_vectors(root)
    by_id = {vector['id']: vector for vector in vectors}
    entries = load_map(spec_path.parent / 'tests' / 'requirements.json')
    errors = map_errors(entries, clauses, by_id, spec_path.parent)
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
    missing = {'clauses_without_test': [x for x in clauses if x not in cited and x not in entries],
               'reason_codes_without_refusal': [x for x in reasons if x not in refused],
               'warning_codes_without_vector': [x for x in warnings if x not in warned]}
    if complete:
        errors += ['%s: %s' % (name, ', '.join(values)) for name, values in missing.items() if values]
    # An entry replaces the citations of the vectors for its clause.
    mapped = [entries[x] for x in clauses if x in entries]
    with_tests = sum(isinstance(entry, dict) and 'tests' in entry for entry in mapped)
    requirements = {'total': len(clauses), 'cited_only': sum(x in cited and x not in entries for x in clauses),
                    'with_test_entry': with_tests, 'exceptions': len(mapped) - with_tests}
    folders = {}
    for vector in vectors:
        folders[vector['folder']] = folders.get(vector['folder'], 0) + 1
    return {'passed': not errors, 'vectors': len(vectors), 'by_folder': folders, 'requirements': requirements,
            **missing, 'errors': errors,
            'scope': 'The form of the set, and the citation, the test or the exception of each clause. It does not show '
                     'that a test observes its clause. No result of an implementation.'}


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--set', default=str(HERE), help='the folder of the vector set')
    parser.add_argument('--spec', default=str(HERE.parent / 'SPEC.md'), help='the specification file')
    parser.add_argument('--complete', action='store_true',
                        help='fail if a clause has no vector and no entry in the map, or if a code has no vector')
    args = parser.parse_args(argv)
    try:
        report = check(Path(args.set), Path(args.spec), args.complete)
    except (SetError, OSError, IndexError) as error:
        report = {'passed': False, 'errors': [str(error)]}
    print(json.dumps(report, indent=2))
    return 0 if report['passed'] else 1


if __name__ == '__main__':
    sys.exit(main())
