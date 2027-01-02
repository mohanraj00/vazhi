"""Tests of the device form. make check gives the paths in these environment variables:

- VAZHI_WASM: the WebAssembly build of bridge/device.
- VAZHI_WASM_EXEC: wasm_exec.js of the Go tool chain that made the build.
- VAZHI_COMMAND: the bridge command of bridge/cmd/vazhi.
- VAZHI_BROWSER: optional. The browser for the page test. If it is not set, the test looks for Chrome or Chromium.

Node.js runs the device form in conform.mjs. The page test runs the example page in a headless browser.
"""
import base64
import fcntl
import json
import os
from pathlib import Path
import select
import shutil
import signal
import subprocess
import sys
import tempfile
import time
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


class Browser:
    """A headless browser with no network. The test controls it through a pipe, so it opens no debugging port.

    Each wait has a limit in real time. A virtual time budget is not sufficient: the virtual clock can go to its
    end while the browser still compiles the build in real time (issue 75).
    """

    def __init__(self, directory):
        arguments = [
            find_browser(), '--headless', '--disable-gpu', '--no-first-run', '--disable-extensions',
            '--disable-background-networking', '--disable-sync', '--user-data-dir=' + str(Path(directory) / 'profile'),
            # The network is off: each host name resolves to no address, and each request goes to a closed
            # port. The policy of the page also permits no request.
            '--host-resolver-rules=MAP * ~NOTFOUND', '--proxy-server=http://127.0.0.1:9',
            '--remote-debugging-pipe', 'about:blank']
        # The sandbox of the browser needs user namespaces, which some CI hosts do not permit. The page is
        # a local file that this test makes.
        if os.environ.get('VAZHI_BROWSER_NO_SANDBOX') == '1':
            arguments.insert(1, '--no-sandbox')
        self.log = Path(directory) / 'browser.log'
        self.number, self.buffer = 0, b''
        commands, self.commands = os.pipe()
        self.answers, answers = os.pipe()

        def connect():
            # The browser reads commands from the file descriptor 3 and writes answers to 4.
            source, target = fcntl.fcntl(commands, fcntl.F_DUPFD, 10), fcntl.fcntl(answers, fcntl.F_DUPFD, 10)
            os.dup2(source, 3)
            os.dup2(target, 4)

        try:
            with self.log.open('wb') as log:
                self.process = subprocess.Popen(arguments, stdin=subprocess.DEVNULL, stdout=log, stderr=log,
                                                pass_fds=(3, 4), preexec_fn=connect, start_new_session=True)
        except BaseException:
            os.close(self.commands)
            os.close(self.answers)
            raise
        finally:
            os.close(commands)
            os.close(answers)

    def close(self):
        # The browser has more than one process. The group has each of them.
        try:
            os.killpg(self.process.pid, signal.SIGKILL)
        except ProcessLookupError:
            pass
        self.process.wait()
        os.close(self.commands)
        os.close(self.answers)

    def call(self, deadline, method, session=None, **params):
        """Sends one command and returns its result. Each message ends with a zero byte."""
        self.number += 1
        message = {'id': self.number, 'method': method, 'params': params}
        if session:
            message['sessionId'] = session
        os.write(self.commands, compact(message) + b'\0')
        while True:
            while b'\0' not in self.buffer:
                left = deadline - time.monotonic()
                if left <= 0 or not select.select([self.answers], [], [], left)[0]:
                    raise TimeoutError('the browser gave no answer to %s in time' % method)
                data = os.read(self.answers, 65536)
                if not data:
                    raise AssertionError('the browser stopped: ' + self.log.read_text('utf-8', 'replace')[-2000:])
                self.buffer += data
            text, self.buffer = self.buffer.split(b'\0', 1)
            answer = json.loads(text)
            if answer.get('id') == self.number:
                if 'error' in answer:
                    raise AssertionError('%s: %s' % (method, answer['error']))
                return answer['result']

    def result(self, page, seconds):
        """The text of the page when it is not `waiting`. The limit is in seconds of real time."""
        deadline = time.monotonic() + seconds
        late = None
        try:
            target = self.call(deadline, 'Target.createTarget', url=page.as_uri())['targetId']
            session = self.call(deadline, 'Target.attachToTarget', targetId=target, flatten=True)['sessionId']
            while time.monotonic() < deadline:
                value = self.call(deadline, 'Runtime.evaluate', session, returnByValue=True,
                                  expression="(document.getElementById('result') || {}).textContent")
                text = value['result'].get('value')
                if text is not None and text != 'waiting':
                    return text
                time.sleep(0.05)
        except TimeoutError as error:
            # The limit can also end while a command waits for its answer.
            late = error
        raise TimeoutError('the page gave no result in %s seconds' % seconds) from late


class PageTest(unittest.TestCase):
    """The example page runs in a headless browser with no network and gets the list of the library desk."""

    def setUp(self):
        self.page = make_page.page(Path(environment('VAZHI_WASM')).read_bytes(),
                                   Path(environment('VAZHI_WASM_EXEC')).read_text(encoding='utf-8'))

    def result(self, text, seconds=120):
        with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as directory:
            page = Path(directory) / 'page.html'
            page.write_text(text, encoding='utf-8')
            browser = Browser(directory)
            try:
                return browser.result(page, seconds)
            finally:
                browser.close()

    def check(self, text):
        self.assertFalse(text.startswith('ERROR'), text)
        result = json.loads(text)
        self.assertEqual(result['status'], 'ok')
        self.assertEqual([(item['step'], item['score']) for item in result['list']], DESK_LIST)
        return result

    def changed(self, old, new):
        self.assertEqual(self.page.count(old), 1)
        return self.page.replace(old, new)

    def test_library_desk_page(self):
        result = self.check(self.result(self.page))
        replayed = Vazhi([environment('VAZHI_COMMAND')]).replay(
            (DESK / 'graph.json').read_bytes(), (DESK / 'table.json').read_bytes(), compact(result['receipt']))
        self.assertEqual(replayed['status'], 'ok')

    def test_late_result(self):
        # The page waits for 3 seconds of real time before it starts the device form.
        load = "const device = await vazhiDevice.load(bytes('wasm'));"
        self.check(self.result(self.changed(load, 'await new Promise((done) => setTimeout(done, 3000)); ' + load)))

    def test_page_with_an_error(self):
        text = self.result(self.changed("vazhiDevice.load(bytes('wasm'))", "vazhiDevice.load(bytes('graph'))"))
        self.assertTrue(text.startswith('ERROR'), text)
        with self.assertRaises(AssertionError):
            self.check(text)

    def test_page_with_a_wrong_list(self):
        text = self.result(self.changed('met: []', "met: ['address-shown']"))
        self.assertEqual(json.loads(text)['status'], 'ok')
        with self.assertRaises(AssertionError):
            self.check(text)

    def test_page_with_no_result(self):
        with self.assertRaisesRegex(TimeoutError, 'the page gave no result in 3 seconds'):
            self.result(self.changed('out.textContent = JSON.stringify(result);', ''), 3)

    def test_limit_during_a_command(self):
        # The limit ends before the browser can answer the first command.
        with self.assertRaisesRegex(TimeoutError, 'the page gave no result in 0 seconds'):
            self.result(self.page, 0)


if __name__ == '__main__':
    unittest.main()
