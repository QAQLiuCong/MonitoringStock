#!/bin/bash
# 1. 配置 Go 环境变量
export GOROOT=/Users/liucong/Desktop/MarketMonitoring/go
export PATH=$GOROOT/bin:$PATH
export GOPROXY=https://goproxy.cn,direct

# 1.1 尝试切换到 Node 20 (如果可用)
if [ -s "$HOME/.nvm/nvm.sh" ]; then
    source "$HOME/.nvm/nvm.sh"
    echo "🔄 尝试切换到 Node 20..."
    nvm use 20 || nvm use 22 || echo "⚠️ 切换 Node 版本失败，将使用当前版本: $(node -v)"
fi
echo "✅ Node 版本: $(node -v)"

echo "========================================"
echo "🚀 盯盘助手启动脚本"
echo "========================================"

# 2. 检查 Go 环境
if ! command -v go &> /dev/null; then
    echo "❌ 未找到 Go，请检查路径: $GOROOT"
    exit 1
fi
echo "✅ Go 版本: $(go version)"

# 3. 预先下载 Go 依赖 (显示进度)
echo "----------------------------------------"
echo "📦 正在下载后端依赖 (这可能需要几分钟)..."
go mod tidy -v
if [ $? -ne 0 ]; then
    echo "❌ 依赖下载失败，请检查网络或代理设置"
    exit 1
fi
echo "✅ 后端依赖就绪"

# 4. 检查前端依赖
echo "----------------------------------------"
echo "🎨 正在检查前端依赖..."
cd frontend
if [ ! -d "node_modules" ]; then
    echo "⚠️ 未检测到 node_modules，正在安装前端依赖..."
    npm install
else
    echo "✅ 前端依赖就绪"
fi
cd ..

# 5. 启动应用
echo "----------------------------------------"
echo "🚀 正在启动应用窗口..."
# 使用 -verbosity 2 显示更多细节，避免看起来像卡死
./wails dev -v 2
