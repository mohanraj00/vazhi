"""Tests of the device form. make check gives the paths in these environment variables:

- VAZHI_WASM: the WebAssembly build of bridge/device.
- VAZHI_WASM_EXEC: wasm_exec.js of the Go tool chain that made the build.
- VAZHI_COMMAND: the bridge command of bridge/cmd/vazhi.
- VAZHI_BROWSER: optional. The browser for the page test. If it is not set, the test looks for Chrome or Chromium.

Node.js runs the device form in conform.mjs. The page test runs the example page in a headless browser.
"""
import base64
import html
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile
import unittest

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
sys.path.insert(0, str(HERE))
sys.path.insert(0, str(ROOT / 'conformance'))
sys.path.insert(0, str(ROOT / 'bridge' / 'python'))
import run  # noqa: E402
from vazhi import Vazhi  # noqa: E402
import make_page  # noqa: E402

DESK = ROOT / 'examples' / 'library-desk'
# The list of turn 1 in examples/library-desk/expected.txt, which comes from a calculation by hand.
DESK_LIST = [('ask-address', '2.716000'), ('ask-identity', '0.993500'), ('offer-newsletter', '0.100000')]
BROWSERS = ['google-chrome', 'google-chrome-stable', 'chromium', 'chromium-browser',
            '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome']


def environment(name):
    value = os.environ.get(name)
    if not value:
        raise AssertionError('%s is not set: make check gives it' % name)
    return value


def compact(value):
    return json.dumps(value, ensure_ascii=False, separators=(',', ':')).encode('utf-8')


class Device:
    """Runs one call through conform.mjs, the JavaScript caller and the WebAssembly build."""

    def __init__(self, wasm, wasm_exec):
        self.command = ['node', str(HERE / 'conform.mjs'), wasm, wasm_exec]

    def call(self, operation, **inputs):
        message = {'operation': operation}
        message.update({name: base64.b64encode(value).decode('ascii') for name, value in inputs.items()})
        done = subprocess.run(self.command, input=json.dumps(message).encode('ascii'), capture_output=True,
                              timeout=120, check=False)
        if done.returncode != 0:
            raise AssertionError('the device form failed: %s' % done.stderr.decode('utf-8', 'replace'))
        return json.loads(done.stdout)


def receipt_vectors():
    """The vectors of rank, explain and suggest with the status ok. Each result has a receipt."""
    return [vector for vector in run.load_vectors()
            if vector['operation'] in ('rank', 'explain', 'suggest') and vector['expected']['status'] == 'ok']


class CrossReplayTest(unittest.TestCase):
    """A receipt of the device form passes replay of the command, and a receipt of the command passes replay of
    the device form."""

    def setUp(self):
        self.device = Device(environment('VAZHI_WASM'), environment('VAZHI_WASM_EXEC'))
        self.command = Vazhi([environment('VAZHI_COMMAND')], timeout=120)

    def test_each_receipt_of_a_vector(self):
        vectors = receipt_vectors()
        self.assertGreater(len(vectors), 40)
        for vector in vectors:
            with self.subTest(vector=vector['id']):
                inputs = {name: run.input_bytes(vector[name]) for name in ('graph', 'table', 'request')}
                from_device = self.device.call(vector['operation'], **inputs)
                from_command = self.command.call(vector['operation'], **inputs)
                self.assertEqual(from_device['status'], 'ok')
                self.assertEqual(from_device, from_command)
                graph, table = inputs['graph'], inputs['table']
                replayed = self.command.call('replay', graph, table, receipt=compact(from_device['receipt']))
                self.assertEqual(replayed['status'], 'ok', replayed)
                replayed = self.device.call('replay', graph=graph, table=table,
                                            receipt=compact(from_command['receipt']))
                self.assertEqual(replayed['status'], 'ok', replayed)


def find_browser():
    name = os.environ.get('VAZHI_BROWSER')
    if name:
        return name
    for candidate in BROWSERS:
        path = shutil.which(candidate) or (candidate if Path(candidate).is_file() else None)
        if path:
            return path
    raise AssertionError('no browser: set VAZHI_BROWSER to Chrome or Chromium')


class PageTest(unittest.TestCase):
    """The example page runs in a headless browser with no network and gets the list of the library desk."""

    def test_library_desk_page(self):
        wasm, wasm_exec = environment('VAZHI_WASM'), environment('VAZHI_WASM_EXEC')
        command = Vazhi([environment('VAZHI_COMMAND')])
        with tempfile.TemporaryDirectory() as directory:
            page = Path(directory) / 'page.html'
            page.write_text(make_page.page(Path(wasm).read_bytes(), Path(wasm_exec).read_text(encoding='utf-8')),
                            encoding='utf-8')
            arguments = [
                find_browser(), '--headless', '--disable-gpu', '--no-first-run', '--disable-extensions',
                '--disable-background-networking', '--disable-sync',
                '--user-data-dir=' + str(Path(directory) / 'profile'),
                # The network is off: each host name resolves to no address, and each request goes to a closed
                # port. The policy of the page also permits no request.
                '--host-resolver-rules=MAP * ~NOTFOUND', '--proxy-server=http://127.0.0.1:9',
                '--virtual-time-budget=60000', '--dump-dom', page.as_uri()]
            # The sandbox of the browser needs user namespaces, which some CI hosts do not permit. The page is
            # a local file that this test makes.
            if os.environ.get('VAZHI_BROWSER_NO_SANDBOX') == '1':
                arguments.insert(1, '--no-sandbox')
            done = subprocess.run(arguments, capture_output=True, timeout=180, check=False)
        self.assertEqual(done.returncode, 0, done.stderr.decode('utf-8', 'replace')[-2000:])
        found = re.search(r'<pre id="result">(.*?)</pre>', done.stdout.decode('utf-8'), re.S)
        self.assertIsNotNone(found, 'the page has no result')
        text = html.unescape(found.group(1))
        self.assertFalse(text.startswith('ERROR') or text == 'waiting', text)
        result = json.loads(text)
        self.assertEqual(result['status'], 'ok')
        self.assertEqual([(item['step'], item['score']) for item in result['list']], DESK_LIST)
        replayed = command.replay((DESK / 'graph.json').read_bytes(), (DESK / 'table.json').read_bytes(),
                                  compact(result['receipt']))
        self.assertEqual(replayed['status'], 'ok')


if __name__ == '__main__':
    unittest.main()
