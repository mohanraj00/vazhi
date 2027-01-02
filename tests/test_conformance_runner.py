"""Tests of the conformance runner and of the set check, with a toy set and toy commands."""
import base64
import hashlib
import json
from pathlib import Path
import sys
import tempfile
import threading
import time
import unittest
from unittest import mock

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / 'conformance'))
import check_set  # noqa: E402
import run  # noqa: E402

OK = {'status': 'ok', 'warnings': []}
REFUSED = {'status': 'refused', 'reason': 'cycle', 'input': 'graph'}
SPEC = ('**X-9.** Codes.\n\n| Reason code | When |\n|---|---|\n| `cycle` | A cycle. |\n\n**X-10.** Codes.\n\n'
        '| Warning code | For |\n|---|---|\n| `zero-base` | A base of 0. |\n\n**N-1.** Text.\n\n**N-2.** Text.\n')
# N-3 has a rule for the tool and a duty of the owner. The duty has a line break.
DUTIES = ('\n**N-3.** The tool MUST count. The owner MUST\nkeep the key.\n\nNote: The owner has a copy.\n\n'
          '**N-4.** The owner MUST pay.\n\n## Next\n\nThe owner MUST wait.\n')
DUTY = {'party': 'owner', 'text': 'The owner MUST keep the key.', 'reason': 'The tool cannot see the key.'}
# A toy command: it keeps the call in a file, then gives the text of its second argument as the result.
TOY = 'import sys; open(sys.argv[1], "wb").write(sys.stdin.buffer.read()); print(sys.argv[2])'

# A toy command: it adds its process ID to a file, waits for the seconds in the graph, then gives the result OK.
SLOW = ('import base64, json, os, sys, time; call = json.load(sys.stdin); print(os.getpid(), file=open(sys.argv[1], "a")); '
        'time.sleep(float(base64.b64decode(call["graph"]))); print(sys.argv[2])')


class RunnerTest(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.root = Path(self.temp.name)
        (self.root / 'vectors' / '01-toy').mkdir(parents=True)
        (self.root / 'SPEC.md').write_text(SPEC, encoding='utf-8')
        self.vector('passes', OK)
        self.vector('refuses', REFUSED, pair='passes')
        (self.root / 'tests').mkdir()
        self.map({})

    def tearDown(self):
        self.temp.cleanup()

    def vector(self, name, expected, **more):
        vector = {'id': name, 'clauses': ['N-1'], 'title': 'A toy vector.', 'operation': 'check',
                  'graph': {'text': '{}'}, 'table': {'json': {'a': 'b'}}, 'expected': expected, **more}
        (self.root / 'vectors' / '01-toy' / (name + '.json')).write_text(json.dumps(vector), encoding='utf-8')

    def map(self, entries, **more):
        text = json.dumps({'version': 1, 'requirements': entries, **more})
        (self.root / 'tests' / 'requirements.json').write_text(text, encoding='utf-8')

    def run_set(self, output):
        out = self.root / 'result.json'
        command = '%s -B -c %r %s %r' % (sys.executable, TOY, self.root / 'call.json', output)
        code = run.main(['--command', command, '--set', str(self.root), '--out', str(out)])
        return code, json.loads(out.read_text(encoding='utf-8')) if out.exists() else None

    def test_one_vector_fails(self):
        code, result = self.run_set(json.dumps(dict(OK, detail='a note')))
        self.assertEqual(code, 1)
        self.assertEqual(result['passed'], ['passes'])
        self.assertEqual([x['id'] for x in result['failed']], ['refuses'])
        self.assertEqual(result['failed'][0]['actual'], OK)

    def test_each_vector_passes(self):
        (self.root / 'vectors' / '01-toy' / 'refuses.json').unlink()
        self.assertEqual(self.run_set(json.dumps(OK))[0], 0)

    def test_the_call_has_the_bytes_as_base64(self):
        self.run_set(json.dumps(OK))
        call = json.loads((self.root / 'call.json').read_text(encoding='utf-8'))
        self.assertEqual(call, {'operation': 'check', 'graph': base64.b64encode(b'{}').decode(),
                                'table': base64.b64encode(b'{"a":"b"}').decode()})

    def test_the_call_of_compare_has_the_optional_input_only_when_the_vector_has_it(self):
        files = {name: {'text': name} for name in ('graph_a', 'table_a', 'graph_b', 'table_b')}
        for scenarios in ({}, {'scenarios': {'text': 'x'}}):
            vector = {'operation': 'compare', **files, **scenarios}
            self.assertEqual(run.inputs(vector), ['graph_a', 'table_a', 'graph_b', 'table_b'] + list(scenarios))
        self.vector('compares', OK, operation='compare', graph=None, table=None)
        path = self.root / 'vectors' / '01-toy' / 'compares.json'
        vector = json.loads(path.read_text(encoding='utf-8'))
        del vector['graph'], vector['table']
        path.write_text(json.dumps(dict(vector, **files)), encoding='utf-8')
        self.assertEqual([x['operation'] for x in run.load_vectors(self.root)], ['compare', 'check', 'check'])

    def test_the_files_of_the_roles(self):
        # W-7: notes_files has one input for each role, and the call has one base64 string for each role.
        files = {'my labels': {'text': 'a'}, 'b': {'text': 'c'}}
        self.vector('versions', OK, operation='check-version', request={'text': 'r'}, notes_files=files)
        vector = [x for x in run.load_vectors(self.root) if x['id'] == 'versions'][0]
        (self.root / 'vectors' / '01-toy' / 'passes.json').unlink()
        (self.root / 'vectors' / '01-toy' / 'refuses.json').unlink()
        self.assertEqual(self.run_set(json.dumps(OK))[0], 0)
        call = json.loads((self.root / 'call.json').read_text(encoding='utf-8'))
        self.assertEqual(call['notes_files'], {'my labels': base64.b64encode(b'a').decode(), 'b': base64.b64encode(b'c').decode()})
        with self.assertRaises(run.SetError):
            run.run_vector(dict(vector, notes_files=[]), ['true'], 1, self.root)

    def test_a_result_that_is_not_strict_fails(self):
        for output in ['{"status":"ok","warnings":[],"warnings":[]}', '[]', 'no JSON', '{"status":"ok","warnings":[],"more":"a"}', '{}']:
            code, result = self.run_set(output)
            self.assertEqual((code, result['passed']), (1, []), output)

    def test_an_exit_code_fails(self):
        out = self.root / 'result.json'
        command = '%s -B -c "import sys; sys.exit(3)"' % sys.executable
        self.assertEqual(run.main(['--command', command, '--set', str(self.root), '--out', str(out)]), 1)
        self.assertIn('exit code 3', json.loads(out.read_text(encoding='utf-8'))['failed'][0]['reason'])

    def test_a_fault_of_the_set_gives_2(self):
        self.vector('no-pair', REFUSED)
        self.assertEqual(self.run_set(json.dumps(OK)), (2, None))

    def run_slow_set(self, delays, *options):
        for path in (self.root / 'vectors' / '01-toy').iterdir():
            path.unlink()
        for name, delay in delays.items():
            self.vector(name, OK, graph={'text': str(delay)})
        out, processes = self.root / 'result.json', self.root / 'processes'
        processes.write_text('', encoding='utf-8')
        command = '%s -B -c %r %s %r' % (sys.executable, SLOW, processes, json.dumps(OK))
        code = run.main(['--command', command, '--set', str(self.root), '--out', str(out), *options])
        return code, json.loads(out.read_text(encoding='utf-8')), processes.read_text(encoding='utf-8').split()

    def test_the_report_has_the_order_of_the_vectors(self):
        delays = {'a': 0.6, 'b': 0.3, 'c': 0, 'd': 0}
        one = self.run_slow_set(delays, '--jobs', '1')
        four = self.run_slow_set(delays, '--jobs', '4')
        self.assertEqual(four[:2], one[:2])
        self.assertEqual((four[0], four[1]['passed']), (0, ['a', 'b', 'c', 'd']))
        # Each vector has its own process.
        self.assertEqual((len(set(one[2])), len(set(four[2]))), (4, 4))

    def test_a_timeout_fails_only_its_vector(self):
        code, result, _ = self.run_slow_set({'a': 0, 'b': 60, 'c': 0}, '--jobs', '2', '--timeout', '3')
        self.assertEqual((code, result['passed']), (1, ['a', 'c']))
        self.assertEqual(result['failed'], [{'id': 'b', 'reason': 'the command did not end in 3.0 seconds'}])

    def test_the_number_of_processes_has_a_limit(self):
        lock, active, most = threading.Lock(), [], []

        def one_vector(vector, *_):
            with lock:
                active.append(vector)
                most.append(len(active))
            time.sleep(0.05)
            with lock:
                active.remove(vector)
        with mock.patch.object(run, 'run_vector', one_vector):
            self.assertEqual(run.run_vectors(list(range(9)), [], 1, self.root, 3), [None] * 9)
        self.assertEqual(max(most), 3)

    def test_a_fault_of_the_set_stops_the_run(self):
        # The fault can be in the first vector, or in a later vector while the first vector still runs.
        for fault in (0, 1):
            started = []

            def one_vector(vector, *_):
                started.append(vector)
                if vector == fault:
                    raise run.SetError('a fault')
                time.sleep(1 if vector == 0 else 0.05)
            with self.subTest(fault=fault), mock.patch.object(run, 'run_vector', one_vector):
                with self.assertRaises(run.SetError):
                    run.run_vectors(list(range(100)), [], 1, self.root, 2)
                self.assertLess(len(started), 10)

    def test_same_compares_types(self):
        self.assertTrue(run.same({'a': ['1', {'b': '2'}]}, {'a': ['1', {'b': '2'}]}))
        for actual, expected in [(1, '1'), (True, 1), ({'a': '1', 'b': '2'}, {'a': '1'}), (['1'], ['1', '2']), ('a', 'b')]:
            self.assertFalse(run.same(actual, expected))

    def test_input_forms(self):
        (self.root / 'file.json').write_bytes(b'{"a": 1}\r\n')
        digest = hashlib.sha256(b'{"a": 1}\r\n').hexdigest()
        cases = [({'text': 'aé'}, b'a\xc3\xa9'), ({'base64': '77u/'}, b'\xef\xbb\xbf'), ({'json': {'a': ['é']}}, b'{"a":["\xc3\xa9"]}'),
                 ({'text': '{}', 'pad_to': 5}, b'{}   '), ({'file': 'file.json', 'sha256': digest}, b'{"a": 1}\r\n'),
                 ({'parts': ['[', {'repeat': '"b-#"', 'count': 3, 'separator': ','}, ']']}, b'["b-0001","b-0002","b-0003"]')]
        for spec, data in cases:
            self.assertEqual(run.input_bytes(spec, self.root), data)

    def test_input_faults(self):
        (self.root / 'file.json').write_bytes(b'{}')
        for spec in [{'file': 'file.json', 'sha256': '00'}, {'file': '../file.json', 'sha256': '00'}, {'file': 'none.json', 'sha256': '00'},
                     {'text': 'a', 'json': 'a'}, {}, {'text': 'abc', 'pad_to': 2}, {'base64': '%'}, {'json': 'a', 'pad_to': 9}, 'text',
                     {'parts': [{'repeat': 'a', 'count': 10000}]}, {'parts': [{'repeat': 'a', 'count': '2'}]}, {'parts': [5]}]:
            with self.assertRaises(run.SetError, msg=str(spec)):
                run.input_bytes(spec, self.root)

    def test_a_link_out_of_the_set_is_refused(self):
        with tempfile.TemporaryDirectory() as other:
            (Path(other) / 'file.json').write_bytes(b'{}')
            (self.root / 'link').symlink_to(other, target_is_directory=True)
            with self.assertRaises(run.SetError):
                run.input_bytes({'file': 'link/file.json', 'sha256': hashlib.sha256(b'{}').hexdigest()}, self.root)

    def check(self, complete=False):
        return check_set.check(self.root, self.root / 'SPEC.md', complete)

    def test_check_set_passes_and_counts(self):
        report = self.check()
        self.assertEqual((report['passed'], report['vectors'], report['by_folder']), (True, 2, {'01-toy': 2}))
        self.assertEqual(report['clauses_without_test'], ['X-9', 'X-10', 'N-2'])
        self.assertEqual(report['warning_codes_without_vector'], ['zero-base'])

    def test_check_set_complete_fails_for_a_clause_with_no_vector(self):
        self.assertFalse(self.check(complete=True)['passed'])

    def test_check_set_finds_faults(self):
        self.vector('other-clause', dict(OK), clauses=['N-9'])
        self.vector('other-reason', dict(REFUSED, reason='other'), pair='passes')
        self.vector('pair-is-refusal', REFUSED, pair='refuses')
        self.vector('other-warning', {'status': 'ok', 'warnings': [{'code': 'other', 'outcome': 'a'}]})
        self.vector('other-file', OK, graph={'file': 'none.json', 'sha256': '00'})
        errors = '\n'.join(self.check()['errors'])
        for text in ['N-9 is not a clause', 'other is not a reason code', 'pair-is-refusal: the pair', 'other is not a warning code', 'other-file: graph']:
            self.assertIn(text, errors)

    def test_a_changed_input_file_fails(self):
        path = self.root / 'file.json'
        path.write_bytes(b'{}')
        self.vector('has-file', OK, graph={'file': 'file.json', 'sha256': hashlib.sha256(b'{}').hexdigest()})
        self.assertTrue(self.check()['passed'])
        path.write_bytes(b'{ }')
        self.assertIn('has-file: graph: file.json has the sha256', '\n'.join(self.check()['errors']))
        self.assertEqual(self.run_set(json.dumps(OK)), (2, None))

    def complete_map(self):
        """Give a map with which the toy set is complete. Only N-1 has a vector."""
        self.vector('warns', {'status': 'ok', 'warnings': [{'code': 'zero-base', 'outcome': 'a'}]})
        (self.root / 'tests' / 'test_toy.py').write_text('def helper():\n    pass\n\n\ndef test_toy():\n    pass\n', encoding='utf-8')
        exception = {'reason': 'No test can show it.', 'issue': '#12'}
        tests = [{'tier': 'unit', 'test': 'tests/test_toy.py::test_toy'}, {'tier': 'vector', 'test': 'passes'}]
        return {'X-9': exception, 'X-10': exception, 'N-2': {'tests': tests, 'fault': 'A wrong text. The comparison fails.'}}

    def test_the_map_completes_the_set(self):
        self.map(self.complete_map())
        report = self.check(complete=True)
        self.assertEqual((report['passed'], report['errors']), (True, []))
        self.assertEqual(report['requirements'], {'total': 4, 'cited_only': 1, 'with_test_entry': 1, 'exceptions': 2, 'duties': 0, 'only_duty': 0})

    def test_an_entry_replaces_the_citation(self):
        entries = self.complete_map()
        self.map(dict(entries, **{'N-1': entries['N-2']}))
        self.assertEqual(self.check(complete=True)['requirements'],
                         {'total': 4, 'cited_only': 0, 'with_test_entry': 2, 'exceptions': 2, 'duties': 0, 'only_duty': 0})

    def test_a_clause_with_no_vector_and_no_entry_fails(self):
        entries = self.complete_map()
        del entries['N-2']
        self.map(entries)
        self.assertEqual(self.check(complete=True)['errors'], ['clauses_without_test: N-2'])

    def test_each_fault_of_an_entry_is_found(self):
        entries = self.complete_map()
        test = {'tier': 'unit', 'test': 'tests/test_toy.py::test_toy'}

        def with_test(**change):
            return {'tests': [dict(test, **change)], 'fault': 'A fault.'}
        faults = [({'reason': 'A reason.'}, 'the members must be'), ({'issue': '#1'}, 'the members must be'),
                  ({'tests': [test]}, 'the members must be'), ({'fault': 'A fault.'}, 'the members must be'),
                  ({'tests': [test], 'fault': 'A fault.', 'issue': '#1'}, 'the members must be'), ('#1', 'the members must be'),
                  ({'reason': ' ', 'issue': '#1'}, 'an exception needs'), ({'reason': 'A reason.', 'issue': '12'}, 'an exception needs'),
                  ({'reason': 'A reason.', 'issue': 12}, 'an exception needs'),
                  ({'tests': [test], 'fault': ''}, 'the fault must be'), ({'tests': [], 'fault': 'A fault.'}, 'tests must be'),
                  ({'tests': [{'test': 'passes'}], 'fault': 'A fault.'}, 'a test needs'), (with_test(tier='other'), 'a test needs'),
                  (with_test(tier=[]), 'a test needs'), (with_test(test=5), 'a test needs'),
                  (with_test(test='tests/test_toy.py::test_other'), 'does not exist'), (with_test(test='tests/none.py::test_toy'), 'does not exist'),
                  (with_test(test='tests/test_toy.py::helper'), 'does not exist'), (with_test(test='tests/test_toy.py'), 'does not exist'),
                  (with_test(test='../tests/test_toy.py::test_toy'), 'does not exist'), (with_test(tier='vector', test='none'), 'does not exist')]
        for entry, message in faults:
            with self.subTest(entry=entry):
                self.map(dict(entries, **{'N-2': entry}))
                errors = self.check(complete=True)['errors']
                self.assertEqual(len(errors), 1, errors)
                self.assertIn('N-2: ', errors[0])
                self.assertIn(message, errors[0])

    def duty_map(self):
        """Give a complete map with a clause that has a part for the tool and a duty, and a clause with only a duty."""
        (self.root / 'SPEC.md').write_text(SPEC + DUTIES, encoding='utf-8')
        entries = self.complete_map()
        entries['N-3'] = dict(entries['N-2'], duty=dict(DUTY))
        entries['N-4'] = {'duty': dict(DUTY, text='The owner MUST pay.')}
        return entries

    def test_a_duty_completes_the_set(self):
        entries = self.duty_map()
        self.map(entries)
        report = self.check(complete=True)
        self.assertEqual(report['errors'], [])
        self.assertEqual(report['requirements'], {'total': 6, 'cited_only': 1, 'with_test_entry': 2, 'exceptions': 2,
                                                  'duties': 2, 'only_duty': 1})
        # The text of a clause ends at the next heading.
        self.assertEqual(check_set.clause_texts(SPEC + DUTIES)['N-4'], 'The owner MUST pay.')
        # An entry can have a duty with an exception, or the three forms.
        for entry in (dict(entries['X-9'], duty=DUTY), dict(entries['N-3'], reason='A reason.')):
            self.map(dict(entries, **{'N-3': dict(entry, issue='#12')}))
            self.assertEqual(self.check(complete=True)['errors'], [])

    def test_multiple_duties(self):
        entries = self.duty_map()
        extra = dict(DUTY, text='The owner MUST keep the evidence.')
        text = (SPEC + DUTIES).replace('keep the key.', 'keep the key. The owner MUST keep the evidence.')
        (self.root / 'SPEC.md').write_text(text, encoding='utf-8')
        for duty, message in (([DUTY, extra], None), ([], 'must not be empty'),
                              ([DUTY, dict(DUTY, text='The owner MUST  keep the key.')], 'must not repeat'),
                              ([DUTY, dict(extra, text='The owner MUST wait.')], 'is not in the clause')):
            with self.subTest(duty=duty):
                self.map(dict(entries, **{'N-3': dict(entries['N-3'], duty=duty)}))
                errors = self.check(complete=True)['errors']
                if message is None:
                    self.assertEqual(errors, [])
                else:
                    self.assertEqual(len(errors), 1, errors)
                    self.assertIn(message, errors[0])

    def test_a_clause_with_a_duty_and_no_entry_fails(self):
        entries = self.duty_map()
        del entries['N-4']
        self.map(entries)
        self.assertEqual(self.check(complete=True)['errors'], ['clauses_without_test: N-4'])

    def test_each_fault_of_a_duty_is_found(self):
        entries = self.duty_map()
        members, text = 'a duty needs', 'is not in the clause'
        faults = [({name: value for name, value in DUTY.items() if name != missing}, members) for missing in DUTY]
        faults += [(dict(DUTY, **{empty: ' '}), members) for empty in DUTY]
        faults += [(dict(DUTY, issue='#1'), members), ('The owner MUST keep the key.', members), (dict(DUTY, text=5), members),
                   (dict(DUTY, text='The owner MUST sell the key.'), text),
                   # The sentence of a different clause, and a sentence of a note.
                   (dict(DUTY, text='The owner MUST pay.'), text), (dict(DUTY, text='The owner has a copy.'), text),
                   (dict(DUTY, text='The tool MUST count. The owner MUST keep the key.'), 'is the complete clause')]
        for duty, message in faults:
            with self.subTest(duty=duty):
                self.map(dict(entries, **{'N-3': dict(entries['N-3'], duty=duty)}))
                errors = self.check(complete=True)['errors']
                self.assertEqual(len(errors), 1, errors)
                self.assertIn('N-3: ', errors[0])
                self.assertIn(message, errors[0])

    def test_an_entry_for_an_unknown_clause_fails(self):
        entries = self.complete_map()
        self.map(dict(entries, **{'N-9': entries['X-9']}))
        self.assertEqual(self.check(complete=True)['errors'], ['requirements.json: N-9 is not a clause of SPEC.md'])

    def test_a_map_that_is_not_valid_fails(self):
        path = self.root / 'tests' / 'requirements.json'
        for text in ['', '[]', '{"version":1}', '{"version":2,"requirements":{}}', '{"version":true,"requirements":{}}',
                     '{"version":1,"requirements":[]}', '{"version":1,"requirements":{"N-1":{},"N-1":{}}}']:
            path.write_text(text, encoding='utf-8')
            with self.assertRaises(run.SetError, msg=text):
                self.check()
        path.unlink()
        with self.assertRaises(run.SetError):
            self.check()


if __name__ == '__main__':
    unittest.main()
