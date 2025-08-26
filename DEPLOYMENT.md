# 企业职工信息管理系统 - 部署指南

## 快速启动

### 方式一：使用启动脚本（推荐）

```bash
# 给脚本执行权限
chmod +x start.sh

# 启动系统
./start.sh
```

### 方式二：手动启动

```bash
# 1. 启动所有服务
docker-compose up --build -d

# 2. 查看服务状态
docker-compose ps

# 3. 查看日志
docker-compose logs -f
```

## 访问系统

- **前端界面**：http://localhost:8080
- **后端API**：http://localhost:8081

## 默认账户

- **管理员**：admin / 123456
- **员工**：zhangsan / 123456

## 系统功能

### 管理员功能
- ✅ 员工基本信息管理
- ✅ 部门信息管理
- ✅ 员工出勤信息管理
- ✅ 员工工资信息管理
- ✅ 员工请假审核管理

### 员工功能
- ✅ 个人信息管理、密码修改
- ✅ 查看本人工资发放情况
- ✅ 查看本人出勤情况
- ✅ 请假申请和状态查看

## 技术栈

- **前端**：HTML + CSS + JavaScript
- **后端**：Golang + Gin + GORM
- **数据库**：MySQL 8.0
- **容器化**：Docker + Docker Compose

## 常用命令

```bash
# 启动服务
docker-compose up -d

# 停止服务
docker-compose down

# 查看日志
docker-compose logs -f

# 重启服务
docker-compose restart

# 进入容器
docker-compose exec mysql mysql -u employee -p employee_management
docker-compose exec backend sh
docker-compose exec frontend sh
```

## 数据库连接

- **主机**：localhost
- **端口**：3306
- **数据库**：employee_management
- **用户名**：employee
- **密码**：employee123

## 故障排除

### 1. 端口冲突
如果8080或8081端口被占用，可以修改`docker-compose.yml`中的端口映射。

### 2. 数据库连接失败
```bash
# 检查MySQL容器状态
docker-compose ps mysql

# 查看MySQL日志
docker-compose logs mysql

# 重启MySQL
docker-compose restart mysql
```

### 3. 后端服务启动失败
```bash
# 查看后端日志
docker-compose logs backend

# 检查数据库连接
docker-compose exec backend sh
# 在容器内测试数据库连接
```

### 4. 前端无法访问
```bash
# 查看前端日志
docker-compose logs frontend

# 检查nginx配置
docker-compose exec frontend nginx -t
```

## 开发模式

### 本地开发（不使用Docker）

1. **启动数据库**
```bash
docker-compose up mysql -d
```

2. **启动后端**
```bash
cd backend
go mod tidy
go run main.go
```

3. **启动前端**
```bash
cd frontend
# 使用任何HTTP服务器
python3 -m http.server 8080
# 或使用Node.js
npx http-server -p 8080
```

## 生产部署

### 1. 修改配置
- 更新`docker-compose.yml`中的环境变量
- 修改数据库密码
- 配置HTTPS证书

### 2. 数据备份
```bash
# 备份数据库
docker-compose exec mysql mysqldump -u employee -p employee_management > backup.sql

# 恢复数据库
docker-compose exec -T mysql mysql -u employee -p employee_management < backup.sql
```

### 3. 监控和日志
```bash
# 查看系统资源使用
docker stats

# 查看所有容器日志
docker-compose logs -f --tail=100
```

## 更新系统

```bash
# 1. 拉取最新代码
git pull

# 2. 重新构建并启动
docker-compose up --build -d

# 3. 检查服务状态
docker-compose ps
```

## 联系支持

如有问题，请检查：
1. Docker和Docker Compose是否正确安装
2. 端口是否被占用
3. 系统日志中的错误信息
4. 网络连接是否正常
