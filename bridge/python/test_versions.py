"""A synthetic folder source and three turns across a version change (W-5)."""
import json
import os
from pathlib import Path
import tempfile
import unittest

from vazhi import Refused, Vazhi
from versions import FolderSource, VersionError, content_digest

ROOT = Path(__file__).resolve().parents[2]
FIXTURES = ROOT/'docs/designs/fixtures'
DESK = ROOT/'examples/library-desk'


@unittest.skipUnless(os.environ.get('VAZHI_COMMAND'), 'VAZHI_COMMAND gives no built command')
class VersionSourceTest(unittest.TestCase):
    def setUp(self):
        self.dir = tempfile.TemporaryDirectory()
        self.addCleanup(self.dir.cleanup)
        self.root = Path(self.dir.name).resolve()
        for name in ('records', 'objects'):
            (self.root/name).mkdir()
        self.vazhi = Vazhi([os.environ['VAZHI_COMMAND']])
        self.old, self.new = [self.put((FIXTURES/name).read_bytes(), 'records', '.json') for name in
                              ('version-base.json', 'version-candidate.json')]
        self.graph = self.put((DESK/'graph.json').read_bytes(), 'objects', '')
        self.table = self.put((DESK/'table.json').read_bytes(), 'objects', '')
        self.candidate = self.put((FIXTURES/'table-candidate.json').read_bytes(), 'objects', '')
        self.source = FolderSource(self.root, {'first': self.old, 'second': self.new}, self.vazhi)

    def put(self, data, folder, suffix):
        digest = content_digest(data)
        (self.root/folder/(digest[7:]+suffix)).write_bytes(data)
        return digest

    def test_three_reads_and_turns(self):
        self.assertEqual(self.source.select('first')[0], self.old)
        self.assertEqual(self.source.base(self.old), 'no-base')
        self.assertEqual(self.source.base(self.new), self.source.select('first'))
        receipts = []
        request = {'state': {'met': [], 'ruled_out': []}}
        for selector in ('first', 'second', 'second'):
            key, record = self.source.select(selector)
            pair = self.source.files(key)
            receipt = self.vazhi.rank(pair['graph'], pair['table'], request)['receipt']
            self.assertEqual(receipt['rule'], json.loads(record)['rule'])
            self.assertEqual(receipt['table'], json.loads(record)['table'])
            receipts.append(receipt)
        old = self.source.files(self.old)
        new = self.source.files(self.new)
        self.assertEqual(self.vazhi.replay(old['graph'], old['table'], receipts[0])['status'], 'ok')
        with self.assertRaises(Refused) as caught:
            self.vazhi.suggest(new['graph'], new['table'], {'receipt': receipts[0], 'suggested': ['ask-address']})
        self.assertEqual(caught.exception.reason, 'table-mismatch')
        self.assertEqual(self.vazhi.replay(new['graph'], new['table'], receipts[2])['status'], 'ok')

    def test_folder_fault_and_runtime_bundle(self):
        # The folder has the pair and record only; no evidence object is needed for a run-time read.
        self.assertEqual(self.source.files(self.new)['version'], self.new)
        path = self.root/'objects'/self.candidate[7:]
        original = path.read_bytes()
        path.write_bytes(original+b' ')
        with self.assertRaisesRegex(VersionError, 'version-file-mismatch'):
            self.source.files(self.new)
        path.unlink()
        with self.assertRaisesRegex(VersionError, 'version-file-missing'):
            self.source.files(self.new)
        path.write_bytes(original)
        self.assertEqual(self.source.files(self.new)['version'], self.new)
        with self.assertRaisesRegex(VersionError, 'invalid-version'):
            self.source.files('../outside')

    def whole_version(self):
        """A version with each file of W-6: the desk with the step ask-photo in place of ask-identity."""
        graph = (DESK/'graph.json').read_bytes().replace(b'"ask-identity"', b'"ask-photo"')
        table = (DESK/'table.json').read_bytes().replace(b'"ask-identity"', b'"ask-photo"')
        self.files = {
            'labels': json.dumps({'vazhi': 'notes/1', 'labels': [
                {'step': 'ask-photo', 'strings': {'title': 'Ask for a photo'}}]}).encode(),
            'sources': json.dumps({'vazhi': 'notes/1', 'worth_unknown': []}).encode(),
            'scenarios': json.dumps({'vazhi': 'scenarios/1', 'scenarios': [
                {'id': 'start', 'state': {'met': [], 'ruled_out': []}}]}).encode(),
            'map': json.dumps({'vazhi': 'change-map/1', 'graph_a': self.graph, 'graph_b': content_digest(graph),
                               'outcomes': [], 'steps': [
                                   {'kind': 'rename', 'from': ['ask-identity'], 'to': ['ask-photo']}]}).encode()}
        self.keys = {name: self.put(data, 'objects', '') for name, data in self.files.items()}
        record = {'vazhi': 'version/1', 'rule': '2', 'graph': self.put(graph, 'objects', ''),
                  'table': self.put(table, 'objects', ''), 'reason': 'operation', 'evidence': [], 'base': self.old,
                  'notes': [{'role': role, 'digest': self.keys[role]} for role in ('sources', 'labels')],
                  'scenarios': self.keys['scenarios'], 'map': self.keys['map']}
        return self.put(json.dumps(record).encode(), 'records', '.json')

    def remove(self, digest, folder='objects', suffix=''):
        (self.root/folder/(digest[7:]+suffix)).unlink()

    def test_files_of_a_whole_version(self):
        version = self.whole_version()
        found = self.source.files(version)
        self.assertEqual(found['absent'], [])
        self.assertEqual(found['notes_files'], {name: self.files[name] for name in ('labels', 'sources')})
        self.assertEqual((found['scenarios'], found['map']), (self.files['scenarios'], self.files['map']))
        self.assertEqual(found['base'], self.source.select('first')[1])
        self.assertEqual(found['base_graph'], (DESK/'graph.json').read_bytes())
        # The map and the base graph of the source are the inputs of migrate.
        moved = self.vazhi.migrate(found['base_graph'], found['graph'], found['map'], {'step': 'ask-identity'})
        self.assertEqual(moved['step'], 'ask-photo')

    def test_bundle_reports_each_absent_file(self):
        version = self.whole_version()
        for name in ('sources', 'scenarios', 'map'):
            self.remove(self.keys[name])
        self.remove(self.graph)
        self.remove(self.old, 'records', '.json')
        found = self.source.files(version)
        self.assertEqual(sorted(found), ['absent', 'graph', 'notes_files', 'record', 'table', 'version'])
        self.assertEqual(found['notes_files'], {'labels': self.files['labels']})
        self.assertEqual(found['absent'], [
            {'input': 'notes_files', 'role': 'sources', 'digest': self.keys['sources']},
            {'input': 'scenarios', 'digest': self.keys['scenarios']},
            {'input': 'base', 'digest': self.old},
            {'input': 'map', 'digest': self.keys['map']}])

    def test_faults_of_the_other_files(self):
        version = self.whole_version()
        for name in self.keys:
            path = self.root/'objects'/self.keys[name][7:]
            path.write_bytes(self.files[name]+b' ')
            with self.subTest(name), self.assertRaisesRegex(VersionError, 'version-file-mismatch'):
                self.source.files(version)
            path.write_bytes(self.files[name])
        # A map needs the base graph and the base record for its check.
        desk = (self.root/'objects'/self.graph[7:]).read_bytes()
        self.remove(self.graph)
        with self.assertRaisesRegex(VersionError, 'version-file-missing'):
            self.source.files(version)
        self.put(desk, 'objects', '')
        self.assertEqual(self.source.files(version)['absent'], [])
        self.remove(self.old, 'records', '.json')
        with self.assertRaisesRegex(VersionError, 'version-file-missing'):
            self.source.files(version)

    def test_a_file_that_fails_its_own_check(self):
        # An empty file is there, so it is not absent. It is not a notes file (L-6).
        record = {'vazhi': 'version/1', 'rule': '2', 'graph': self.graph, 'table': self.table, 'reason': 'research',
                  'evidence': [], 'notes': [{'role': 'labels', 'digest': self.put(b'', 'objects', '')}]}
        with self.assertRaisesRegex(VersionError, 'invalid-version'):
            self.source.files(self.put(json.dumps(record).encode(), 'records', '.json'))
