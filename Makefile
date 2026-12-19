.PHONY: build test coverage lint fmt clean

build:
	CGO_ENABLED=0 go build -trimpath -o krnr .

test:
	go test -race -count=1 ./...

coverage:
	go test -race -count=1 -covermode=atomic -coverprofile=coverage.out ./...
	python3 scripts/cov2lcov.py coverage.out coverage.lcov --min-pct 100.0

lint:
	test -z "$$(gofmt -s -l .)"
	go vet ./...
	gocyclo -over 15 .

fmt:
	gofmt -s -w .

clean:
	rm -f krnr krnr.exe coverage.out coverage.lcov
