// The JavaScript caller of the device form of the core. It uses only web standards: WebAssembly, TextEncoder
// and btoa. It needs the class Go of wasm_exec.js, which the Go tool chain gives (device/README.md).
//
// The caller sends one call of the format bridge/1 and reads one result, as the Python caller of the bridge does.
// Each operation method returns the result when its status is "ok". A refusal of the core throws Refused, with the
// reason code. A fault of the call or of the device form throws BridgeError: it is not a refusal (X-8).
//
// This is a classic script. It sets globalThis.vazhiDevice, so a page can put it inline with no module loader.
(function () {
  'use strict';

  const MARKER = 'bridge/1';
  // The inputs of a call. A request and a receipt can be an object. Each other input is a file (C-2, V-1).
  const INPUTS = ['graph', 'table', 'request', 'receipt', 'graph_a', 'table_a', 'graph_b', 'table_b', 'scenarios', 'notes', 'map', 'base', 'base_graph'];

  class BridgeError extends Error {}

  class Refused extends Error {
    constructor(result) {
      super(result.reason + ' (' + result.input + ')');
      this.result = result;
      this.reason = result.reason;
      this.input = result.input;
      this.subject = result.subject === undefined ? null : result.subject;
    }
  }

  // The exact bytes of an input. A file is a Uint8Array or a string. A request and a receipt can also be an object.
  function inputBytes(name, value, objects) {
    if (value instanceof Uint8Array) {
      return value;
    }
    if (typeof value === 'string') {
      return new TextEncoder().encode(value);
    }
    if (objects && value !== null && typeof value === 'object' && !Array.isArray(value)) {
      return new TextEncoder().encode(JSON.stringify(value));
    }
    throw new TypeError(name + ' must be a Uint8Array or a string' + (objects ? ' or an object' : ''));
  }

  function base64(bytes) {
    let text = '';
    for (let i = 0; i < bytes.length; i += 0x8000) {
      text += String.fromCharCode.apply(null, bytes.subarray(i, i + 0x8000));
    }
    return btoa(text);
  }

  class Device {
    constructor(callFunction) {
      this.callFunction = callFunction;
    }

    // Runs one call and returns the result of any status.
    call(operation, inputs) {
      const message = {vazhi: MARKER, operation: operation};
      for (const name of INPUTS) {
        if (inputs[name] !== undefined && inputs[name] !== null) {
          message[name] = base64(inputBytes(name, inputs[name], name === 'request' || name === 'receipt'));
        }
      }
      const notesFiles = inputs.notes_files;
      if (notesFiles !== undefined && notesFiles !== null) {
        if (typeof notesFiles !== 'object' || Array.isArray(notesFiles) || notesFiles instanceof Uint8Array) {
          throw new TypeError('notes_files must be an object with one file for each role');
        }
        message.notes_files = Object.fromEntries(Object.entries(notesFiles).map(
          ([role, data]) => [role, base64(inputBytes('notes_files', data, false))]));
      }
      let text;
      try {
        text = this.callFunction(JSON.stringify(message));
      } catch (error) {
        throw new BridgeError('the device form refused the call: ' + (error && error.message));
      }
      // The program returns an Error for a fault of the call, and a string for a result.
      if (typeof text !== 'string') {
        throw new BridgeError('the device form refused the call: ' + (text && text.message));
      }
      let result;
      try {
        result = JSON.parse(text);
      } catch (error) {
        throw new BridgeError('the result is not JSON');
      }
      if (result === null || typeof result !== 'object' || (result.status !== 'ok' && result.status !== 'refused')) {
        throw new BridgeError('the result is not an object with the status ok or refused (X-1)');
      }
      if (result.status === 'refused' && (typeof result.reason !== 'string' || typeof result.input !== 'string')) {
        throw new BridgeError('the refusal has no reason code or no input (X-3)');
      }
      return result;
    }

    ok(result) {
      if (result.status === 'refused') {
        throw new Refused(result);
      }
      return result;
    }

    check(graph, table) {
      return this.ok(this.call('check', {graph, table}));
    }

    act(graph, table, request) {
      return this.ok(this.call('act', {graph, table, request}));
    }

    rank(graph, table, request) {
      return this.ok(this.call('rank', {graph, table, request}));
    }

    explain(graph, table, request) {
      return this.ok(this.call('explain', {graph, table, request}));
    }

    suggest(graph, table, request) {
      return this.ok(this.call('suggest', {graph, table, request}));
    }

    replay(graph, table, receipt) {
      return this.ok(this.call('replay', {graph, table, receipt}));
    }

    aggregate(graph, table, request) {
      return this.ok(this.call('aggregate', {graph, table, request}));
    }

    addAggregates(graph, table, request) {
      return this.ok(this.call('add-aggregates', {graph, table, request}));
    }

    aggregateView(graph, table, request) {
      return this.ok(this.call('aggregate-view', {graph, table, request}));
    }

    checkExport(graph, table, request) {
      return this.ok(this.call('check-export', {graph, table, request}));
    }

    // files is optional. It can have notes_files, scenarios, base, base_graph and map (W-7).
    checkVersion(graph, table, record, files) {
      const {notes_files, scenarios, base, base_graph, map} = files || {};
      return this.ok(this.call('check-version', {graph, table, request: record, notes_files, scenarios, base, base_graph, map}));
    }

    // request is optional (L-7).
    checkNotes(graph, table, notes, request) {
      return this.ok(this.call('check-notes', {graph, table, notes, request}));
    }

    migrate(graphA, graphB, changeMap, request) {
      return this.ok(this.call('migrate', {graph_a: graphA, graph_b: graphB, map: changeMap, request}));
    }

    // scenarios is optional (V-1).
    compare(graphA, tableA, graphB, tableB, scenarios) {
      return this.ok(this.call('compare', {graph_a: graphA, table_a: tableA, graph_b: graphB, table_b: tableB, scenarios}));
    }
  }

  // Starts the device form from the bytes of vazhi.wasm. The page gives the bytes, so the caller makes no fetch.
  // One page starts the device form one time: the program sets one global function.
  async function load(wasmBytes) {
    if (typeof globalThis.Go !== 'function') {
      throw new BridgeError('the class Go of wasm_exec.js is not loaded');
    }
    const go = new globalThis.Go();
    const {instance} = await WebAssembly.instantiate(wasmBytes, go.importObject);
    go.run(instance);
    if (typeof globalThis.vazhiCall !== 'function') {
      throw new BridgeError('the device form did not start');
    }
    return new Device(globalThis.vazhiCall);
  }

  globalThis.vazhiDevice = {load, Refused, BridgeError, MARKER};
})();
