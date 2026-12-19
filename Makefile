.PHONY: build test coverage lint fmt clean

build:
	CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X github.com/VoxDroid/krnr/internal/version.Version=$$(git describe --tags --always --dirty 2>/dev/null || echo v2.0.0) -X github.com/VoxDroid/krnr/internal/version.Commit=$$(git rev-parse --short HEAD 2>/dev/null || echo none) -X github.com/VoxDroid/krnr/internal/version.BuildDate=$$(date -u +%Y-%m-%dT%H:%M:%SZ)" -o krnr .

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
