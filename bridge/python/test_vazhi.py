"""Tests of the Python caller. make check gives the path of the built command in VAZHI_COMMAND."""
import hashlib
import json
import os
from pathlib import Path
import sys
import tempfile
import unittest

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
from vazhi import BridgeError, Refused, Vazhi  # noqa: E402

DESK = HERE.parents[1] / 'examples' / 'library-desk'
EMPTY = {'state': {'met': [], 'ruled_out': []}}


def fake(directory, body):
    """Writes a fake command: a Python script that reads the call and then runs body."""
    path = Path(directory) / ('fake%d.py' % len(list(Path(directory).iterdir())))
    path.write_text('import sys, time\nsys.stdin.buffer.read()\n' + body + '\n', encoding='utf-8')
    return [sys.executable, '-B', '-I', str(path)]


class FakeCommandTest(unittest.TestCase):
    """The faults of a command are BridgeError, never a refusal (X-8)."""

    def setUp(self):
        self.dir = tempfile.TemporaryDirectory()
        self.addCleanup(self.dir.cleanup)

    def call(self, body, timeout=10.0):
        return Vazhi(fake(self.dir.name, body), timeout=timeout).check(b'{}', b'{}')

    def test_faults(self):
        bodies = {
            'sys.exit(2)': 'exit code 2',
            'sys.stdout.write("{")': 'not one strict JSON value',
            'sys.stdout.write("{} {}")': 'not one strict JSON value',
            'sys.stdout.write("NaN")': 'not one strict JSON value',
            'sys.stdout.write("[]")': 'status ok or refused',
            'sys.stdout.write(\'{"status":"done"}\')': 'status ok or refused',
            'sys.stdout.write(\'{"status":"refused","input":"graph"}\')': 'no reason code',
            'sys.stdout.buffer.write(b"\\xff")': 'not one strict JSON value',
            'time.sleep(5)': 'did not end in 0.5 seconds',
        }
        for body, text in bodies.items():
            with self.subTest(body=body), self.assertRaises(BridgeError) as caught:
                self.call(body, timeout=0.5 if 'sleep' in body else 10.0)
            self.assertIn(text, str(caught.exception))

    def test_refusal_is_typed(self):
        body = 'sys.stdout.write(\'{"status":"refused","reason":"cycle","input":"graph",' \
               '"subject":{"kind":"outcome","id":"card-issued"}}\')'
        with self.assertRaises(Refused) as caught:
            self.call(body)
        self.assertEqual((caught.exception.reason, caught.exception.input), ('cycle', 'graph'))
        self.assertEqual(caught.exception.subject, {'kind': 'outcome', 'id': 'card-issued'})

    def test_no_command(self):
        with self.assertRaises(BridgeError):
            Vazhi([str(Path(self.dir.name) / 'missing')]).check(b'{}', b'{}')

    def test_arguments(self):
        for command in ('vazhi', b'vazhi', []):
            with self.subTest(command=command), self.assertRaises(TypeError):
                Vazhi(command)
        # A graph is exact bytes: a dict would lose the bytes of its digest (D-6).
        with self.assertRaises(TypeError):
            Vazhi(fake(self.dir.name, 'pass')).check({}, b'{}')

    def test_call_sends_the_marker_and_exact_bytes(self):
        command = fake(self.dir.name, 'pass')
        # The fake command writes the call it read back as the detail of a result.
        Path(command[-1]).write_text(
            'import json, sys\ncall = json.loads(sys.stdin.buffer.read())\n'
            'out = {"status": "ok", "warnings": [], "detail": json.dumps(call)}\nprint(json.dumps(out))\n',
            encoding='utf-8')
        result = Vazhi(command).rank(b'\xff\xfe', 'é', {'state': {'met': [], 'ruled_out': []}})
        call = json.loads(result['detail'])
        self.assertEqual(sorted(call), ['graph', 'operation', 'request', 'table', 'vazhi'])
        self.assertEqual((call['vazhi'], call['operation']), ('bridge/1', 'rank'))
        self.assertEqual((call['graph'], call['table']), ('//4=', 'w6k='))
        self.assertEqual(call['request'], 'eyJzdGF0ZSI6eyJtZXQiOltdLCJydWxlZF9vdXQiOltdfX0=')


@unittest.skipUnless(os.environ.get('VAZHI_COMMAND'), 'VAZHI_COMMAND gives no built command')
class LibraryDeskTest(unittest.TestCase):
    """The neutral example of the bridge: the library desk files and an empty state."""

    def setUp(self):
        self.vazhi = Vazhi([os.environ['VAZHI_COMMAND']])
        self.graph = (DESK / 'graph.json').read_bytes()
        self.table = (DESK / 'table.json').read_bytes()

    def test_rank_and_replay(self):
        self.assertEqual(self.vazhi.check(self.graph, self.table), {'status': 'ok', 'warnings': []})
        result = self.vazhi.rank(self.graph, self.table, EMPTY)
        # The list of turn 1 in examples/library-desk/expected.txt, which comes from a calculation by hand.
        self.assertEqual([(x['step'], x['score']) for x in result['list']],
                         [('ask-address', '2.716000'), ('ask-identity', '0.993500'), ('offer-newsletter', '0.100000')])
        receipt = dict(result['receipt'], suggested=['ask-address'])
        self.assertEqual(self.vazhi.replay(self.graph, self.table, receipt), {'status': 'ok', 'warnings': []})

    def test_refusal(self):
        request = {'state': {'met': ['room-booked'], 'ruled_out': []}}
        with self.assertRaises(Refused) as caught:
            self.vazhi.rank(self.graph, self.table, request)
        self.assertEqual((caught.exception.reason, caught.exception.input), ('unknown-outcome', 'request'))
        self.assertEqual(caught.exception.subject, {'kind': 'outcome', 'id': 'room-booked'})

    def test_check_notes(self):
        notes = json.dumps({'vazhi': 'notes/1', 'values': [
            {'step': 'ask-address', 'code': 'success', 'basis': 'assumption', 'range': {'low': '0.5', 'high': '0.7'}}]})
        report = self.vazhi.check_notes(self.graph, self.table, notes)['report']
        # The desk has 6 outcomes, 4 steps, 3 worths and 1 question worth: 18 values, and 1 of them has a note.
        self.assertEqual((len(report['missing']), sorted(report)), (17, ['assumptions', 'missing', 'worth_unknown']))
        self.assertEqual(report['assumptions'], [{'step': 'ask-address', 'code': 'success'}])
        request = {'required_labels': ['title']}
        report = self.vazhi.check_notes(self.graph, self.table, notes, request)['report']
        self.assertEqual(len(report['missing_labels']), 10)
        with self.assertRaises(Refused) as caught:
            self.vazhi.check_notes(self.graph, self.table, notes.replace('0.5', '0.65'))
        self.assertEqual((caught.exception.reason, caught.exception.input), ('outside-range', 'notes'))

    def test_migrate(self):
        # The desk removes the newsletter. The digests are the digests of the exact bytes (D-6).
        graph = json.loads(self.graph)
        graph['outcomes'] = [x for x in graph['outcomes'] if x['id'] != 'newsletter-joined']
        graph['steps'] = [x for x in graph['steps'] if x['id'] != 'offer-newsletter']
        new = json.dumps(graph).encode('ascii')
        change_map = json.dumps({
            'vazhi': 'change-map/1', 'graph_a': 'sha256:' + hashlib.sha256(self.graph).hexdigest(),
            'graph_b': 'sha256:' + hashlib.sha256(new).hexdigest(),
            'outcomes': [{'kind': 'remove', 'from': ['newsletter-joined']}],
            'steps': [{'kind': 'remove', 'from': ['offer-newsletter']}]})
        state = {'met': ['newsletter-joined', 'identity-shown'], 'ruled_out': []}
        self.assertEqual(self.vazhi.migrate(self.graph, new, change_map, {'state': state}), {
            'status': 'ok', 'state': {'met': ['identity-shown'], 'ruled_out': []}, 'candidates': [],
            'removed': [{'outcome': 'newsletter-joined', 'set': 'met'}]})
        with self.assertRaises(Refused) as caught:
            self.vazhi.migrate(self.graph, new, change_map, {'step': 'offer-newsletter'})
        self.assertEqual((caught.exception.reason, caught.exception.subject),
                         ('removed-step', {'kind': 'step', 'id': 'offer-newsletter'}))

    def test_compare(self):
        # The same version two times, with one scenario: nothing changed (V-11), and the list of turn 1.
        scenarios = json.dumps({'vazhi': 'scenarios/1', 'scenarios': [
            {'id': 'no-fact', 'state': EMPTY['state'], 'expect': {'first': ['ask-address']}}]})
        result = self.vazhi.compare(self.graph, self.table, self.graph, self.table, scenarios)
        self.assertEqual((result['class'], result['structure'], result['values']), ('none', [], []))
        [scenario] = result['scenarios']
        self.assertEqual((scenario['changes'], scenario['b']['expect']), ([], {'first': 'passed'}))
        with self.assertRaises(Refused) as caught:
            self.vazhi.compare(self.graph, self.table, '[]', self.table)
        self.assertEqual((caught.exception.reason, caught.exception.input), ('unknown-format', 'graph_b'))

    def test_compare_with_the_largest_lists(self):
        # 100 scenarios, 1024 possible steps and IDs of 64 bytes: the limit of the caller accepts the result.
        outcome, actor = 'o' * 64, 'a' * 64
        steps = ['s' * 60 + '%04d' % i for i in range(1024)]
        graph = json.dumps({'vazhi': 'graph/1', 'outcomes': [{'id': outcome, 'worth': '1'}], 'steps': [
            {'id': step, 'meets': outcome, 'cost': '0', 'actor': actor} for step in steps]})
        table = json.dumps({'vazhi': 'table/1', 'outcomes': [{'id': outcome, 'probability': '0.5'}],
                            'steps': [{'id': step, 'success': '0.9'} for step in steps]})
        scenarios = json.dumps({'vazhi': 'scenarios/1', 'scenarios': [
            {'id': 'scenario-%d' % i, 'state': EMPTY['state']} for i in range(100)]})
        result = self.vazhi.compare(graph, table, graph, table, scenarios)
        self.assertEqual((result['class'], len(result['scenarios'])), ('none', 100))
        for scenario in result['scenarios']:
            self.assertEqual((len(scenario['a']['list']), len(scenario['b']['list'])), (1024, 1024))


if __name__ == '__main__':
    unittest.main()
