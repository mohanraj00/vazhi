"""A read-only folder source of version/1 records (W-5)."""
import hashlib
import json
from pathlib import Path
import re

from vazhi import Refused

LIMIT = 1 << 20
DIGEST = re.compile(r'sha256:[0-9a-f]{64}')


class VersionError(Exception):
    def __init__(self, code):
        super().__init__(code)
        self.code = code


def content_digest(data):
    return 'sha256:' + hashlib.sha256(data).hexdigest()


class FolderSource:
    """The caller supplies the folder, selector mapping and bridge checker."""

    def __init__(self, root, selectors, checker):
        self.root = Path(root).resolve()
        self.selectors = dict(selectors)
        self.checker = checker

    def _read(self, digest, folder, suffix):
        if not isinstance(digest, str) or not DIGEST.fullmatch(digest):
            raise VersionError('invalid-version')
        path = self.root/folder/(digest[7:]+suffix)
        try:
            resolved = path.resolve(strict=True)
            if resolved != path or not resolved.is_file():
                raise VersionError('invalid-version')
            with resolved.open('rb') as stream:
                data = stream.read(LIMIT+1)
        except FileNotFoundError as error:
            raise VersionError('version-file-missing') from error
        except (OSError, RuntimeError) as error:
            raise VersionError('invalid-version') from error
        if len(data) > LIMIT or content_digest(data) != digest:
            raise VersionError('version-file-mismatch')
        return data

    def files(self, version):
        record = self._read(version, 'records', '.json')
        try:
            parsed = json.loads(record)
            graph_digest, table_digest = parsed['graph'], parsed['table']
        except (ValueError, TypeError, KeyError) as error:
            raise VersionError('invalid-version') from error
        graph = self._read(graph_digest, 'objects', '')
        table = self._read(table_digest, 'objects', '')
        try:
            checked = self.checker.check_version(graph, table, record)
        except Refused as error:
            raise VersionError('invalid-version') from error
        if checked['version'] != version:
            raise VersionError('version-file-mismatch')
        return {'version': version, 'record': record, 'graph': graph, 'table': table}

    def select(self, selector):
        try:
            version = self.selectors[selector]
        except (KeyError, TypeError) as error:
            raise VersionError('invalid-version') from error
        files = self.files(version)
        return version, files['record']

    def base(self, version):
        record = json.loads(self.files(version)['record'])
        if 'base' not in record:
            return 'no-base'
        base = record['base']
        return base, self.files(base)['record']
