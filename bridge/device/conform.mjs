// The conformance adapter of the device form, for Node.js: it sends each call of the conformance runner through
// the JavaScript caller and the WebAssembly build.
//
// Usage: node conform.mjs <vazhi.wasm> <wasm_exec.js>. The adapter reads one call of the runner
// (conformance/README.md), gives the decoded bytes to Device.call and writes the result. A fault gives no result
// and the exit code 2.
import {readFileSync} from 'node:fs';
import {dirname, join} from 'node:path';
import {fileURLToPath} from 'node:url';
import vm from 'node:vm';

const [wasmPath, execPath] = process.argv.slice(2);
try {
  if (!wasmPath || !execPath) {
    throw new Error('usage: node conform.mjs <vazhi.wasm> <wasm_exec.js>');
  }
  vm.runInThisContext(readFileSync(execPath, 'utf8'), {filename: execPath});
  const here = dirname(fileURLToPath(import.meta.url));
  vm.runInThisContext(readFileSync(join(here, 'vazhi.js'), 'utf8'), {filename: 'vazhi.js'});
  const message = JSON.parse(readFileSync(0, 'utf8'));
  const inputs = {};
  for (const name of ['graph', 'table', 'request', 'receipt', 'graph_a', 'table_a', 'graph_b', 'table_b', 'scenarios', 'notes', 'map',
    'base', 'base_graph']) {
    if (typeof message[name] === 'string') {
      inputs[name] = new Uint8Array(Buffer.from(message[name], 'base64'));
    }
  }
  if (message.notes_files) {
    inputs.notes_files = Object.fromEntries(Object.entries(message.notes_files).map(
      ([role, data]) => [role, new Uint8Array(Buffer.from(data, 'base64'))]));
  }
  const device = await globalThis.vazhiDevice.load(readFileSync(wasmPath));
  process.stdout.write(JSON.stringify(device.call(message.operation, inputs)) + '\n');
  process.exit(0);
} catch (error) {
  process.stderr.write('conform.mjs: ' + (error && error.message) + '\n');
  process.exit(2);
}
