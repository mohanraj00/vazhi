"""A change of only one normative file starts the conformance jobs of CI."""
from fnmatch import fnmatchcase
import json
from pathlib import Path
import unittest

ROOT = Path(__file__).resolve().parents[1]
# AGENTS.md names the normative specification: SPEC.md and docs/contracts/. The set and its format are in conformance/.
FOLDERS = ['docs/contracts', 'conformance']


def normative_files():
    files = [path for folder in FOLDERS for path in (ROOT / folder).rglob('*') if path.is_file()]
    return ['SPEC.md'] + sorted(path.relative_to(ROOT).as_posix() for path in files)


def starts_the_jobs(path, config):
    """Do the classify step of the gates action for a change of only this path. The step also has shared lists, for
    example for CONSTITUTION.md. This test does not read them, because they are not in this repository."""
    def on(name):
        return any(fnmatchcase(path, pattern) for pattern in config.get(name, []))
    return on('code') or on('level1') or on('boundaries') or (on('security_sources') and not on('not_security'))


class NormativeFilesTest(unittest.TestCase):
    def setUp(self):
        self.config = json.loads((ROOT / '.github/gates.json').read_text(encoding='utf-8'))

    def test_each_normative_file_alone_starts_the_jobs(self):
        files = normative_files()
        self.assertGreater(len(files), 500)
        # The folder docs/contracts/ has no file now. The first file in it must also start the jobs.
        for path in files + ['docs/contracts/first.md']:
            with self.subTest(path=path):
                self.assertTrue(starts_the_jobs(path, self.config))

    def test_a_file_on_no_list_is_found(self):
        config = {name: [x for x in patterns if x != 'SPEC.md'] for name, patterns in self.config.items() if name != 'version'}
        self.assertFalse(starts_the_jobs('SPEC.md', config))
        self.assertTrue(starts_the_jobs('conformance/README.md', config))
        self.assertFalse(starts_the_jobs('tests/a.py', {'security_sources': ['tests/*'], 'not_security': ['tests/*']}))
        self.assertFalse(starts_the_jobs('docs/STATUS.md', self.config))

    def test_the_conformance_job_runs_for_each_change_that_is_not_docs_only(self):
        workflow = (ROOT / '.github/workflows/ci.yml').read_text(encoding='utf-8')
        job = workflow.split('\n  suite:\n', 1)[1].split('\n  actionlint:\n', 1)[0]
        conditions = [line.strip() for line in job.splitlines() if line.strip().startswith('if:')]
        self.assertEqual(conditions, ["if: needs.changes.outputs.code == 'true'"])
        self.assertIn('\n        run: make check\n', job + '\n')


if __name__ == '__main__':
    unittest.main()
