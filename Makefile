.PHONY: build test run clean

build:
	go build -o bin/confxml ./src

test:
	go test ./tests/...

run:
	go run ./src < examples/webserver.cfg

clean:
	rm -rf bin
