"""Fixture proof for the proposed #36/#35 design, independent of the core.

This observes the synthetic example only. The new operations and their
complete conformance vectors wait for the owner decision on the formats.
"""
import hashlib
import json
import unittest
from collections import Counter
from fractions import Fraction
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
FIXTURES = ROOT/'docs/designs/fixtures'
VERSION_KEY = ('rule', 'graph', 'table')
COMMON = {'vazhi', 'kind', *VERSION_KEY}
REQUIRED = {
    'response': {'possible', 'list', 'suggested', 'offered'},
    'step': {'step', 'position', 'offered', 'result'},
    'end': {'outcome', 'result', 'needs'},
    'refusal': {'operation', 'reason', 'subject_status'},
    'question': {'answer'},
}


def digest(data):
    return 'sha256:'+hashlib.sha256(data).hexdigest()


def check_fixture_record(record, batch):
    if any(record[name] != batch[name] for name in VERSION_KEY):
        raise ValueError('aggregate-version-mismatch')
    required = COMMON | REQUIRED[record['kind']]
    allowed = required | {'cost'} if record['kind'] == 'step' else required
    if record['kind'] == 'refusal' and record['subject_status'] == 'declared':
        required = allowed = required | {'subject'}
    if not required <= record.keys() <= allowed:
        raise ValueError('invalid-observation')


def contribution(records):
    """Independent counts for the published fixture projection, using integer units."""
    counts = Counter()
    for record in records:
        kind = record['kind']
        if kind == 'response':
            counts['responses'] += 1
            counts['empty_lists'] += not record['list']
            for field in ('possible', 'list', 'suggested', 'offered'):
                counts['ask-address', field] += 'ask-address' in record[field]
            for position, step in enumerate(record['list'], 1):
                if step == 'ask-address':
                    counts['position', str(position)] += 1
        elif kind == 'step' and record['step'] == 'ask-address':
            position = 'unlisted' if record['position'] == 'unlisted' else 'listed'
            offer = 'offered' if record['offered'] == 'yes' else 'not-offered'
            cell = position+'-'+offer
            cost_known = 'cost' in record
            fields = {'done': 1, 'successful': record['result'] == 'met', 'cost_known': cost_known,
                      'cost_millionths': int(Fraction(record['cost'])*10**6) if cost_known else 0}
            for field, count in fields.items():
                counts['ask-address', field] += count
                counts['action', cell, field] += count
        elif kind == 'end' and record['outcome'] == 'card-issued':
            counts['ended'] += 1
            counts['met'] += record['result'] == 'met'
            counts['all_needs_met'] += all(n['result'] == 'met' for n in record['needs'])
            for need in record['needs']:
                counts['need', need['outcome']] += need['result'] == 'met'
        elif kind == 'question':
            counts['question', record['answer'][0] if record['answer'] else 'none'] += 1
        elif kind == 'refusal':
            counts['refusal', record['operation'], record['reason'], record['subject_status']] += 1
    return counts


class ObservationDesignFixtureTest(unittest.TestCase):
    def setUp(self):
        self.example = json.loads((FIXTURES/'aggregate-example.json').read_bytes())
        self.batch = self.example['batch']
        self.records = self.batch['records']

    def test_counts_and_partition(self):
        for record in self.records:
            check_fixture_record(record, self.batch)
        expected = self.example['expected_projection']
        actual = contribution(self.records)
        self.assertEqual(actual, contribution(list(reversed(self.records))))
        self.assertEqual(actual, contribution(self.records[:6])+contribution(self.records[6:]))
        self.assertEqual(contribution(self.records*2), actual+actual)
        for field in ('responses', 'empty_lists'):
            self.assertEqual(str(actual[field]), expected[field])
        step = expected['ask-address']
        for field in ('possible', 'suggested', 'offered', 'done', 'successful', 'cost_known', 'cost_millionths'):
            self.assertEqual(str(actual['ask-address', field]), step[field])
        self.assertEqual(str(actual['ask-address', 'list']), step['listed'])
        self.assertEqual({key[1]: str(value) for key, value in actual.items()
                          if isinstance(key, tuple) and key[0] == 'position'}, step['positions'])
        for cell, values in step['actions'].items():
            self.assertEqual([str(actual['action', cell, field]) for field in self.example['action_cell_order']], values)
        outcome = expected['card-issued']
        for field in ('ended', 'met', 'all_needs_met'):
            self.assertEqual(str(actual[field]), outcome[field])
        for need, value in outcome['needs'].items():
            self.assertEqual(str(actual['need', need]), value)
        for answer, value in expected['question'].items():
            self.assertEqual(str(actual['question', answer]), value)
        self.assertEqual(sorted(str(value) for key, value in actual.items()
                                if isinstance(key, tuple) and key[0] == 'refusal'), expected['refusal_counts'])

    def test_closed_members_and_version(self):
        for variant in self.example['negative_variants']:
            original = self.records[variant['record_index']]
            field = variant.get('add_member', variant.get('replace_member'))
            check_fixture_record(original, self.batch)
            with self.assertRaisesRegex(ValueError, variant['reason']):
                check_fixture_record({**original, field: variant['value']}, self.batch)

    def test_large_cost_sum(self):
        record = {**self.records[2], 'cost': '999999999.999999'}
        self.assertEqual(contribution([record, record])['ask-address', 'cost_millionths'], 1999999999999998)

    def test_version_keys(self):
        base_bytes = (FIXTURES/'version-base.json').read_bytes()
        base = json.loads(base_bytes)
        candidate = json.loads((FIXTURES/'version-candidate.json').read_bytes())
        graph = (ROOT/'examples/library-desk/graph.json').read_bytes()
        table = (ROOT/'examples/library-desk/table.json').read_bytes()
        candidate_table = (FIXTURES/'table-candidate.json').read_bytes()
        self.assertEqual(base['graph'], digest(graph))
        self.assertEqual(base['table'], digest(table))
        self.assertEqual({name: base[name] for name in VERSION_KEY},
                         {name: self.batch[name] for name in VERSION_KEY})
        self.assertEqual(candidate['base'], digest(base_bytes))
        self.assertEqual(candidate['graph'], base['graph'])
        self.assertEqual(candidate['table'], digest(candidate_table))
        self.assertNotEqual(candidate['table'], base['table'])
        self.assertNotEqual(candidate['table'], digest(candidate_table+b' '))
        self.assertEqual(candidate['evidence'][0]['digest'], digest((FIXTURES/'aggregate-example.json').read_bytes()))


if __name__ == '__main__':
    unittest.main()
