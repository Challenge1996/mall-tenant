#!/bin/bash

echo "=========================================="
echo "  多商户电商SaaS管理平台 - 一键关闭脚本"
echo "=========================================="

PROJECT_ROOT=$(cd "$(dirname "$0")/.." && pwd)
PID_FILE="$PROJECT_ROOT/pid.txt"

if [ ! -f "$PID_FILE" ]; then
    echo "错误: 未找到 pid.txt 文件"
    echo "服务可能未启动或已被关闭"
    exit 0
fi

echo ""
echo "正在关闭服务..."

while read -r pid; do
    if [ -n "$pid" ]; then
        if kill -0 "$pid" 2>/dev/null; then
            echo "正在终止进程 (PID: $pid)..."
            kill "$pid" 2>/dev/null || true
            sleep 1
            
            if kill -0 "$pid" 2>/dev/null; then
                echo "进程未响应，强制终止..."
                kill -9 "$pid" 2>/dev/null || true
            fi
            echo "✓ 进程 $pid 已终止"
        else
            echo "进程 $pid 已不存在"
        fi
    fi
done < "$PID_FILE"

rm -f "$PID_FILE"

echo ""
echo "=========================================="
echo "  所有服务已关闭！"
echo "=========================================="
echo ""
