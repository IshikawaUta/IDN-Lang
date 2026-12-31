BINARY := idn
GO ?= go

.PHONY: build test lint verify-version run repl clean

build:
	$(GO) build -o bin/$(BINARY) ./cmd/idn

test:
	$(GO) test ./...

lint:
	golangci-lint run

verify-version:
	$(GO) test ./version -run '^TestVersionConsistency$$' -count=1

run: build
	./bin/$(BINARY) run $(FILE)

repl: build
	./bin/$(BINARY) repl

clean:
	rm -rf bin dist coverage.out
