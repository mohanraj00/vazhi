#!/usr/bin/env python3
"""Makes the example page of the device form as one file with each input inline.

Usage: make_page.py <vazhi.wasm> <wasm_exec.js> <output.html>. The page has the build, wasm_exec.js, vazhi.js and
the library desk files, so it needs no network. The output is a generated file: keep it outside the checkout.
"""
import base64
from pathlib import Path
import sys

HERE = Path(__file__).resolve().parent
DESK = HERE.parents[1] / 'examples' / 'library-desk'


def page(wasm, wasm_exec):
    text = (HERE / 'example' / 'page.html').read_text(encoding='utf-8')
    scripts = {'@WASM_EXEC@': wasm_exec, '@VAZHI_JS@': (HERE / 'vazhi.js').read_text(encoding='utf-8')}
    for marker, script in scripts.items():
        # The HTML parser ends a script element at the text "</script".
        if '</script' in script.lower():
            raise ValueError('%s has the text </script' % marker)
        text = text.replace(marker, script)
    data = {'@WASM@': wasm, '@GRAPH@': (DESK / 'graph.json').read_bytes(), '@TABLE@': (DESK / 'table.json').read_bytes()}
    for marker, value in data.items():
        text = text.replace(marker, base64.b64encode(value).decode('ascii'))
    return text


def main(argv):
    if len(argv) != 3:
        print(__doc__, file=sys.stderr)
        return 2
    wasm, wasm_exec, out = argv
    Path(out).write_text(page(Path(wasm).read_bytes(), Path(wasm_exec).read_text(encoding='utf-8')), encoding='utf-8')
    return 0


if __name__ == '__main__':
    sys.exit(main(sys.argv[1:]))
