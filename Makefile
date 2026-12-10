BINARY ?= _bin/artex-mcp

build:
	go build -o $(BINARY) .

vet:
	go vet ./...

smoke: build
	python scripts/smoke_test.py

clean:
	rm -rf _bin

.PHONY: build vet smoke clean
