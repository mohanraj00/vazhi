#!/usr/bin/env python3
"""Run the conformance vectors against a command. README.md in this folder gives the vector format."""
import argparse
import base64
from concurrent.futures import FIRST_EXCEPTION, ThreadPoolExecutor, wait
import hashlib
import json
import os
from pathlib import Path
import shlex
import subprocess
import sys

HERE = Path(__file__).resolve().parent
# The inputs of each operation (SPEC.md, C-1, V-1).
INPUTS = {'check': ['graph', 'table'], 'act': ['graph', 'table', 'request'], 'rank': ['graph', 'table', 'request'],
          'explain': ['graph', 'table', 'request'],
          'suggest': ['graph', 'table', 'request'], 'replay': ['graph', 'table', 'receipt'],
          'check-version': ['graph', 'table', 'request'],
          'check-notes': ['graph', 'table', 'notes'],
          'migrate': ['graph_a', 'graph_b', 'map', 'request'],
          'aggregate': ['graph', 'table', 'request'], 'add-aggregates': ['graph', 'table', 'request'],
          'aggregate-view': ['graph', 'table', 'request'], 'check-export': ['graph', 'table', 'request'],
          'compare': ['graph_a', 'table_a', 'graph_b', 'table_b']}
# The inputs that a vector of the operation can have or not have.
OPTIONAL = {'compare': ['scenarios'], 'check-notes': ['request'],
            'check-version': ['notes_files', 'scenarios', 'base', 'base_graph', 'map']}


def inputs(vector):
    """Give the names of the inputs of a vector: each input of its operation, and each optional input that it has."""
    operation = vector['operation']
    return INPUTS[operation] + [name for name in OPTIONAL.get(operation, []) if name in vector]


def parts(name, value):
    """Give the files of one input. notes_files has one file for each role (W-7)."""
    if name != 'notes_files':
        return {name: value}
    if not isinstance(value, dict):
        raise SetError('notes_files must be an object with one input for each role')
    return {'notes_files ' + role: spec for role, spec in value.items()}


FORMS = ['file', 'text', 'base64', 'json', 'parts']


class SetError(Exception):
    """A fault of the vector set or of the command line. It is not a fault of the implementation."""


def strict_object(pairs):
    names = [name for name, _ in pairs]
    if len(names) != len(set(names)):
        raise ValueError('an object has one member name two times')
    return dict(pairs)


def refuse_constant(name):
    raise ValueError('not a JSON value: ' + name)


def load_json(text):
    """Read JSON, and refuse a second member with one name and the values NaN and Infinity."""
    return json.loads(text, object_pairs_hook=strict_object, parse_constant=refuse_constant)


def fixture_bytes(spec, root):
    name = spec['file']
    if not isinstance(name, str) or Path(name).is_absolute() or '..' in Path(name).parts:
        raise SetError('a file path must be relative and in the set: %r' % (name,))
    path = root / name
    # A link in the path can go out of the set.
    if path.is_symlink() or not path.is_file() or root.resolve() not in path.resolve().parents:
        raise SetError('not a regular file of the set: ' + name)
    data = path.read_bytes()
    digest = hashlib.sha256(data).hexdigest()
    if digest != spec.get('sha256'):
        raise SetError('%s has the sha256 %s, and the vector gives %s' % (name, digest, spec.get('sha256')))
    return data


def parts_text(parts):
    text = []
    for part in parts:
        if isinstance(part, str):
            text.append(part)
        else:
            # '#' in the repeated string is the index, from 1 to the count, as 4 digits.
            if set(part) - {'repeat', 'count', 'separator'} or type(part['count']) is not int or not 0 <= part['count'] <= 9999:
                raise ValueError('a repeat object has the members repeat, count and separator, and a count from 0 to 9999')
            items = [part['repeat'].replace('#', '%04d' % index) for index in range(1, part['count'] + 1)]
            text.append(part.get('separator', '').join(items))
    return ''.join(text)


def input_bytes(spec, root=HERE):
    """Give the exact bytes of one input of a vector."""
    forms = [form for form in FORMS if form in spec] if isinstance(spec, dict) else []
    if len(forms) != 1 or set(spec) - set(FORMS) - {'sha256', 'pad_to'}:
        raise SetError('an input must be an object with exactly one form of %s' % ', '.join(FORMS))
    form = forms[0]
    if ('sha256' in spec) != (form == 'file') or ('pad_to' in spec and form in ('base64', 'json')):
        raise SetError('sha256 is for the form file, and pad_to is for the forms file, text and parts')
    try:
        if form == 'file':
            data = fixture_bytes(spec, root)
        elif form == 'text':
            data = spec['text'].encode('utf-8')
        elif form == 'base64':
            data = base64.b64decode(spec['base64'], validate=True)
        elif form == 'json':
            data = json.dumps(spec['json'], ensure_ascii=False, separators=(',', ':')).encode('utf-8')
        else:
            data = parts_text(spec['parts']).encode('utf-8')
    except (AttributeError, KeyError, TypeError, ValueError) as error:
        raise SetError('an input of the form %s is not valid: %s' % (form, error))
    if 'pad_to' in spec:
        if not isinstance(spec['pad_to'], int) or spec['pad_to'] < len(data):
            raise SetError('pad_to must be a number of bytes that is not smaller than the input')
        data += b' ' * (spec['pad_to'] - len(data))
    return data


def load_vectors(root=HERE):
    """Read each vector file of the set, in the order of the paths, and check its members."""
    vectors = []
    for path in sorted((root / 'vectors').glob('*/*.json')):
        name = path.relative_to(root).as_posix()
        try:
            vector = load_json(path.read_text(encoding='utf-8'))
        except (OSError, ValueError) as error:
            raise SetError('%s: %s' % (name, error))
        operation = vector.get('operation') if isinstance(vector, dict) else None
        expected = vector.get('expected') if isinstance(vector, dict) else None
        if operation not in INPUTS or not isinstance(expected, dict):
            raise SetError(name + ': a vector needs an operation and an expected result')
        refusal = expected.get('status') == 'refused'
        members = {'id', 'clauses', 'title', 'operation', 'expected'} | set(inputs(vector)) | ({'pair'} if refusal else set())
        if set(vector) != members or expected.get('status') not in ('ok', 'refused'):
            raise SetError('%s: the members must be %s' % (name, ', '.join(sorted(members))))
        if vector['id'] != path.stem or not isinstance(vector['title'], str):
            raise SetError(name + ': the id must be the file name, and the title must be a string')
        if refusal and not isinstance(vector['pair'], str):
            raise SetError(name + ': the pair must be the id of a vector')
        clauses = vector['clauses']
        if not isinstance(clauses, list) or not clauses or not all(isinstance(clause, str) for clause in clauses):
            raise SetError(name + ': clauses must be an array of one or more clause IDs')
        vector['folder'] = path.parent.name
        vectors.append(vector)
    ids = [vector['id'] for vector in vectors]
    if not ids:
        raise SetError('the set has no vector')
    if len(ids) != len(set(ids)):
        raise SetError('two vectors have the same id: %s' % sorted(x for x in set(ids) if ids.count(x) > 1))
    return vectors


def run_vector(vector, command, timeout, root=HERE):
    """Start the command for one vector. Give None for a pass, or the reason and the result for a fail."""
    call = {'operation': vector['operation']}
    for name in inputs(vector):
        files = {key: base64.b64encode(input_bytes(spec, root)).decode('ascii') for key, spec in parts(name, vector[name]).items()}
        call[name] = files[name] if name != 'notes_files' else {key.split(' ', 1)[1]: data for key, data in files.items()}
    try:
        done = subprocess.run(command, input=json.dumps(call).encode('ascii'), capture_output=True, timeout=timeout)
    except subprocess.TimeoutExpired:
        return {'reason': 'the command did not end in %s seconds' % timeout}
    except OSError as error:
        raise SetError('the command did not start: %s' % error)
    if done.returncode != 0:
        return {'reason': 'the command ended with the exit code %d' % done.returncode}
    try:
        actual = load_json(done.stdout.decode('utf-8'))
    except (ValueError, RecursionError):
        return {'reason': 'the output is not one strict JSON value'}
    if not isinstance(actual, dict):
        return {'reason': 'the result is not an object', 'actual': actual}
    # X-6: a comparison ignores the member detail.
    if isinstance(actual.get('detail'), str):
        del actual['detail']
    if not same(actual, vector['expected']):
        return {'reason': 'the result is not equal to the expected result', 'actual': actual}
    return None


def run_vectors(vectors, command, timeout, root, jobs):
    """Run each vector in its own process, with a maximum of jobs processes at one time. The results have the order of
    the vectors. A fault of the set stops the run: a vector that waits does not start."""
    pool = ThreadPoolExecutor(max_workers=jobs)
    try:
        futures = [pool.submit(run_vector, vector, command, timeout, root) for vector in vectors]
        wait(futures, return_when=FIRST_EXCEPTION)
    finally:
        pool.shutdown(cancel_futures=True)
    # The vectors start in their order, so the first fault comes before each canceled vector.
    return [future.result() for future in futures]


def same(actual, expected):
    """Compare two JSON values. A string is equal only to a string, so 1 is not equal to true."""
    if type(actual) is not type(expected):
        return False
    if isinstance(expected, dict):
        return set(actual) == set(expected) and all(same(actual[name], expected[name]) for name in expected)
    if isinstance(expected, list):
        return len(actual) == len(expected) and all(same(a, b) for a, b in zip(actual, expected))
    return actual == expected


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--command', required=True, help='the command of the implementation, with its arguments')
    parser.add_argument('--set', default=str(HERE), help='the folder of the vector set')
    parser.add_argument('--out', help='write the JSON result to this file, not to the standard output')
    parser.add_argument('--timeout', type=float, default=60, help='the time limit of one vector, in seconds')
    parser.add_argument('--jobs', type=int, default=min(4, os.cpu_count() or 1),
                        help='the maximum number of processes at one time (default: the number of processors, 4 maximum)')
    args = parser.parse_args(argv)
    if args.jobs < 1:
        parser.error('--jobs must be 1 or more')
    try:
        command = shlex.split(args.command)
        if not command:
            raise SetError('the command is empty')
        passed, failed = [], []
        vectors = load_vectors(Path(args.set))
        for vector, fault in zip(vectors, run_vectors(vectors, command, args.timeout, Path(args.set), args.jobs)):
            if fault is None:
                passed.append(vector['id'])
            else:
                failed.append({'id': vector['id'], **fault})
    except (SetError, ValueError) as error:
        print('conformance: %s' % error, file=sys.stderr)
        return 2
    result = json.dumps({'command': command, 'total': len(passed) + len(failed), 'passed': passed, 'failed': failed}, indent=2)
    if args.out:
        Path(args.out).write_text(result + '\n', encoding='utf-8')
    else:
        print(result)
    print('conformance: %d of %d vectors passed' % (len(passed), len(passed) + len(failed)), file=sys.stderr)
    return 1 if failed else 0


if __name__ == '__main__':
    sys.exit(main())
