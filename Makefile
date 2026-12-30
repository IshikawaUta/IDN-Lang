BINARY := idn
GO ?= go

.PHONY: build test lint run repl clean

build:
	$(GO) build -o bin/$(BINARY) ./cmd/idn

test:
	$(GO) test ./...

lint:
	golangci-lint run

run: build
	./bin/$(BINARY) run $(FILE)

repl: build
	./bin/$(BINARY) repl

clean:
	rm -rf bin dist coverage.out
