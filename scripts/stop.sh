#!/bin/bash

echo "=========================================="
echo "  多商户电商SaaS管理平台 - 一键关闭脚本"
echo "=========================================="

PROJECT_ROOT=$(cd "$(dirname "$0")/.." && pwd)
PID_FILE="$PROJECT_ROOT/pid.txt"
BACKEND_PORT=18080
FRONTEND_PORT=3000

kill_process_by_pid() {
    local pid=$1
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
}

kill_process_by_port() {
    local port=$1
    local service_name=$2
    local pids=$(lsof -ti:"$port" 2>/dev/null)
    
    if [ -n "$pids" ]; then
        echo ""
        echo "检测到端口 $port ($service_name) 仍被占用，正在终止相关进程..."
        for pid in $pids; do
            if kill -0 "$pid" 2>/dev/null; then
                echo "正在终止进程 (PID: $pid)..."
                kill "$pid" 2>/dev/null || true
                sleep 1
                
                if kill -0 "$pid" 2>/dev/null; then
                    echo "进程未响应，强制终止..."
                    kill -9 "$pid" 2>/dev/null || true
                fi
                echo "✓ 进程 $pid 已终止"
            fi
        done
    fi
}

echo ""
echo "[1/2] 终止记录的进程..."

if [ -f "$PID_FILE" ]; then
    while read -r pid; do
        kill_process_by_pid "$pid"
    done < "$PID_FILE"
    rm -f "$PID_FILE"
else
    echo "未找到 pid.txt 文件，跳过PID终止步骤"
fi

echo ""
echo "[2/2] 检查并清理端口占用..."

kill_process_by_port $BACKEND_PORT "后端服务"
kill_process_by_port $FRONTEND_PORT "前端服务"

echo ""
echo "=========================================="
echo "  所有服务已关闭！"
echo "=========================================="
echo ""
echo "端口状态检查:"
if lsof -ti:"$BACKEND_PORT" >/dev/null 2>&1; then
    echo "  ⚠️  后端端口 $BACKEND_PORT 仍被占用"
else
    echo "  ✓ 后端端口 $BACKEND_PORT 已释放"
fi

if lsof -ti:"$FRONTEND_PORT" >/dev/null 2>&1; then
    echo "  ⚠️  前端端口 $FRONTEND_PORT 仍被占用"
else
    echo "  ✓ 前端端口 $FRONTEND_PORT 已释放"
fi
echo ""
