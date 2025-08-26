#!/bin/bash

echo "🔧 安装Go语言环境..."

# 检查是否已安装
if command -v go &> /dev/null; then
    echo "✅ Go已安装，版本：$(go version)"
    exit 0
fi

# 下载Go
echo "📥 下载Go 1.21.5..."
wget https://go.dev/dl/go1.21.5.linux-amd64.tar.gz

if [ $? -ne 0 ]; then
    echo "❌ 下载失败，请检查网络连接"
    exit 1
fi

# 解压到/usr/local
echo "📦 解压Go..."
sudo tar -C /usr/local -xzf go1.21.5.linux-amd64.tar.gz

# 设置环境变量
echo "🔧 设置环境变量..."
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.zshrc

# 清理下载文件
rm go1.21.5.linux-amd64.tar.gz

# 重新加载环境变量
source ~/.bashrc
source ~/.zshrc

echo "✅ Go安装完成！"
echo "📝 请重新打开终端或运行：source ~/.bashrc"
echo "🔍 验证安装：go version"
