# Run the checks that AGENTS.md names.
PYTHON ?= python3

.PHONY: check
check:
	$(PYTHON) -B tools/check_project.py
	$(PYTHON) -B -m unittest discover -s tests
	$(PYTHON) -B conformance/check_set.py --complete
	@# The null implementation must fail: the runner must give the exit code 1.
	$(PYTHON) -B conformance/run.py --command "$(PYTHON) -B conformance/null.py" --out /dev/null >/dev/null; test $$? -eq 1
