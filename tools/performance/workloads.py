"""Synthetic workloads of issue #69. Expected results follow P-1/P-2, R-1 to R-13,
D-2/D-5/D-6, Y-2/Y-3 and V-3/V-8/V-11, using Python exact fractions.
No Vazhi executable is used here. The frozen manifest binds calls and results.
"""
import base64
import hashlib
import json
from fractions import Fraction as F


def encode(value):
    return json.dumps(value, separators=(',', ':'), sort_keys=True).encode()


def digest(data):
    return 'sha256:' + hashlib.sha256(data).hexdigest()


def rounded(value):
    units = round(value * 10**6)
    return ('-' if units < 0 else '') + f'{abs(units)//10**6}.{abs(units)%10**6:06d}'


def bridge(operation, **inputs):
    return encode({'vazhi': 'bridge/1', 'operation': operation,
                   **{key: base64.b64encode(value).decode() for key, value in inputs.items()}})


def graph_case(shape, n):
    ids = [f'o-{i:04d}' for i in range(1, n+1)]
    outcomes, steps, probabilities, success = [], [], [], []
    request = {'state': {'met': [], 'ruled_out': []}}
    for i, name in enumerate(ids):
        outcome = {'id': name, 'worth': '1'}
        if shape in ('chain-any', 'chain-all') and i:
            outcome['needs'] = [{shape.split('-')[1] + '_of': [ids[i-1]]}]
        elif shape == 'chain-fan' and i:
            outcome['needs'] = [{'any_of': [ids[i-1] if i < 999 else ids[997]]}]
        elif shape == 'wide' and i:
            outcome['needs'] = [{'all_of': [ids[0]]}]
        elif shape == 'nested' and i >= 16:
            # Disjoint binary subtrees, with alternating all/any groups.
            j = 2*(i-16)
            outcome['needs'] = [{('all_of' if i < 24 or i >= 28 else 'any_of'): ids[j:j+2]}]
        if shape == 'focus' and i == n-1:
            outcome['focus_worth'] = '4'
            request['focus'] = [name]
            request['state']['met'] = [ids[0]]
            request['state']['ruled_out'] = [ids[1]]
            request['unavailable'] = ['s'+ids[2]]
        outcomes.append(outcome)
        steps.append({'id': 's'+name, 'meets': name, 'cost': '0.1'})
        probabilities.append({'id': name, 'probability': '0.999999' if shape.startswith('chain') else '0.5'})
        success.append({'id': 's'+name, 'success': '0.9'})
    graph = {'vazhi': 'graph/2' if shape == 'focus' else 'graph/1', 'outcomes': outcomes, 'steps': steps}
    table = {'vazhi': 'table/1', 'outcomes': probabilities, 'steps': success}
    return graph, table, request


def oracle(shape, graph, table, request):
    outcomes = graph['outcomes']
    n = len(outcomes)
    ids = [o['id'] for o in outcomes]
    base = {o['id']: F(o['probability']) for o in table['outcomes']}
    met, ruled = map(set, (request['state']['met'], request['state']['ruled_out']))
    worth = {o['id']: F(o['worth']) + (F(o.get('focus_worth', '0')) if o['id'] in request.get('focus', []) else 0)
             for o in outcomes}

    def probabilities(facts):
        result = {}
        for o in outcomes:
            name = o['id']
            p = base[name]
            for group in o.get('needs', []):
                kind, needs = next(iter(group.items()))
                product = F(1)
                for need in needs:
                    product *= result[need] if kind == 'all_of' else 1-result[need]
                p *= product if kind == 'all_of' else 1-product
            result[name] = F(1) if name in facts else F(0) if name in ruled else p
        return result

    def expected_worth(probs):
        return sum(worth[name]*probs[name] for name in ids)

    p = probabilities(met)
    ew = expected_worth(p)
    steps = {s['meets']: s for s in graph['steps']}
    success = {s['id']: F(s['success']) for s in table['steps']}
    scores = []
    for i, name in enumerate(ids):
        if name in met or name in ruled or 's'+name in request.get('unavailable', []):
            continue
        if shape == 'chain-fan':
            b = base[name]
            # The first 999 outcomes form the chain. Each of the last 24
            # outcomes has outcome 998 as its single need.
            factor = (1-b**(999-i))/(1-b) if i < 999 else F(1)
            if i < 998:
                factor += 24*b**(998-i)
            gain = (1-p[name])*factor
        elif shape.startswith('chain'):
            # For position i+1, the change in each downstream probability is
            # (1 - p_i) * base**distance. Sum the finite geometric series.
            b = base[name]
            gain = (1-p[name]) * (1-b**(n-i))/(1-b)
        elif shape == 'wide':
            # Root change affects each leaf by base * root change; a leaf
            # changes only itself. All leaves are direct outcomes.
            gain = (1-p[name]) * (1+(n-1)*base[name] if i == 0 else 1)
        else:
            gain = expected_worth(probabilities(met | {name})) - ew
        if gain > 0:
            step = steps[name]
            scores.append((success[step['id']]*gain-F(step['cost']), step['id'], name))
    scores.sort(key=lambda entry: (-entry[0], entry[1]))
    return [{'step': step, 'meets': name, 'score': rounded(score)} for score, step, name in scores], [
        {'outcome': name, 'probability': rounded(p[name])} for name in ids]


# 200 attempts per representative cell. The boundary cells have one attempt
# per operation/runtime, due to the cost of the released 1000-outcome chain.
CASES = [('chain-any', 32, 200), ('wide', 32, 200), ('nested', 31, 200), ('focus', 16, 200),
         ('chain-any', 1000, 1), ('chain-all', 1000, 1), ('chain-fan', 1023, 1), ('chain-any', 1001, 1),
         ('wide', 1024, 1), ('wide', 1025, 1)]


def cases():
    for shape, n, count in CASES:
        label = f'{shape}-{n}'
        graph, table, request = graph_case(shape, n)
        g, t, q = map(encode, (graph, table, request))
        expected = None
        if n == 1001:
            expected = {'status': 'refused', 'reason': 'unfolded-size-exceeded', 'input': 'graph',
                        'subject': {'kind': 'outcome', 'id': 'o-1001'}}
        elif n == 1025:
            expected = {'status': 'refused', 'reason': 'too-many-items', 'input': 'graph'}
        details = {'shape': shape, 'outcomes': n, 'steps': n,
                   'need_entries': sum(len(ids) for o in graph['outcomes'] for group in o.get('needs', []) for ids in group.values()),
                   'graph': digest(g), 'table': digest(t), 'request': digest(q), 'state': digest(encode(request['state'])),
                   'graph_bytes': len(g), 'table_bytes': len(t), 'request_bytes': len(q)}
        if expected:
            yield label, 'rank', count, details, bridge('rank', graph=g, table=t, request=q), expected
            continue
        ranked, direct = oracle(shape, graph, table, request)
        receipt = {'vazhi': 'receipt/2', 'rule': '2', 'graph': digest(g), 'table': digest(t),
                   'state': request['state'], 'focus': request.get('focus', []),
                   'unavailable': request.get('unavailable', []), 'policy': 'best', 'list': ranked}
        expected = {'status': 'ok', 'warnings': [], 'list': ranked,
                    'summary': {**request['state'], 'direct': direct}, 'receipt': receipt}
        yield label, 'rank', count, details, bridge('rank', graph=g, table=t, request=q), expected
        yield label, 'replay', count, details, bridge('replay', graph=g, table=t, receipt=encode(receipt)), {'status': 'ok', 'warnings': []}
        scenario = {'id': 'catalogue', **request, 'expect': {'first': [ranked[0]['step']]}}
        scenarios = encode({'vazhi': 'scenarios/1', 'scenarios': [scenario]})
        version = {'graph': digest(g), 'table': digest(t)}
        side = {'status': 'ok', 'list': ranked, 'expect': {'first': 'passed'}}
        comparison = {'status': 'ok', 'class': 'none', 'a': version, 'b': version, 'structure': [], 'values': [],
                      'warning_changes': [], 'scenarios': [{'id': 'catalogue', 'a': side, 'b': side, 'changes': []}]}
        yield label, 'compare', count, details, bridge('compare', graph_a=g, table_a=t, graph_b=g, table_b=t, scenarios=scenarios), comparison
        if shape == 'focus':
            # Lower the focused step's success from 0.9 to 0.1. With worth 5,
            # gain 5/2, and cost 1/10 its score is 0.150000; other listed
            # steps score 0.350000. The first expectation now fails in B.
            table['steps'][-1]['success'] = '0.1'
            t_b = encode(table)
            ranked_b, _ = oracle(shape, graph, table, request)
            side_b = {'status': 'ok', 'list': ranked_b, 'expect': {'first': 'failed'}}
            changed = {**comparison, 'class': 'values', 'b': {'graph': digest(g), 'table': digest(t_b)},
                       'values': [{'code': 'success', 'step': ranked[0]['step'], 'a': '0.9', 'b': '0.1'}],
                       'scenarios': [{'id': 'catalogue', 'a': side, 'b': side_b,
                                      'changes': ['first-changed', 'reordered']}]}
            yield label, 'compare-changed', 1, {**details, 'table_b': digest(t_b), 'table_b_bytes': len(t_b)}, bridge(
                'compare', graph_a=g, table_a=t, graph_b=g, table_b=t_b, scenarios=scenarios), changed
        if n == 32 and shape == 'chain-any':
            bad = {**receipt, 'list': list(reversed(ranked))}
            yield label, 'replay-changed', 1, details, bridge('replay', graph=g, table=t, receipt=encode(bad)), {
                'status': 'refused', 'input': 'receipt', 'reason': 'list-mismatch'}


def manifest(workloads):
    return {'seed': 'none (fixed construction)', 'baseline_tag': 'v0.2.0',
            'baseline_sha': '47ce443eed9538f3a50c817c8ae792beb4068a73',
            'timeout_seconds': 90, 'run_budget_seconds': 1200, 'cells': [dict(case=label, operation=operation, attempts=count, **details,
                                                 call=digest(call), expected=digest(encode(expected)), call_bytes=len(call))
                                             for label, operation, count, details, call, expected in workloads]}


if __name__ == '__main__':
    print(json.dumps(manifest(cases()), indent=2))
