BINARY := babalu_yaml_env
BIN_DIR := bin
CMD := ./cmd/babalu_yaml_env

.PHONY: build test clean run fmt

build:
	mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/$(BINARY) $(CMD)

test:
	go test ./...

clean:
	rm -rf $(BIN_DIR)

run:
	go run $(CMD) $(ARGS)

fmt:
	gofmt -w ./cmd/babalu_yaml_env/*.go
