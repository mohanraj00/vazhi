// Call the release's device caller and WASM bytes, using a synchronous write
// so process exit cannot truncate a large JSON result on a pipe.
import {readFileSync, writeFileSync} from 'node:fs';
import vm from 'node:vm';

const [wasmPath, execPath, callerPath] = process.argv.slice(2);
try {
  if (!wasmPath || !execPath || !callerPath) {
    throw new Error('usage: node device-call.mjs <vazhi.wasm> <wasm_exec.js> <vazhi.js>');
  }
  vm.runInThisContext(readFileSync(execPath, 'utf8'), {filename: execPath});
  vm.runInThisContext(readFileSync(callerPath, 'utf8'), {filename: callerPath});
  const message = JSON.parse(readFileSync(0, 'utf8'));
  const inputs = {};
  for (const name of ['graph', 'table', 'request', 'receipt', 'graph_a', 'table_a', 'graph_b', 'table_b', 'scenarios']) {
    if (typeof message[name] === 'string') {
      inputs[name] = new Uint8Array(Buffer.from(message[name], 'base64'));
    }
  }
  const device = await globalThis.vazhiDevice.load(readFileSync(wasmPath));
  writeFileSync(1, JSON.stringify(device.call(message.operation, inputs)) + '\n');
  process.exit(0);
} catch (error) {
  writeFileSync(2, 'device-call.mjs: ' + (error && error.message) + '\n');
  process.exit(2);
}
