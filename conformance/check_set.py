#!/usr/bin/env python3
"""Check the vector set against SPEC.md, with no implementation. README.md in this folder gives the rules."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import sys

sys.path.insert(0, str(Path(__file__).resolve().parent))
from run import HERE, SetError, input_bytes, inputs, load_json, load_vectors, parts  # noqa: E402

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


def clause_texts(text):
    """Give the normative text of each clause, with one space for each group of white space. The text of a clause ends
    at the next clause or heading. A paragraph that starts with Example or Note is not normative (SPEC.md, section 1)."""
    parts = re.split(r'^\*\*([A-Z]-[0-9]+)\.\*\*', text, flags=re.MULTILINE)
    texts = {}
    for clause, body in zip(parts[1::2], parts[2::2]):
        paragraphs = re.split(r'\n[ \t]*\n', re.split(r'^#', body, flags=re.MULTILINE)[0])
        normative = [x for x in paragraphs if not x.lstrip().startswith(('Example', 'Note'))]
        texts[clause] = ' '.join(' '.join(normative).split())
    return texts


def tests_errors(entry, vector_ids, base):
    errors = [] if is_text(entry['fault']) else ['the fault must be a text']
    if not isinstance(entry['tests'], list) or not entry['tests']:
        return errors + ['tests must be an array of one or more tests']
    for test in entry['tests']:
        if not isinstance(test, dict) or set(test) != {'tier', 'test'} or test['tier'] not in TIERS or not is_text(test['test']):
            errors.append('a test needs a tier of %s and a test' % ', '.join(TIERS))
        elif not has_test(test['tier'], test['test'], vector_ids, base):
            errors.append('the test %s does not exist' % test['test'])
    return errors


def single_duty_errors(duty, clause_text):
    if not isinstance(duty, dict) or set(duty) != {'party', 'text', 'reason'} or not all(is_text(x) for x in duty.values()):
        return ['a duty needs a party, a text and a reason']
    text = ' '.join(duty['text'].split())
    if text not in clause_text:
        return ['the text of the duty is not in the clause']
    if text == clause_text and len(re.findall(r'\b(?:MUST|SHOULD)\b', clause_text)) > 1:
        return ['the text of the duty is the complete clause, and the clause has more than one MUST or SHOULD']
    return []


def duty_errors(duty, clause_text):
    if not isinstance(duty, list):
        return single_duty_errors(duty, clause_text)
    if not duty:
        return ['a duty list must not be empty']
    errors = []
    seen = set()
    for entry in duty:
        faults = single_duty_errors(entry, clause_text)
        errors += faults
        if not faults:
            text = ' '.join(entry['text'].split())
            if text in seen:
                errors.append('a duty list must not repeat a text')
            seen.add(text)
    return errors


def map_errors(entries, texts, vector_ids, base):
    """Give the faults of the entries. An entry has one or more of three forms: a test and its fault, a reason and its
    issue, and a duty of another party."""
    errors = []
    for clause, entry in entries.items():
        if clause not in texts:
            errors.append('requirements.json: %s is not a clause of SPEC.md' % clause)
            continue
        members = set(entry) if isinstance(entry, dict) else set()
        forms = [form for form in ({'tests', 'fault'}, {'reason', 'issue'}, {'duty'}) if form <= members]
        if not forms or members != set().union(*forms):
            found = ['the members must be tests and fault, or reason and issue, or duty, or two or more of these forms']
        else:
            found = tests_errors(entry, vector_ids, base) if 'tests' in members else []
            if 'issue' in members and not (is_text(entry['reason']) and is_text(entry['issue'])
                                           and re.fullmatch('#[1-9][0-9]*', entry['issue'])):
                found.append('an exception needs a reason and an issue, for example #12')
            found += duty_errors(entry['duty'], texts[clause]) if 'duty' in members else []
        errors += ['requirements.json: %s: %s' % (clause, x) for x in found]
    return errors


def check(root, spec_path, complete):
    text = spec_path.read_text(encoding='utf-8')
    clauses = re.findall(r'^\*\*([A-Z]-[0-9]+)\.\*\*', text, flags=re.MULTILINE)
    reasons = spec_codes(text, 'X-9', 'X-10')
    warnings = spec_codes(text, 'X-10', 'N-1')
    vectors = load_vectors(root)
    by_id = {vector['id']: vector for vector in vectors}
    entries = load_map(spec_path.parent / 'tests' / 'requirements.json')
    errors = map_errors(entries, clause_texts(text), by_id, spec_path.parent)
    for vector in vectors:
        name, expected = vector['id'], vector['expected']
        digests = {}
        for part in inputs(vector):
            try:
                for key, spec in parts(part, vector[part]).items():
                    digests[key] = 'sha256:' + hashlib.sha256(input_bytes(spec, root)).hexdigest()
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
        elif vector['operation'] in ('rank', 'explain'):
            # D-5: the receipt of rank and of explain (E-2) has the digests of the two files of the call.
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
    # An entry replaces the citations of the vectors for its clause. An entry with two forms counts in each of them.
    forms = [set(entries[x]) if isinstance(entries[x], dict) else set() for x in clauses if x in entries]
    requirements = {'total': len(clauses), 'cited_only': sum(x in cited and x not in entries for x in clauses),
                    'with_test_entry': sum('tests' in x for x in forms), 'exceptions': sum('issue' in x for x in forms),
                    'duties': sum('duty' in x for x in forms), 'only_duty': sum(x == {'duty'} for x in forms)}
    folders = {}
    for vector in vectors:
        folders[vector['folder']] = folders.get(vector['folder'], 0) + 1
    return {'passed': not errors, 'vectors': len(vectors), 'by_folder': folders, 'requirements': requirements,
            **missing, 'errors': errors,
            'scope': 'The form of the set, and the citation, the test, the exception or the duty of each clause. It does not show '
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
