// The record of the size and the time of the device form, for Node.js. device/README.md gives the method.
//
// Usage: node measure.mjs <vazhi.wasm> <wasm_exec.js> [--start] [--command <vazhi command>]. The script writes one
// JSON object: the size of the build, the start time, and the time of rank for the library desk and for three chain
// graphs at the limits of C-10. With --start, it gives only the size, the start time and the library desk. With the
// command of the bridge, it also gives the time of the same call through the command and compares the results.
// Each time is from one run on one machine. The numbers are a record, not a claim of speed.
import {spawnSync} from 'node:child_process';
import {readFileSync} from 'node:fs';
import {dirname, join} from 'node:path';
import {fileURLToPath} from 'node:url';
import vm from 'node:vm';
import {gzipSync} from 'node:zlib';

const [wasmPath, execPath, ...options] = process.argv.slice(2);
const startOnly = options.includes('--start');
const commandPath = options.includes('--command') ? options[options.indexOf('--command') + 1] : null;
if (!wasmPath || !execPath || (options.includes('--command') && !commandPath)) {
  process.stderr.write('usage: node measure.mjs <vazhi.wasm> <wasm_exec.js> [--start] [--command <vazhi>]\n');
  process.exit(2);
}
const here = dirname(fileURLToPath(import.meta.url));
vm.runInThisContext(readFileSync(execPath, 'utf8'), {filename: execPath});
vm.runInThisContext(readFileSync(join(here, 'vazhi.js'), 'utf8'), {filename: 'vazhi.js'});
const wasm = readFileSync(wasmPath);

const id = (n) => 'o-' + String(n).padStart(4, '0');

// A chain of outcomes. Each outcome has the worth 1 and one group with the outcome before it, and one step meets
// each outcome. The extra outcomes each need the last outcome of the chain. The shapes are the shapes of issue 45.
function chain(length, group, extra) {
  const outcomes = [];
  const steps = [];
  const table = {vazhi: 'table/1', outcomes: [], steps: []};
  const add = (name, needs) => {
    outcomes.push(needs ? {id: name, worth: '1', needs: [{[group]: [needs]}]} : {id: name, worth: '1'});
    steps.push({id: 's' + name, meets: name, cost: '0.1'});
    table.outcomes.push({id: name, probability: '0.999999'});
    table.steps.push({id: 's' + name, success: '0.9'});
  };
  for (let n = 1; n <= length; n++) {
    add(id(n), n > 1 ? id(n - 1) : null);
  }
  for (let n = 1; n <= extra; n++) {
    add('x-' + String(n).padStart(4, '0'), id(length - 1));
  }
  return [JSON.stringify({vazhi: 'graph/1', outcomes, steps}), JSON.stringify(table)];
}

const empty = {state: {met: [], ruled_out: []}};
const desk = join(here, '..', '..', 'examples', 'library-desk');
const cases = {'library desk': [readFileSync(join(desk, 'graph.json')), readFileSync(join(desk, 'table.json'))]};
if (!startOnly) {
  cases['chain of 1000 outcomes, any_of'] = chain(1000, 'any_of', 0);
  cases['chain of 1000 outcomes, all_of'] = chain(1000, 'all_of', 0);
  cases['chain of 999 outcomes and 24 more outcomes, any_of'] = chain(999, 'any_of', 24);
}

const starts = [];
let device;
for (let i = 0; i < 5; i++) {
  const begin = performance.now();
  device = await globalThis.vazhiDevice.load(wasm);
  starts.push(performance.now() - begin);
}
const first = starts[0];
starts.sort((a, b) => a - b);

const record = {
  node: process.version,
  platform: process.platform + ' ' + process.arch,
  wasm_bytes: wasm.length,
  wasm_gzip_bytes: gzipSync(wasm, {level: 9}).length,
  start_ms_first: Math.round(first),
  start_ms_median_of_5: Math.round(starts[2]),
  rank: [],
};
for (const [name, [graph, table]] of Object.entries(cases)) {
  const begin = performance.now();
  const result = device.rank(graph, table, empty);
  const entry = {graph: name, graph_bytes: Buffer.byteLength(graph), steps: result.list.length,
    device_ms: Math.round(performance.now() - begin)};
  if (commandPath) {
    const call = JSON.stringify({vazhi: 'bridge/1', operation: 'rank', graph: Buffer.from(graph).toString('base64'),
      table: Buffer.from(table).toString('base64'), request: Buffer.from(JSON.stringify(empty)).toString('base64')});
    const start = performance.now();
    const done = spawnSync(commandPath, [], {input: call, maxBuffer: 64 << 20});
    entry.command_ms = Math.round(performance.now() - start);
    entry.same_result = done.status === 0 && JSON.stringify(JSON.parse(done.stdout)) === JSON.stringify(result);
  }
  record.rank.push(entry);
}
process.stdout.write(JSON.stringify(record, null, 2) + '\n');
process.exit(0);
