BINARY := bin/ss-backup

.PHONY: build test lint deps tidy vendor

build:
	go build -o $(BINARY) ./cmd/ss-backup

test:
	go test ./...

lint:
	mkdir -p bin
	go -C tools build -o ../bin/golangci-lint github.com/golangci/golangci-lint/v2/cmd/golangci-lint
	./bin/golangci-lint run --allow-parallel-runners

deps:
	go get -u ./...
	$(MAKE) tidy vendor

tidy:
	go mod tidy

vendor:
	go mod vendor
