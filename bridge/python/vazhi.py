"""The Python caller of the vazhi command.

The caller starts the command `vazhi` of bridge/cmd/vazhi for each call, with a list of arguments, no shell and a
time limit. It sends one call of the format bridge/1 and reads one result. It uses only the Python standard
library. bridge/README.md gives the format.

Each operation method returns the result as a dict when its status is `ok`. A refusal of the core raises
`Refused`, with the reason code. A fault of the call or of the command raises `BridgeError`: it is not a refusal
(X-8), and it has no reason code.
"""
import base64
import json
import subprocess

MARKER = 'bridge/1'
# The inputs that are files: their exact bytes go into the call (C-2, D-6).
FILES = ('graph', 'table', 'graph_a', 'table_a', 'graph_b', 'table_b', 'scenarios', 'notes', 'map', 'base', 'base_graph')
# The command writes one result. The largest one is a result of compare: 100 scenarios with two lists of 1024
# entries (K-4, C-10). An entry has fewer than 300 bytes, so the lists have fewer than 62 million bytes.
MAX_OUTPUT = 128 << 20


class BridgeError(Exception):
    """A fault of the call or of the command. It is not a refusal of the core (X-8)."""


class Refused(Exception):
    """A refusal of the core (X-3). `reason` is the reason code of X-9, and `result` is the full result."""

    def __init__(self, result):
        self.result = result
        self.reason = result['reason']
        self.input = result['input']
        self.subject = result.get('subject')
        super().__init__('%s (%s)' % (self.reason, self.input))


def _bytes(name, value, objects):
    """Gives the exact bytes of an input. A request and a receipt can also be a dict, which the caller encodes."""
    if isinstance(value, (bytes, bytearray)):
        return bytes(value)
    if isinstance(value, str):
        return value.encode('utf-8')
    if objects and isinstance(value, dict):
        return json.dumps(value, ensure_ascii=False, separators=(',', ':')).encode('utf-8')
    raise TypeError('%s must be bytes or str%s' % (name, ' or dict' if objects else ''))


def _constant(name):
    raise ValueError('the value %s is not strict JSON' % name)


class Vazhi:
    """Calls the vazhi command. `command` is the list of arguments that starts it, with no shell."""

    def __init__(self, command, timeout=10.0):
        if isinstance(command, (str, bytes)) or not command:
            raise TypeError('command must be a list of arguments, not a string')
        self.command = [str(x) for x in command]
        self.timeout = timeout

    def call(self, operation, graph=None, table=None, request=None, receipt=None, **files):
        """Runs one call and returns the result as a dict, also for a refusal. The keyword arguments graph_a,
        table_a, graph_b, table_b and scenarios are the files of compare (V-1), and notes is the file of check-notes
        (L-6). migrate has graph_a, graph_b and map (M-4). check-version can have notes_files, a dict with one file
        for each role, and scenarios, base, base_graph and map (W-7)."""
        notes_files = files.pop('notes_files', None)
        unknown = set(files) - set(FILES)
        if unknown:
            raise TypeError('unknown inputs: %s' % ', '.join(sorted(unknown)))
        inputs = dict(files, graph=graph, table=table, request=request, receipt=receipt)
        message = {'vazhi': MARKER, 'operation': operation}
        for name, value in inputs.items():
            if value is not None:
                encoded = _bytes(name, value, name not in FILES)
                message[name] = base64.b64encode(encoded).decode('ascii')
        if notes_files is not None:
            if not isinstance(notes_files, dict) or not all(isinstance(role, str) for role in notes_files):
                raise TypeError('notes_files must be a dict with one file for each role')
            message['notes_files'] = {role: base64.b64encode(_bytes('notes_files', data, False)).decode('ascii')
                                      for role, data in notes_files.items()}
        try:
            done = subprocess.run(self.command, input=json.dumps(message).encode('ascii'), capture_output=True,
                                  timeout=self.timeout, shell=False, check=False)
        except subprocess.TimeoutExpired:
            raise BridgeError('the command did not end in %s seconds' % self.timeout) from None
        except OSError as error:
            raise BridgeError('the command did not start: %s' % error) from None
        if done.returncode != 0:
            text = done.stderr.decode('utf-8', 'replace').strip()[:500]
            raise BridgeError('the command ended with the exit code %d: %s' % (done.returncode, text))
        if len(done.stdout) > MAX_OUTPUT:
            raise BridgeError('the result has more than %d bytes' % MAX_OUTPUT)
        try:
            result = json.loads(done.stdout.decode('utf-8'), parse_constant=_constant)
        except ValueError as error:
            raise BridgeError('the result is not one strict JSON value: %s' % error) from None
        if not isinstance(result, dict) or result.get('status') not in ('ok', 'refused'):
            raise BridgeError('the result is not an object with the status ok or refused (X-1)')
        if result['status'] == 'refused' and not (isinstance(result.get('reason'), str)
                                                  and isinstance(result.get('input'), str)):
            raise BridgeError('the refusal has no reason code or no input (X-3)')
        return result

    def _ok(self, result):
        if result['status'] == 'refused':
            raise Refused(result)
        return result

    def check(self, graph, table):
        return self._ok(self.call('check', graph, table))

    def act(self, graph, table, request):
        return self._ok(self.call('act', graph, table, request=request))

    def rank(self, graph, table, request):
        return self._ok(self.call('rank', graph, table, request=request))

    def explain(self, graph, table, request):
        return self._ok(self.call('explain', graph, table, request=request))

    def suggest(self, graph, table, request):
        return self._ok(self.call('suggest', graph, table, request=request))

    def replay(self, graph, table, receipt):
        return self._ok(self.call('replay', graph, table, receipt=receipt))

    def aggregate(self, graph, table, batch):
        return self._ok(self.call('aggregate', graph, table, request=batch))

    def add_aggregates(self, graph, table, request):
        return self._ok(self.call('add-aggregates', graph, table, request=request))

    def aggregate_view(self, graph, table, request):
        return self._ok(self.call('aggregate-view', graph, table, request=request))

    def check_export(self, graph, table, record):
        return self._ok(self.call('check-export', graph, table, request=record))

    def check_version(self, graph, table, record, notes_files=None, scenarios=None, base=None, base_graph=None,
                      change_map=None):
        return self._ok(self.call('check-version', graph, table, request=record, notes_files=notes_files,
                                  scenarios=scenarios, base=base, base_graph=base_graph, map=change_map))

    def check_notes(self, graph, table, notes, request=None):
        return self._ok(self.call('check-notes', graph, table, request=request, notes=notes))

    def migrate(self, graph_a, graph_b, change_map, request):
        return self._ok(self.call('migrate', request=request, graph_a=graph_a, graph_b=graph_b, map=change_map))

    def compare(self, graph_a, table_a, graph_b, table_b, scenarios=None):
        return self._ok(self.call('compare', graph_a=graph_a, table_a=table_a, graph_b=graph_b, table_b=table_b,
                                  scenarios=scenarios))
