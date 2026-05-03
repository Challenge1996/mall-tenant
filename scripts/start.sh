#!/bin/bash

set -e

echo "=========================================="
echo "  多商户电商SaaS管理平台 - 一键启动脚本"
echo "=========================================="

PROJECT_ROOT=$(cd "$(dirname "$0")/.." && pwd)
BACKEND_DIR="$PROJECT_ROOT/backend"
FRONTEND_DIR="$PROJECT_ROOT/frontend"
BACKEND_PORT=18080
FRONTEND_PORT=3000

check_port() {
    local port=$1
    local service_name=$2
    if lsof -ti:"$port" >/dev/null 2>&1; then
        echo ""
        echo "⚠️  检测到端口 $port ($service_name) 已被占用"
        read -p "是否终止占用该端口的进程? (y/n): " choice
        case "$choice" in 
            y|Y ) 
                echo "正在终止占用端口 $port 的进程..."
                local pids=$(lsof -ti:"$port" 2>/dev/null)
                for pid in $pids; do
                    if kill -0 "$pid" 2>/dev/null; then
                        kill "$pid" 2>/dev/null || true
                        sleep 1
                        if kill -0 "$pid" 2>/dev/null; then
                            kill -9 "$pid" 2>/dev/null || true
                        fi
                    fi
                done
                echo "✓ 端口 $port 已释放"
                ;;
            n|N ) 
                echo "取消启动"
                exit 0
                ;;
            * ) 
                echo "无效输入，取消启动"
                exit 1
                ;;
        esac
    fi
}

echo ""
echo "[1/5] 检查环境..."
command -v go >/dev/null 2>&1 || { echo >&2 "错误: 请先安装 Go 环境"; exit 1; }
command -v node >/dev/null 2>&1 || { echo >&2 "错误: 请先安装 Node.js 环境"; exit 1; }
command -v npm >/dev/null 2>&1 || { echo >&2 "错误: 请先安装 npm"; exit 1; }
echo "✓ Go版本: $(go version | awk '{print $3}')"
echo "✓ Node版本: $(node -v)"
echo "✓ npm版本: $(npm -v)"

echo ""
echo "[2/5] 检查端口状态..."
check_port $BACKEND_PORT "后端服务"
check_port $FRONTEND_PORT "前端服务"
echo "✓ 所有端口可用"

echo ""
echo "[3/5] 安装后端依赖..."
cd "$BACKEND_DIR"
if [ ! -d "vendor" ]; then
    echo "正在下载 Go 依赖包..."
    go mod tidy
fi
echo "✓ 后端依赖已就绪"

echo ""
echo "[4/5] 安装前端依赖..."
cd "$FRONTEND_DIR"
if [ ! -d "node_modules" ]; then
    echo "正在安装 npm 依赖包..."
    npm install
fi
echo "✓ 前端依赖已就绪"

echo ""
echo "[5/5] 启动服务..."
echo ""
echo "-----------------------------------------"
echo "  后端服务: http://127.0.0.1:$BACKEND_PORT"
echo "  前端服务: http://127.0.0.1:$FRONTEND_PORT"
echo "-----------------------------------------"
echo ""

cd "$PROJECT_ROOT"

if [ -f "pid.txt" ]; then
    echo "警告: 检测到 pid.txt，可能有服务正在运行"
    echo "请先执行 stop.sh 关闭服务"
    read -p "是否继续启动? (y/n): " choice
    case "$choice" in 
        y|Y ) echo "继续启动...";;
        n|N ) echo "取消启动"; exit 0;;
        * ) echo "无效输入，取消启动"; exit 1;;
    esac
fi

> pid.txt

cd "$BACKEND_DIR"
echo "正在启动后端服务..."
go run main.go -f etc/platform.yaml &
BACKEND_PID=$!
echo "$BACKEND_PID" >> "$PROJECT_ROOT/pid.txt"
echo "后端服务已启动 (PID: $BACKEND_PID)"

sleep 2

cd "$FRONTEND_DIR"
echo "正在启动前端服务..."
npm run dev &
FRONTEND_PID=$!
echo "$FRONTEND_PID" >> "$PROJECT_ROOT/pid.txt"
echo "前端服务已启动 (PID: $FRONTEND_PID)"

echo ""
echo "=========================================="
echo "  服务启动完成！"
echo "=========================================="
echo ""
echo "访问地址:"
echo "  前端页面: http://127.0.0.1:$FRONTEND_PORT"
echo "  后端API:  http://127.0.0.1:$BACKEND_PORT"
echo ""
echo "默认登录账号:"
echo "  用户名: admin"
echo "  密码: admin123"
echo ""
echo "关闭服务请运行: ./scripts/stop.sh"
echo ""
