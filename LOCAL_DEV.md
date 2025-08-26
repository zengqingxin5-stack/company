# 本地开发模式

如果Docker网络连接有问题，可以使用本地开发模式。

## 前提条件

1. **安装Go 1.21+**
```bash
# 检查Go版本
go version
```

2. **安装MySQL 8.0**
```bash
# Ubuntu/Debian
sudo apt update
sudo apt install mysql-server

# 或者使用Docker只启动MySQL
sudo docker run -d --name mysql \
  -e MYSQL_ROOT_PASSWORD=root123 \
  -e MYSQL_DATABASE=employee_management \
  -e MYSQL_USER=employee \
  -e MYSQL_PASSWORD=employee123 \
  -p 3306:3306 \
  mysql:8.0
```

## 启动步骤

### 1. 初始化数据库

```bash
# 如果使用Docker MySQL
sudo docker exec -i mysql mysql -u employee -pemployee123 employee_management < database/init.sql

# 如果使用本地MySQL
mysql -u employee -p employee_management < database/init.sql
```

### 2. 启动后端服务

```bash
cd backend

# 安装依赖
go mod tidy

# 启动服务
go run main.go
```

后端服务将在 http://localhost:8081 启动

### 3. 启动前端服务

```bash
cd frontend

# 使用Python HTTP服务器
python3 -m http.server 8080

# 或者使用Node.js
npx http-server -p 8080

# 或者使用PHP
php -S localhost:8080
```

前端服务将在 http://localhost:8080 启动

## 访问系统

- **前端界面**：http://localhost:8080
- **后端API**：http://localhost:8081

## 默认账户

- **管理员**：admin / 123456
- **员工**：zhangsan / 123456

## 开发提示

### 后端开发
- 修改代码后，后端会自动重新编译
- 查看日志：`go run main.go`
- 测试API：使用Postman或curl

### 前端开发
- 修改HTML/CSS/JS后刷新浏览器即可
- 使用浏览器开发者工具调试
- 检查网络请求和响应

### 数据库操作
```bash
# 连接数据库
mysql -u employee -p employee_management

# 查看表结构
SHOW TABLES;
DESCRIBE employees;
DESCRIBE departments;
DESCRIBE attendance;
DESCRIBE salary;
DESCRIBE leave_requests;
```

## 常见问题

### 1. 数据库连接失败
```bash
# 检查MySQL服务状态
sudo systemctl status mysql

# 启动MySQL服务
sudo systemctl start mysql

# 检查端口
netstat -tlnp | grep 3306
```

### 2. 后端启动失败
```bash
# 检查Go环境
go env

# 检查依赖
go mod verify

# 查看详细错误
go run main.go -v
```

### 3. 前端无法访问
```bash
# 检查端口占用
netstat -tlnp | grep 8080

# 检查防火墙
sudo ufw status
```

## 生产部署

当本地开发完成后，可以使用Docker进行生产部署：

```bash
# 构建镜像
sudo docker-compose build

# 启动服务
sudo docker-compose up -d

# 查看状态
sudo docker-compose ps
```
