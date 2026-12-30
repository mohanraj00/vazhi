"""Independent evidence for #36/#35 fixtures and conformance vector values.

The historical synthetic projection has its own descriptive count labels.
The conformance calculations below check the O-6 wire keys and the exact
version record digests without invoking a Vazhi implementation.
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


CONFORMANCE = ROOT/'conformance'


def vector_value(form):
    if 'json' in form:
        return form['json']
    return json.loads(form['text'])


def vector_counts(records, graph):
    """Independent O-2 to O-6 sums for the exact conformance input records."""
    result = Counter()
    outcomes = {outcome['id']: outcome for outcome in graph['outcomes']}
    for record in records:
        kind = record['kind']
        if kind == 'response':
            result['version', 'responses'] += 1
            result['version', 'empty-lists'] += not record['list']
            for source, metric in (('possible', 'possible'), ('list', 'listed'),
                                   ('suggested', 'suggested'), ('offered', 'offered')):
                for ident in record[source]:
                    result['step', ident, metric] += 1
            for position, ident in enumerate(record['list'], 1):
                result['position', ident, str(position)] += 1
        elif kind == 'step':
            ident = record['step']
            position = 'unlisted' if record['position'] == 'unlisted' else 'listed'
            cell = position + ('-offered' if record['offered'] == 'yes' else '-not-offered')
            values = {'done': 1, 'successful': int(record['result'] == 'met')}
            if 'cost' in record:
                units = Fraction(record['cost']) * 1000000
                assert units.denominator == 1
                values.update({'cost-known': 1, 'cost-millionths': units.numerator})
            for metric, value in values.items():
                result['step', ident, metric] += value
                result['action', ident, cell, metric] += value
        elif kind == 'end':
            ident = record['outcome']
            met = {need['outcome'] for need in record['needs'] if need['result'] == 'met'}
            groups = outcomes[ident].get('needs', [])
            result['outcome', ident, 'ended'] += 1
            result['outcome', ident, 'met'] += record['result'] == 'met'
            result['outcome', ident, 'all-needs-met'] += all(
                set(group['all_of']) <= met if 'all_of' in group else bool(set(group['any_of']) & met)
                for group in groups)
            for need in met:
                result['need-met', ident, need] += 1
        elif kind == 'question':
            result[('question', *record['answer'])] += 1
        elif kind == 'refusal':
            key = ('refusal', record['operation'], record['reason'], record['subject_status'])
            if 'subject' in record:
                key += (record['subject']['kind'], record['subject']['id'])
            result[key] += 1
        else:
            raise AssertionError(kind)
    return +result


def read_counts(aggregate):
    return Counter({tuple(row['key']): int(row['count']) for row in aggregate['counts']})


def count_rows(counts):
    return [{'key': list(key), 'count': str(value)} for key, value in sorted(counts.items()) if value]


class ObservationConformanceValueTest(unittest.TestCase):
    def test_version_digests(self):
        for path in (CONFORMANCE/'vectors/16-version').glob('*.json'):
            vector = json.loads(path.read_bytes())
            if vector['expected']['status'] != 'ok':
                continue
            with self.subTest(vector=vector['id']):
                record = vector['request']['text'].encode('utf-8')
                parsed = json.loads(record)
                for name in ('graph', 'table'):
                    data = (CONFORMANCE/vector[name]['file']).read_bytes()
                    self.assertEqual(parsed[name], digest(data))
                self.assertEqual(vector['expected']['version'], digest(record))

    def test_wire_count_values(self):
        for path in (CONFORMANCE/'vectors/17-observation').glob('*.json'):
            vector = json.loads(path.read_bytes())
            if vector['expected']['status'] != 'ok':
                continue
            request = vector_value(vector['request'])
            operation = vector['operation']
            with self.subTest(vector=vector['id']):
                if operation == 'aggregate':
                    graph = json.loads((CONFORMANCE/vector['graph']['file']).read_bytes())
                    actual = vector_counts(request['records'], graph)
                    self.assertEqual(vector['expected']['aggregate']['counts'], count_rows(actual))
                elif operation == 'add-aggregates':
                    actual = read_counts(request['a']) + read_counts(request['b'])
                    self.assertEqual(vector['expected']['aggregate']['counts'], count_rows(actual))
                elif operation == 'aggregate-view':
                    counts = read_counts(request['aggregate'])
                    rows = []
                    for evidence in sorted(request['distinct'], key=lambda row: (row['step'], row['cell'])):
                        step, cell = evidence['step'], evidence['cell']
                        if request['breakdown'] == 'step-by-offer':
                            value = counts['action', step, 'listed-'+cell, 'done'] + counts['action', step, 'unlisted-'+cell, 'done']
                        else:
                            success = counts['step', step, 'successful']
                            value = success if cell == 'met' else counts['step', step, 'done'] - success
                        minimum = int(request['minimum_release'])
                        shown = str(value) if min(value, int(evidence['count'])) >= minimum else 'small'
                        rows.append({'step': step, 'cell': cell, 'count': shown})
                    self.assertEqual(vector['expected']['view']['cells'], rows)


if __name__ == '__main__':
    unittest.main()
