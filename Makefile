APP_NAME:=logforge
MAIN_PACKAGE:=./cmd/logforge
BUILD_DIR:=build
PLATFORMS:= linux darwin windows
ARCHITECTURES:= amd64 arm64

.PHONY: all check fmt vet build build-all test clean
all: check build

clean:
	@rm -rf $(BUILD_DIR)

check: fmt vet lint test

test:
	@go test -race ./...

fmt:
	@gofmt -l .

vet:
	@go vet ./...

lint:
	@golangci-lint run ./...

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
