#!/bin/bash

echo "🚀 启动企业职工信息管理系统..."

# 检查Docker是否安装
if ! command -v docker &> /dev/null; then
    echo "❌ Docker未安装，请先安装Docker"
    exit 1
fi

# 检查Docker Compose是否安装
if ! command -v docker-compose &> /dev/null; then
    echo "❌ Docker Compose未安装，请先安装Docker Compose"
    exit 1
fi

# 停止并删除现有容器
echo "🔄 清理现有容器..."
sudo docker-compose down

# 构建并启动服务
echo "🔨 构建并启动服务..."
sudo docker-compose up --build -d

# 等待服务启动
echo "⏳ 等待服务启动..."
sleep 30

# 检查服务状态
echo "📊 检查服务状态..."
sudo docker-compose ps

echo ""
echo "✅ 系统启动完成！"
echo ""
echo "🌐 访问地址："
echo "   前端界面：http://localhost:8080"
echo "   后端API：http://localhost:8081"
echo ""
echo "👤 默认账户："
echo "   管理员：admin / 123456"
echo "   员工：zhangsan / 123456"
echo ""
echo "📝 查看日志：docker-compose logs -f"
echo "🛑 停止服务：docker-compose down"
