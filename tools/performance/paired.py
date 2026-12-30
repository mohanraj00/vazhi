"""Compare two #69 run records, including the independent result keys."""
import argparse
import json
from pathlib import Path

from measure import summary
from workloads import digest, encode


def load_run(directory):
    plan = json.loads((directory/'plan.json').read_bytes())
    env = json.loads((directory/'environment.json').read_bytes())
    rows = [json.loads(line) for line in (directory/'attempts.jsonl').read_bytes().splitlines()]
    if env['workload_digest'] != digest(encode(plan)):
        raise ValueError('run has a different workload digest')
    cells = {(c['case'], c['operation']): c for c in plan['cells']}
    seen = set()
    for row in rows:
        cell = cells[(row['case'], row['operation'])]
        key = (row['runtime'], row['case'], row['operation'], row['attempt'])
        if key in seen or row['runtime'] not in ('native', 'wasm') or not 1 <= row['attempt'] <= cell['attempts']:
            raise ValueError('duplicate or unplanned attempt')
        seen.add(key)
        if row['outcome'] in ('ok', 'expected-refusal') and row['output_digest'] != cell['expected']:
            raise ValueError('successful attempt disagrees with independent key')
    return plan, env, rows


def paired(baseline, candidate):
    plan, before_env, before = load_run(baseline)
    after_plan, after_env, after = load_run(candidate)
    if before_env['revision'] != plan['baseline_sha'] or after_plan != plan:
        raise ValueError('baseline revision or frozen plan differs')
    fields = ('go', 'node', 'python', 'platform', 'cpu_count', 'cpu', 'ram_bytes', 'wasm_exec_digest',
              'runner_digest', 'oracle_digest', 'adapter_digest', 'runner_image_os', 'runner_image_version')
    environment_changes = {name: [before_env.get(name), after_env.get(name)] for name in fields
                           if before_env.get(name) != after_env.get(name)}
    left, right = summary(before, plan), summary(after, plan)
    paired_cells = []
    for a, b in zip(left, right):
        changes = {}
        for metric in ('p50_ns', 'p95_ns', 'p99_ns', 'min_ns', 'max_ns', 'peak_rss_bytes'):
            if a[metric] is not None and b[metric] is not None:
                changes[metric] = b[metric]-a[metric]
        paired_cells.append({'baseline': a, 'candidate': b, 'candidate_minus_baseline': changes})
    # A rule-preserving optimization must preserve complete output bytes on
    # the same runtime. Compare every eligible attempt, not only the first.
    def hashes(rows):
        result = {}
        for row in rows:
            if row['outcome'] in ('ok', 'expected-refusal'):
                key = (row['runtime'], row['case'], row['operation'])
                result.setdefault(key, set()).add(row['stdout_digest'])
        return result
    before_hash, after_hash = hashes(before), hashes(after)
    byte_mismatches = [list(key) for key in sorted(before_hash.keys() | after_hash.keys())
                       if key in before_hash and key in after_hash and
                       (before_hash[key] != after_hash[key] or len(before_hash[key]) != 1)]
    missing_keys = [list(key) for key in sorted(before_hash.keys() ^ after_hash.keys())]
    unsuccessful = any(any(n for code, n in cell['outcomes'].items() if code not in ('ok', 'expected-refusal'))
                       for cell in left+right)
    return {'baseline': before_env, 'candidate': after_env, 'environment_changes': environment_changes,
            'byte_mismatches': byte_mismatches, 'unmatched_result_keys': missing_keys,
            'has_failed_or_missing_attempts': unsuccessful, 'cells': paired_cells}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('baseline', type=Path)
    parser.add_argument('candidate', type=Path)
    args = parser.parse_args()
    result = paired(args.baseline, args.candidate)
    print(json.dumps(result, indent=2))
    return int(bool(result['environment_changes'] or result['byte_mismatches'] or result['unmatched_result_keys']
                    or result['has_failed_or_missing_attempts']))


if __name__ == '__main__':
    raise SystemExit(main())
