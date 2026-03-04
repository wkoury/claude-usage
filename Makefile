BIN     := claude-usage
PREFIX  := /usr/local/bin

.PHONY: build lint install

build:
	go build -o $(BIN) .

lint:
	staticcheck ./...

install: build
	sudo install -m 0755 $(BIN) $(PREFIX)/$(BIN)
