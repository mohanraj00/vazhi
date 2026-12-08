# Run the checks that AGENTS.md names.
PYTHON ?= python3
GO ?= go

.PHONY: check
check:
	$(PYTHON) -B tools/check_project.py
	$(PYTHON) -B -m unittest discover -s tests
	$(PYTHON) -B conformance/check_set.py --complete
	@# The null implementation must fail: the runner must give the exit code 1.
	$(PYTHON) -B conformance/run.py --command "$(PYTHON) -B conformance/null.py" --out /dev/null >/dev/null; test $$? -eq 1
	@# The module of the core has no requirement: the list of its modules has only the core.
	cd core && test "$$($(GO) list -m all)" = "github.com/mohanraj00/vazhi/core"
	@# The format check, the vet and the tests of the core.
	cd core && test -z "$$(gofmt -l .)" && $(GO) vet ./... && $(GO) test ./...
