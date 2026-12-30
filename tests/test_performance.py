"""Tests of the independent #69 oracle and the measurement failure accounting."""
import json
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]/'tools/performance'))
from workloads import digest, encode, graph_case, oracle
from measure import attempt, summary
from paired import paired


class PerformanceTest(unittest.TestCase):
    def test_chain_oracle(self):
        graph, table, request = graph_case('chain-any', 3)
        for row in table['outcomes']:
            row['probability'] = '0.5'
        for row in table['steps']:
            row['success'] = '1'
        # (1-1/2)*(1+1/2+1/4)=7/8, (1-1/4)*(1+1/2)=9/8,
        # (1-1/8)=7/8. Subtract cost 1/10 from each.
        ranked, _ = oracle('chain-any', graph, table, request)
        self.assertEqual([(r['step'], r['score']) for r in ranked],
                         [('so-0002', '1.025000'), ('so-0001', '0.775000'), ('so-0003', '0.775000')])

    def test_planted_changed_ranking(self):
        expected = {'status': 'ok', 'list': [{'step': 'first'}, {'step': 'second'}]}
        changed = {**expected, 'list': list(reversed(expected['list']))}
        for result, outcome in [(expected, 'ok'), (changed, 'wrong-result')]:
            argv = [sys.executable, '-c', 'print('+repr(json.dumps(result))+')']
            row, _, _ = attempt(argv, b'', expected, 2)
            self.assertEqual(row['outcome'], outcome)

    def test_refusal_timeout_and_missing(self):
        expected = {'status': 'refused', 'reason': 'list-mismatch', 'input': 'receipt'}
        row, _, _ = attempt([sys.executable, '-c', 'print('+repr(json.dumps(expected))+')'], b'', expected, 2)
        self.assertEqual(row['outcome'], 'expected-refusal')
        timeout, _, _ = attempt([sys.executable, '-c', 'import time; time.sleep(10)'], b'', expected, .1)
        self.assertEqual(timeout['outcome'], 'timeout')
        for item in (row, timeout):
            item.update(runtime='native', case='chain', operation='rank')
        plan = {'cells': [{'case': 'chain', 'operation': 'rank', 'attempts': 3}]}
        native, wasm = summary([row, timeout], plan)
        self.assertEqual(native['outcomes'], {'expected-refusal': 1, 'timeout': 1, 'missing': 1})
        self.assertEqual(wasm['outcomes'], {'missing': 3})
        self.assertIsNone(native['p95_ns'])


    def test_paired_report_checks_independent_key_and_bytes(self):
        expected = {'status': 'ok', 'warnings': []}
        key = digest(encode(expected))
        plan = {'baseline_sha': 'baseline', 'cells': [
            {'case': 'chain', 'operation': 'rank', 'attempts': 1, 'expected': key}]}
        with tempfile.TemporaryDirectory() as directory:
            base = Path(directory)/'base'
            candidate = Path(directory)/'candidate'
            for path in (base, candidate):
                path.mkdir()
                (path/'plan.json').write_bytes(encode(plan))
                (path/'environment.json').write_bytes(encode({
                    'revision': 'baseline' if path == base else 'candidate',
                    'workload_digest': digest(encode(plan))}))
                rows = [dict(runtime=runtime, case='chain', operation='rank', attempt=1,
                             outcome='ok', output_digest=key, stdout_digest=key,
                             elapsed_ns=1, peak_rss_bytes=10) for runtime in ('native', 'wasm')]
                (path/'attempts.jsonl').write_text(''.join(json.dumps(row)+'\n' for row in rows))
            self.assertFalse(paired(base, candidate)['has_failed_or_missing_attempts'])
            rows[0]['stdout_digest'] = digest(b'changed formatting')
            (candidate/'attempts.jsonl').write_text(''.join(json.dumps(row)+'\n' for row in rows))
            self.assertEqual(paired(base, candidate)['byte_mismatches'], [['native', 'chain', 'rank']])
            rows[0]['output_digest'] = digest(b'changed ranking')
            (candidate/'attempts.jsonl').write_text(''.join(json.dumps(row)+'\n' for row in rows))
            with self.assertRaisesRegex(ValueError, 'independent key'):
                paired(base, candidate)


if __name__ == '__main__':
    unittest.main()
