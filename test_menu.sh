#!/bin/bash

echo "========================================="
echo "  速率限制测试 - 使用指南"
echo "========================================="
echo ""
echo "当前配置: 每30秒最多处理 1 条消息（每分钟2条）"
echo ""
echo "请选择操作:"
echo "  1) 启动 HL7 服务器"
echo "  2) 运行快速测试 (100条消息, 约2分钟)"
echo "  3) 运行完整测试 (1000条消息, 约17分钟)"
echo "  4) 查看配置文件"
echo "  5) 修改配置文件"
echo "  0) 退出"
echo ""
read -p "请选择 [0-5]: " choice

case $choice in
    1)
        echo ""
        echo "启动 HL7 服务器..."
        echo "提示: 按 Ctrl+C 可停止服务器"
        echo ""
        ./build/hl7_server
        ;;
    2)
        echo ""
        echo "运行快速测试 (100条消息)..."
        echo ""
        go run cmd/quick_test/main.go
        ;;
    3)
        echo ""
        echo "运行完整测试 (1000条消息)..."
        echo "警告: 此测试需要约17分钟"
        read -p "确认继续? [y/N]: " confirm
        if [ "$confirm" = "y" ] || [ "$confirm" = "Y" ]; then
            go run cmd/stress_test/main.go
        else
            echo "已取消"
        fi
        ;;
    4)
        echo ""
        echo "当前速率限制配置:"
        echo "---"
        grep -A 4 "rate_limiter:" config/settings.yml
        echo "---"
        ;;
    5)
        echo ""
        vim config/settings.yml
        ;;
    0)
        echo "退出"
        exit 0
        ;;
    *)
        echo "无效选择"
        exit 1
        ;;
esac
