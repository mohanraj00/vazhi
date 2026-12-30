#!/usr/bin/env python3
"""Run frozen #69 calls serially, with a fresh process and a hard timeout."""
import argparse
import json
import math
import os
import platform
import re
import signal
import subprocess
import time
from collections import Counter, defaultdict
from pathlib import Path

from workloads import cases, digest, encode, manifest

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]


def command(*args, **kwargs):
    return subprocess.check_output(args, **kwargs).decode().strip()


def peak_rss(stderr):
    # Darwin time -l reports bytes; GNU time -v reports KiB.
    mac = re.search(rb'^\s*(\d+)\s+maximum resident set size', stderr, re.M)
    linux = re.search(rb'Maximum resident set size \(kbytes\):\s*(\d+)', stderr)
    return int(mac[1]) if mac else int(linux[1])*1024 if linux else None


def attempt(argv, body, expected, timeout):
    start = time.monotonic_ns()
    process = subprocess.Popen(argv, stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                               stderr=subprocess.PIPE, start_new_session=True)
    timed_out = False
    try:
        stdout, stderr = process.communicate(body, timeout=timeout)
    except subprocess.TimeoutExpired:
        timed_out = True
        os.killpg(process.pid, signal.SIGKILL)
        stdout, stderr = process.communicate()
    except BaseException:
        os.killpg(process.pid, signal.SIGKILL)
        process.communicate()
        raise
    elapsed = time.monotonic_ns()-start
    actual = None
    outcome = 'timeout' if timed_out else 'process-error' if process.returncode else 'invalid-result'
    if not timed_out and process.returncode == 0:
        try:
            actual = json.loads(stdout)
        except (UnicodeError, ValueError):
            pass
        else:
            if actual == expected:
                outcome = 'ok' if actual['status'] == 'ok' else 'expected-refusal'
            elif isinstance(actual, dict) and actual.get('status') == 'refused':
                outcome = 'unexpected-refusal'
            else:
                outcome = 'wrong-result'
    return {'elapsed_ns': elapsed, 'peak_rss_bytes': peak_rss(stderr), 'outcome': outcome,
            'exit': process.returncode, 'output_bytes': len(stdout),
            'output_digest': digest(encode(actual)) if actual is not None else None,
            'stdout_digest': digest(stdout),
            'reason': actual.get('reason') if isinstance(actual, dict) else None}, stdout, stderr


def summary(rows, plan):
    cells = defaultdict(list)
    for row in rows:
        cells[(row['runtime'], row['case'], row['operation'])].append(row)
    result = []
    for runtime in ('native', 'wasm'):
        for cell in plan['cells']:
            key = (runtime, cell['case'], cell['operation'])
            attempts = cells[key]
            counts = Counter(r['outcome'] for r in attempts)
            counts['missing'] = cell['attempts']-len(attempts)
            eligible = sorted(r['elapsed_ns'] for r in attempts if r['outcome'] == 'ok')
            memory = [r['peak_rss_bytes'] for r in attempts if r['peak_rss_bytes'] is not None]
            outcome_durations = {code: [r['elapsed_ns'] for r in attempts if r['outcome'] == code]
                                 for code in counts if code != 'missing'}
            item = dict(runtime=runtime, case=key[1], operation=key[2], planned=cell['attempts'],
                        outcomes=dict(counts), n=len(eligible), peak_rss_bytes=max(memory, default=None),
                        outcome_elapsed_ns={code: {'min': min(values), 'max': max(values), 'sum': sum(values)}
                                            for code, values in outcome_durations.items()},
                        memory_n=len(memory), total_elapsed_ns=sum(r['elapsed_ns'] for r in attempts))
            for name, minimum, quantile in [('p50', 2, .5), ('p95', 200, .95), ('p99', 200, .99)]:
                item[name+'_ns'] = eligible[math.ceil(len(eligible)*quantile)-1] if len(eligible) >= minimum else None
            item['min_ns'] = min(eligible, default=None)
            item['max_ns'] = max(eligible, default=None)
            result.append(item)
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('revision', help='Git revision to build')
    parser.add_argument('output', type=Path, help='New directory outside the checkout')
    args = parser.parse_args()
    out = args.output.resolve()
    if ROOT == out or ROOT in out.parents:
        parser.error('output must be outside the checkout')
    workloads = list(cases())
    plan = manifest(workloads)
    if plan != json.loads((HERE/'manifest.json').read_bytes()):
        raise SystemExit('frozen workload or expected result changed')
    sha = command('git', 'rev-parse', '--verify', args.revision+'^{commit}', cwd=ROOT)
    out.mkdir(parents=True, exist_ok=False)
    (out/'plan.json').write_bytes(encode(plan))
    # A preparation failure still has the frozen plan and all attempts
    # reported as missing. Preserve the failure record in this directory.
    (out/'attempts.jsonl').touch(exist_ok=False)
    (out/'summary.json').write_text(json.dumps(summary([], plan), indent=2)+'\n')
    (out/'completion.json').write_bytes(encode({'reason': 'preparation-incomplete', 'revision': sha}))
    source = out/'source'
    source.mkdir()
    archive = subprocess.check_output(['git', 'archive', sha], cwd=ROOT)
    subprocess.run(['tar', '-xf', '-', '-C', str(source)], input=archive, check=True)
    env = {**os.environ, 'GOPROXY': 'off'}
    native, wasm = out/'vazhi', out/'vazhi.wasm'
    flags = ['-trimpath', '-buildvcs=false', '-ldflags=-s']
    subprocess.run(['go', 'build', *flags, '-o', native, './cmd/vazhi'], cwd=source/'bridge', env=env, check=True, timeout=180)
    subprocess.run(['go', 'build', *flags, '-o', wasm, './device'], cwd=source/'bridge',
                   env={**env, 'GOOS': 'js', 'GOARCH': 'wasm'}, check=True, timeout=180)
    wasm_exec = Path(command('go', 'env', 'GOROOT'))/'lib/wasm/wasm_exec.js'
    adapter = HERE/'device-call.mjs'
    caller = source/'bridge/device/vazhi.js'
    runtimes = {'native': [str(native)], 'wasm': ['node', str(adapter), str(wasm), str(wasm_exec), str(caller)]}
    timing = ['/usr/bin/time', '-l' if platform.system() == 'Darwin' else '-v']
    system = {'revision': sha, 'requested_revision': args.revision, 'go': command('go', 'version'),
              'node': command('node', '--version'), 'python': platform.python_version(),
              'platform': platform.platform(), 'cpu_count': os.cpu_count(),
              'native_bytes': native.stat().st_size, 'wasm_bytes': wasm.stat().st_size,
              'native_digest': digest(native.read_bytes()), 'wasm_digest': digest(wasm.read_bytes()),
              'wasm_exec_digest': digest(wasm_exec.read_bytes()), 'adapter_digest': digest(adapter.read_bytes()), 'device_caller_digest': digest(caller.read_bytes()),
              'load_start': os.getloadavg(), 'runner_image_os': os.environ.get('ImageOS'),
              'runner_image_version': os.environ.get('ImageVersion'), 'started_utc': time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime()),
              'workload_digest': digest(encode(plan)),
              'runner_digest': digest(Path(__file__).read_bytes()),
              'oracle_digest': digest((HERE/'workloads.py').read_bytes())}
    if platform.system() == 'Darwin':
        system.update(cpu=command('sysctl', '-n', 'machdep.cpu.brand_string'),
                      ram_bytes=int(command('sysctl', '-n', 'hw.memsize')))
    elif platform.system() == 'Linux':
        cpuinfo = Path('/proc/cpuinfo').read_text()
        memory = Path('/proc/meminfo').read_text()
        cpu = re.search(r'^model name\s*:\s*(.+)$', cpuinfo, re.M)
        ram = re.search(r'^MemTotal:\s*(\d+) kB$', memory, re.M)
        system.update(cpu=cpu[1] if cpu else None, ram_bytes=int(ram[1])*1024 if ram else None)
    (out/'environment.json').write_bytes(encode(system))
    rows = []
    deadline = time.monotonic() + plan['run_budget_seconds']
    stop_reason = 'complete'
    try:
        with (out/'attempts.jsonl').open('a') as raw:
            for runtime, argv in runtimes.items():
                for label, operation, count, _, body, expected in workloads:
                    print(runtime, label, operation, count, flush=True)
                    for index in range(1, count+1):
                        remaining = deadline - time.monotonic()
                        if remaining <= 0:
                            stop_reason = 'run-budget'
                            return 1
                        started = time.monotonic_ns()
                        interrupted = False
                        try:
                            row, stdout, stderr = attempt(timing+argv, body, expected, min(remaining, plan['timeout_seconds']))
                        except KeyboardInterrupt:
                            interrupted = True
                            stdout, stderr = b'', b''
                            row = {'outcome': 'aborted', 'elapsed_ns': time.monotonic_ns()-started,
                                   'peak_rss_bytes': None, 'output_bytes': None, 'exit': None,
                                   'output_digest': None, 'stdout_digest': None, 'reason': None}
                        row.update(runtime=runtime, case=label, operation=operation, attempt=index)
                        rows.append(row)
                        raw.write(json.dumps(row)+'\n')
                        raw.flush()
                        if row['outcome'] not in ('ok', 'expected-refusal'):
                            name = f'{runtime}-{label}-{operation}-{index}'
                            (out/(name+'.stdout')).write_bytes(stdout)
                            (out/(name+'.stderr')).write_bytes(stderr)
                            print('  ', name, row['outcome'], flush=True)
                        if interrupted:
                            stop_reason = 'aborted'
                            raise KeyboardInterrupt
    except BaseException:
        if stop_reason == 'complete':
            stop_reason = 'error'
        raise
    finally:
        (out/'completion.json').write_bytes(encode({'reason': stop_reason, 'load_end': os.getloadavg(),
                                                    'finished_utc': time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime())}))
        (out/'summary.json').write_text(json.dumps(summary(rows, plan), indent=2)+'\n')
    return int(any(r['outcome'] not in ('ok', 'expected-refusal') for r in rows))


if __name__ == '__main__':
    raise SystemExit(main())
