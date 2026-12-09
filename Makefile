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
	@# The core must pass each vector: the runner must give the exit code 0. The command goes into a temporary folder.
	dir="$$(mktemp -d)" && (cd core && $(GO) build -o "$$dir/vazhi-conform" ./cmd/vazhi-conform) && \
		$(PYTHON) -B conformance/run.py --command "'$$dir/vazhi-conform'" --out /dev/null; \
		code=$$?; rm -f "$$dir/vazhi-conform"; rmdir "$$dir"; exit $$code
	@# The format check and the vet of the example. The proxy is off: the example needs no download.
	cd examples/library-desk && test -z "$$(gofmt -l .)" && GOPROXY=off $(GO) vet ./...
	@# The example must give its stored output, byte for byte. If the run fails, the bytes are different.
	cd examples/library-desk && GOPROXY=off $(GO) run . | cmp - expected.txt
