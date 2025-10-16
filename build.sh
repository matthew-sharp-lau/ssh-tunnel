#!/bin/bash

# SSH Tunnel Cross-Platform Build Script
# This script builds the ssh-tunnel application for multiple platforms

set -e  # Exit on any error

# Application name
APP_NAME="ssh-tunnel"
VERSION="1.0.0"

# Output directory
OUT_DIR="dist"

# Ensure output directory exists
mkdir -p $OUT_DIR

echo "Building $APP_NAME version $VERSION for multiple platforms..."

# Function to build for a specific platform
build_platform() {
    local os=$1
    local arch=$2
    local binary_name="${APP_NAME}-${os}-${arch}"
    
    # For Windows, add .exe extension
    if [ "$os" = "windows" ]; then
        binary_name="${binary_name}.exe"
    fi
    
    echo "Building for $os/$arch..."
    GOOS=$os GOARCH=$arch go build -o $OUT_DIR/$binary_name ./cmd/ssh-tunnel
    echo "Built: $OUT_DIR/$binary_name"
}

# Build for various platforms
echo "Building for Linux..."
build_platform "linux" "amd64"
#build_platform "linux" "386"
#build_platform "linux" "arm64"
#build_platform "linux" "arm"
#build_platform "linux" "ppc64le"

echo "Building for Windows..."
build_platform "windows" "amd64"
#build_platform "windows" "386"
#build_platform "windows" "arm64"

echo "Building for macOS..."
#build_platform "darwin" "amd64"
#build_platform "darwin" "arm64"

echo "Building for other platforms..."
#build_platform "freebsd" "amd64"
#build_platform "freebsd" "386"
#build_platform "openbsd" "amd64"
#build_platform "openbsd" "386"

echo "Build completed! Binaries are in the $OUT_DIR directory:"
ls -la $OUT_DIR/