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
