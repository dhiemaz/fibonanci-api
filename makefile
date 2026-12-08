APP_NAME=fibonacci-api
CMD_PATH=./cmd/main.go

.PHONY: build run test clean

# Build executable
build:
	go build -o $(APP_NAME) $(CMD_PATH)

# Run application
run:
	go run $(CMD_PATH)

# Execute tests
test:
	go test -v ./...

# Execute tests with coverage

coverage:
	go test -cover ./...

# Build and test
all: test build

# Remove executable
clean:
	rm -f $(APP_NAME)