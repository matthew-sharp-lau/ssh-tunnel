@echo off
REM SSH Tunnel Windows Build Script
REM This script builds the ssh-tunnel application for multiple platforms

set APP_NAME=ssh-tunnel
set VERSION=1.0.0
set OUT_DIR=dist

REM Create output directory
if not exist %OUT_DIR% mkdir %OUT_DIR%

echo Building %APP_NAME% version %VERSION% for multiple platforms...

REM Function to build for a specific platform
echo Building for Windows...
set GOOS=windows
set GOARCH=amd64
go build -o %OUT_DIR%\%APP_NAME%-windows-amd64.exe ./cmd/ssh-tunnel
echo Built: %OUT_DIR%\%APP_NAME%-windows-amd64.exe

set GOOS=windows
set GOARCH=386
go build -o %OUT_DIR%\%APP_NAME%-windows-386.exe ./cmd/ssh-tunnel
echo Built: %OUT_DIR%\%APP_NAME%-windows-386.exe

set GOOS=windows
set GOARCH=arm64
go build -o %OUT_DIR%\%APP_NAME%-windows-arm64.exe ./cmd/ssh-tunnel
echo Built: %OUT_DIR%\%APP_NAME%-windows-arm64.exe

REM Building for other platforms from Windows (cross-compilation)
echo Building for Linux...
set GOOS=linux
set GOARCH=amd64
go build -o %OUT_DIR%\%APP_NAME%-linux-amd64 ./cmd/ssh-tunnel
echo Built: %OUT_DIR%\%APP_NAME%-linux-amd64

set GOOS=linux
set GOARCH=386
go build -o %OUT_DIR%\%APP_NAME%-linux-386 ./cmd/ssh-tunnel
echo Built: %OUT_DIR%\%APP_NAME%-linux-386

set GOOS=linux
set GOARCH=arm64
go build -o %OUT_DIR%\%APP_NAME%-linux-arm64 ./cmd/ssh-tunnel
echo Built: %OUT_DIR%\%APP_NAME%-linux-arm64

set GOOS=linux
set GOARCH=arm
go build -o %OUT_DIR%\%APP_NAME%-linux-arm ./cmd/ssh-tunnel
echo Built: %OUT_DIR%\%APP_NAME%-linux-arm

echo Building for macOS...
set GOOS=darwin
set GOARCH=amd64
go build -o %OUT_DIR%\%APP_NAME%-darwin-amd64 ./cmd/ssh-tunnel
echo Built: %OUT_DIR%\%APP_NAME%-darwin-amd64

set GOOS=darwin
set GOARCH=arm64
go build -o %OUT_DIR%\%APP_NAME%-darwin-arm64 ./cmd/ssh-tunnel
echo Built: %OUT_DIR%\%APP_NAME%-darwin-arm64

echo Build completed! Binaries are in the %OUT_DIR% directory:
dir %OUT_DIR%