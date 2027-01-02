#!/usr/bin/env python3
"""The conformance adapter of the bridge: it sends each call of the conformance runner through the Python caller.

Usage: conform.py <argument>... The arguments start the vazhi command. The adapter reads one call of the runner
(conformance/README.md), gives the decoded bytes to `Vazhi.call` and writes the result. A fault of the caller
gives no result and the exit code 2.
"""
import base64
import binascii
import json
from pathlib import Path
import sys

sys.path.insert(0, str(Path(__file__).resolve().parent))
from vazhi import BridgeError, Vazhi  # noqa: E402


def main(argv):
    if not argv:
        print('usage: conform.py <argument>...', file=sys.stderr)
        return 2
    try:
        message = json.loads(sys.stdin.buffer.read())
        inputs = {name: base64.b64decode(message[name], validate=True)
                  for name in ('graph', 'table', 'request', 'receipt', 'graph_a', 'table_a', 'graph_b', 'table_b',
                               'scenarios', 'notes', 'map', 'base', 'base_graph') if name in message}
        if 'notes_files' in message:
            inputs['notes_files'] = {role: base64.b64decode(data, validate=True)
                                     for role, data in message['notes_files'].items()}
        result = Vazhi(argv).call(message['operation'], **inputs)
    except (BridgeError, ValueError, KeyError, TypeError, binascii.Error) as error:
        print('conform.py: %s' % error, file=sys.stderr)
        return 2
    print(json.dumps(result))
    return 0


if __name__ == '__main__':
    sys.exit(main(sys.argv[1:]))
