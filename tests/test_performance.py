"""Tests of the independent #69 oracle and the measurement failure accounting."""
import json
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]/'tools/performance'))
from workloads import graph_case, oracle
from measure import attempt, summary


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


if __name__ == '__main__':
    unittest.main()
