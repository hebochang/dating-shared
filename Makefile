GO ?= go
GOFLAGS ?= -p=2 -trimpath
export GOFLAGS

.PHONY: build test check
test:
	$(GO) test ./...

check:
	$(GO) vet ./...

.PHONY: generate
build:
	$(GO) build ./...

generate:
	GO_BIN="$(GO)" ./proto/generate.sh
