#!/bin/bash

# HL7 服务器启动脚本

# 颜色定义
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

echo -e "${GREEN}===========================================${NC}"
echo -e "${GREEN}    HL7 服务器启动脚本${NC}"
echo -e "${GREEN}===========================================${NC}"

# 加载环境变量
if [ -f .env ]; then
    echo -e "${YELLOW}加载 .env 配置文件...${NC}"
    export $(cat .env | grep -v '^#' | xargs)
    echo -e "${GREEN}✓ 环境变量已加载${NC}"
else
    echo -e "${YELLOW}未找到 .env 文件，使用默认配置${NC}"
fi

# 显示配置
echo ""
echo -e "${YELLOW}当前配置:${NC}"
echo "  PORT: ${PORT:-8086}"
echo "  速率限制: ${RATE_LIMIT_ENABLED:-true}"
if [ "${RATE_LIMIT_ENABLED:-true}" = "true" ]; then
    echo "  最大请求数: ${RATE_LIMIT_MAX_REQUESTS:-3}"
    echo "  时间窗口: ${RATE_LIMIT_WINDOW_SECONDS:-5}秒"
fi
echo ""

# 检查可执行文件
if [ ! -f "build/hl7_server" ]; then
    echo -e "${RED}错误: 未找到可执行文件 build/hl7_server${NC}"
    echo -e "${YELLOW}请先运行: make build 或 go build -o build/hl7_server main.go${NC}"
    exit 1
fi

# 启动服务
echo -e "${GREEN}启动 HL7 服务器...${NC}"
echo -e "${GREEN}===========================================${NC}"
echo ""

./build/hl7_server
