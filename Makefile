GO ?= go
BIN ?= bin/tvboxgen

.PHONY: build test fmt vet check run feed probe clean

build:
	$(GO) build -trimpath -o $(BIN) ./cmd/tvboxgen

test:
	$(GO) test ./...

fmt:
	gofmt -w cmd internal

vet:
	$(GO) vet ./...

check: fmt vet test build

run: build
	./$(BIN) -force -workers=16 -timeout=10s -budget=300s -history=30

feed: build
	./$(BIN) -feed-only

probe: build
	./$(BIN) -probe $(URL)

clean:
	rm -rf bin