BIN     := openspec-tui
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: build test vet run install clean

build:
	go build -ldflags "$(LDFLAGS)" -o $(BIN) .

test:
	go test ./...

vet:
	go vet ./...

# make run ARGS=~/some/project
run: build
	./$(BIN) $(ARGS)

install:
	go install -ldflags "$(LDFLAGS)" .

clean:
	rm -f $(BIN)
