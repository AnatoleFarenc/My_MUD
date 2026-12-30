GO     ?= go
ADDR   ?= 127.0.0.1:4242
NAME   ?= anate
LISTEN ?= 127.0.0.1:8080

.PHONY: all install build run-server run-fakeserver run-client run-client-gui lint test clean

all: build

install:
	$(GO) mod download

build:
	mkdir -p bin
	$(GO) build -o bin/server ./cmd/server
	$(GO) build -o bin/client ./cmd/cli
	$(GO) build -o bin/client-gui ./cmd/gui

run-server:
	$(GO) run ./cmd/server -addr $(ADDR)

run-fakeserver:
	$(GO) run ./tools/fakeserver

run-client:
	$(GO) run ./cmd/cli -addr $(ADDR) -name $(NAME)

run-client-gui:
	$(GO) run ./cmd/gui -addr $(ADDR) -name $(NAME) -listen $(LISTEN)

lint:
	@test -z "$$(gofmt -l .)" || { gofmt -l .; echo "gofmt: the files above need formatting"; exit 1; }
	$(GO) vet ./...

test:
	$(GO) test ./...

clean:
	rm -rf bin