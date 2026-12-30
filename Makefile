# Run the checks that AGENTS.md names.
PYTHON ?= python3
GO ?= go
NODE ?= node
# The flags of the device build. The release step uses the same flags (bridge/device/README.md).
DEVICE_FLAGS = -trimpath -buildvcs=false -ldflags=-s

.PHONY: check check-conformance device-record

# The requirement map, the vector set and the tests of the runner, then the tests and the vectors of the core.
check-conformance:
	$(PYTHON) -B -m unittest discover -s tests
	$(PYTHON) -B conformance/check_set.py --complete
	@# The null implementation must fail: the runner must give the exit code 1.
	$(PYTHON) -B conformance/run.py --command "$(PYTHON) -B conformance/null.py" --out /dev/null >/dev/null; test $$? -eq 1
	cd core && $(GO) test ./...
	@# The core must pass each vector: the runner must give the exit code 0. The command goes into a temporary folder.
	dir="$$(mktemp -d)" && (cd core && $(GO) build -o "$$dir/vazhi-conform" ./cmd/vazhi-conform) && \
		$(PYTHON) -B conformance/run.py --command "'$$dir/vazhi-conform'" --out /dev/null; \
		code=$$?; rm -f "$$dir/vazhi-conform"; rmdir "$$dir"; exit $$code

check: check-conformance
	$(PYTHON) -B tools/check_project.py
	@# The module of the core has no requirement: the list of its modules has only the core.
	cd core && test "$$($(GO) list -m all)" = "github.com/mohanraj00/vazhi/core"
	@# The format check and the vet of the core. check-conformance runs its tests.
	cd core && test -z "$$(gofmt -l .)" && $(GO) vet ./...
	@# The module of the bridge needs only the core of this checkout. The format check, the vet and its tests.
	cd bridge && test "$$(GOPROXY=off $(GO) list -m all | tr '\n' ' ')" = "github.com/mohanraj00/vazhi/bridge github.com/mohanraj00/vazhi/core v0.0.0 => ../core "
	cd bridge && test -z "$$(gofmt -l .)" && GOPROXY=off $(GO) vet ./... && GOPROXY=off $(GO) test ./...
	@# The tests of the Python caller, and each vector through the Python caller and the bridge command.
	dir="$$(mktemp -d)" && (cd bridge && GOPROXY=off $(GO) build -o "$$dir/vazhi" ./cmd/vazhi) && \
		VAZHI_COMMAND="$$dir/vazhi" $(PYTHON) -B -m unittest discover -s bridge/python && \
		$(PYTHON) -B conformance/run.py --command "$(PYTHON) -B bridge/python/conform.py '$$dir/vazhi'" --out /dev/null; \
		code=$$?; rm -f "$$dir/vazhi"; rmdir "$$dir"; exit $$code
	@# The device form: the WebAssembly build of bridge/device with the JavaScript caller. The vet for its platform.
	@# Two builds of the same source must give the same bytes. Each vector through Node.js and the JavaScript caller,
	@# the cross replay of the receipts and the example page in a headless browser with no network. The record of
	@# the size and the start time. The builds go into a temporary folder: the repository has no generated binary.
	cd bridge && GOOS=js GOARCH=wasm GOPROXY=off $(GO) vet ./device
	dir="$$(mktemp -d)" && exec="$$($(GO) env GOROOT)/lib/wasm/wasm_exec.js" && \
		(cd bridge && for name in a b; do GOOS=js GOARCH=wasm GOPROXY=off $(GO) build $(DEVICE_FLAGS) -o "$$dir/$$name.wasm" ./device || exit 1; done) && \
		cmp "$$dir/a.wasm" "$$dir/b.wasm" && (cd bridge && GOPROXY=off $(GO) build -o "$$dir/vazhi" ./cmd/vazhi) && \
		$(PYTHON) -B conformance/run.py --command "$(NODE) bridge/device/conform.mjs '$$dir/a.wasm' '$$exec'" --out /dev/null && \
		VAZHI_WASM="$$dir/a.wasm" VAZHI_WASM_EXEC="$$exec" VAZHI_COMMAND="$$dir/vazhi" \
			$(PYTHON) -B -m unittest discover -s bridge/device -p 'test_*.py' && \
		$(NODE) bridge/device/measure.mjs "$$dir/a.wasm" "$$exec" --start; \
		code=$$?; rm -f "$$dir/a.wasm" "$$dir/b.wasm" "$$dir/vazhi"; rmdir "$$dir"; exit $$code
	@# The format check and the vet of the example. The proxy is off: the example needs no download.
	cd examples/library-desk && test -z "$$(gofmt -l .)" && GOPROXY=off $(GO) vet ./...
	@# The example must give its stored output, byte for byte. If the run fails, the bytes are different.
	cd examples/library-desk && GOPROXY=off $(GO) run . | cmp - expected.txt

# The full record of the size and the time of the device form, with the chain graphs at the limits of C-10. It is
# not a part of check, because one run takes more than one minute. bridge/device/README.md has the last record.
device-record:
	dir="$$(mktemp -d)" && exec="$$($(GO) env GOROOT)/lib/wasm/wasm_exec.js" && \
		(cd bridge && GOOS=js GOARCH=wasm GOPROXY=off $(GO) build $(DEVICE_FLAGS) -o "$$dir/vazhi.wasm" ./device && \
		GOPROXY=off $(GO) build -o "$$dir/vazhi" ./cmd/vazhi) && \
		$(NODE) bridge/device/measure.mjs "$$dir/vazhi.wasm" "$$exec" --command "$$dir/vazhi"; \
		code=$$?; rm -f "$$dir/vazhi.wasm" "$$dir/vazhi"; rmdir "$$dir"; exit $$code
