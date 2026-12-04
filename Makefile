BIN := bin/shipyard

.PHONY: tidy lint test build run

tidy:
	go mod tidy

lint:
	golangci-lint run ./...

test:
	go test -race -cover -coverprofile=coverage.out ./...

build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(BIN) ./cmd/shipyard

run: build
	./$(BIN)
