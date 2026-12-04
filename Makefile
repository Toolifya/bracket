GO ?= go

.PHONY: all fmt vet test race generate check build docs

all: check test

fmt:
	$(GO) fmt ./...

vet:
	$(GO) vet ./...

test:
	$(GO) test -count=1 ./...

race:
	$(GO) test -race -count=1 ./...

generate:
	$(GO) generate ./examples/hello

check:
	@files="$$(gofmt -l . | grep -v '^\.tmpcache/')"; if [ -n "$$files" ]; then printf '%s\n' "$$files"; exit 1; fi
	$(GO) run ./cmd/bracket generate -check ./examples/hello

build:
	$(GO) build ./...

docs:
	python3 scripts/check-docs.py
	node --check docs/assets/app.js
