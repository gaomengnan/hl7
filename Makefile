# Makefile

# 项目名
APP_NAME := hl7_server

# 输出目录
BUILD_DIR := build

# Go 构建选项
GO_FLAGS := -ldflags="-s -w"

# 默认任务
.PHONY: all
all: clean linux

# 清理构建目录
.PHONY: clean
clean:
	@echo "Cleaning build directory..."
	@rm -rf $(BUILD_DIR)

# 打包 Linux 可执行文件
.PHONY: linux
linux:
	@echo "Building Linux binary..."
	@GOOS=linux GOARCH=amd64 go build $(GO_FLAGS) -o $(BUILD_DIR)/$(APP_NAME)-linux-amd64

# 打包 macOS 可执行文件
.PHONY: macos
macos:
	@echo "Building macOS binary..."
	@GOOS=darwin GOARCH=amd64 go build $(GO_FLAGS) -o $(BUILD_DIR)/$(APP_NAME)-darwin-amd64

# 打包所有平台
.PHONY: build-all
build-all: clean linux macos
	@echo "All binaries built successfully!"

run:
	@go run .
