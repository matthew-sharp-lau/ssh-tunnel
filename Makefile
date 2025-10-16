# Makefile for SSH Tunnel
# Cross-platform build automation

.PHONY: all clean linux windows darwin

APP_NAME = ssh-tunnel
VERSION = 1.0.0
OUT_DIR = dist

# Default target
all: linux windows darwin

# Create output directory
$(OUT_DIR):
	mkdir -p $(OUT_DIR)

# Linux builds
linux: $(OUT_DIR)
	GOOS=linux GOARCH=amd64 go build -o $(OUT_DIR)/$(APP_NAME)-linux-amd64 ./cmd/ssh-tunnel
	GOOS=linux GOARCH=386 go build -o $(OUT_DIR)/$(APP_NAME)-linux-386 ./cmd/ssh-tunnel
	GOOS=linux GOARCH=arm64 go build -o $(OUT_DIR)/$(APP_NAME)-linux-arm64 ./cmd/ssh-tunnel
	GOOS=linux GOARCH=arm go build -o $(OUT_DIR)/$(APP_NAME)-linux-arm ./cmd/ssh-tunnel
	@echo "Linux builds completed"

# Windows builds
windows: $(OUT_DIR)
	GOOS=windows GOARCH=amd64 go build -o $(OUT_DIR)/$(APP_NAME)-windows-amd64.exe ./cmd/ssh-tunnel
	GOOS=windows GOARCH=386 go build -o $(OUT_DIR)/$(APP_NAME)-windows-386.exe ./cmd/ssh-tunnel
	GOOS=windows GOARCH=arm64 go build -o $(OUT_DIR)/$(APP_NAME)-windows-arm64.exe ./cmd/ssh-tunnel
	@echo "Windows builds completed"

# macOS builds
darwin: $(OUT_DIR)
	GOOS=darwin GOARCH=amd64 go build -o $(OUT_DIR)/$(APP_NAME)-darwin-amd64 ./cmd/ssh-tunnel
	GOOS=darwin GOARCH=arm64 go build -o $(OUT_DIR)/$(APP_NAME)-darwin-arm64 ./cmd/ssh-tunnel
	@echo "macOS builds completed"

# All platforms
all-platforms: linux windows darwin
	GOOS=freebsd GOARCH=amd64 go build -o $(OUT_DIR)/$(APP_NAME)-freebsd-amd64 ./cmd/ssh-tunnel
	GOOS=freebsd GOARCH=386 go build -o $(OUT_DIR)/$(APP_NAME)-freebsd-386 ./cmd/ssh-tunnel
	GOOS=openbsd GOARCH=amd64 go build -o $(OUT_DIR)/$(APP_NAME)-openbsd-amd64 ./cmd/ssh-tunnel
	GOOS=openbsd GOARCH=386 go build -o $(OUT_DIR)/$(APP_NAME)-openbsd-386 ./cmd/ssh-tunnel
	@echo "All platform builds completed"

# Clean build artifacts
clean:
	rm -rf $(OUT_DIR)

# Show help
help:
	@echo "SSH Tunnel Build System"
	@echo "Available targets:"
	@echo "  all            - Build for Linux, Windows, and Darwin (default)"
	@echo "  linux          - Build for Linux"
	@echo "  windows        - Build for Windows"
	@echo "  darwin         - Build for macOS"
	@echo "  all-platforms  - Build for all supported platforms"
	@echo "  clean          - Remove build artifacts"
	@echo "  help           - Show this help"