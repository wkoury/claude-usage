BIN     := claude-usage
PREFIX  := /usr/local/bin

.PHONY: build lint install

build:
	go build -o $(BIN) .

run:
	go run .

lint:
	staticcheck ./...

install: build
	sudo install -m 0755 $(BIN) $(PREFIX)/$(BIN)
