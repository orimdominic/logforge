APP_NAME:=logforge
MAIN_PACKAGE:=./cmd/logforge
BUILD_DIR:=build
PLATFORMS:= linux darwin windows
ARCHITECTURES:= amd64 arm64

.PHONY: all check fmt vet build build-all test clean run genlog lint bench
all: check build

clean:
	@rm -rf $(BUILD_DIR)

check: fmt vet lint test bench

test:
	@go test -race -count=1 ./...

bench:
	@go test -bench=. -benchmem -count=3

fmt:
	@test -z "$$(gofmt -l .)" || (echo "run gofmt on:"; gofmt -l .; exit 1)

fmtfix:
	@gofmt -w .
vet:
	@go vet ./...

lint:
	@golangci-lint run ./...

run:
	@go run ./cmd/logforge $(ARGS)

genlog:
	@go run ./cmd/genlog $(ARGS)

build: clean
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR) && go build -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PACKAGE)
	@echo "Binary at /$(BUILD_DIR)/$(APP_NAME)"

build-all: clean
	@echo "Building $(APP_NAME) for all platform and architectures"
	@mkdir -p $(BUILD_DIR)
	@for platform in $(PLATFORMS); do \
		for arch in $(ARCHITECTURES); do \
			ext=""; \
			if [ "$$platform" = "windows" ]; then \
				ext=".exe"; \
			fi; \
			echo "Building $$platform/$$arch..."; \
			CGO_ENABLED=0 GOOS=$$platform GOARCH=$$arch go build -o $(BUILD_DIR)/$(APP_NAME)-$$platform-$$arch$$ext $(MAIN_PACKAGE) || exit 1; \
		done; \
	done
	@echo "Binaries in /$(BUILD_DIR)"
