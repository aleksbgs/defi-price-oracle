.PHONY: build run test lint proto clean docker-up docker-down

BINARY=oracle-server
PROTO_DIR=proto
GO_OUT=proto

build:
	go build -o bin/$(BINARY) ./cmd/server

run:
	go run ./cmd/server

test:
	go test -v -race ./...

lint:
	golangci-lint run ./...

proto:
	protoc --go_out=$(GO_OUT) --go_opt=paths=source_relative \
		--go-grpc_out=$(GO_OUT) --go-grpc_opt=paths=source_relative \
		$(PROTO_DIR)/oracle.proto

clean:
	rm -rf bin/

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-build:
	docker-compose build

tidy:
	go mod tidy
