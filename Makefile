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

# 运行服务
.PHONY: run
run:
	@go run .

# 运行测试
.PHONY: test
test:
	@echo "Running tests..."
	@go test ./... -v

# 运行速率限制器测试
.PHONY: test-rate-limit
test-rate-limit:
	@echo "Running rate limiter tests..."
	@go test ./utils -v -run RateLimiter

# 使用配置启动服务
.PHONY: start
start:
	@./start.sh

# 查看帮助
.PHONY: help
help:
	@echo "HL7 Server Makefile 命令:"
	@echo "  make clean          - 清理构建目录"
	@echo "  make linux          - 构建 Linux 可执行文件"
	@echo "  make macos          - 构建 macOS 可执行文件"
	@echo "  make build-all      - 构建所有平台可执行文件"
	@echo "  make run            - 直接运行服务"
	@echo "  make start          - 使用启动脚本运行服务"
	@echo "  make test           - 运行所有测试"
	@echo "  make test-rate-limit- 运行速率限制器测试"
	@echo "  make help           - 显示此帮助信息"
