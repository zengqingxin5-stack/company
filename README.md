# 企业职工信息管理系统

## 项目简介
企业职工信息管理系统是一个基于Web的员工信息管理平台，提供员工基本信息管理、部门管理、出勤管理、工资管理和请假管理等功能。

## 技术栈
- 前端：HTML + CSS + JavaScript
- 后端：Golang + Gin框架 + GORM
- 数据库：MySQL (Docker)
- 容器化：Docker

## 功能特性

### 管理员功能
- 员工基本信息管理（姓名、性别、年龄、职位、部门、是否领导、账号、密码）
- 部门信息管理（添加部门、添加子部门、删除部门）
- 员工出勤信息管理（月份、天数、员工姓名）
- 员工工资信息管理（月份、金额、员工姓名）
- 员工请假审核管理（审核请假申请、回复信息）

### 员工功能
- 个人信息管理、密码修改
- 查看本人工资发放情况
- 查看本人出勤情况
- 请假申请和状态查看

## 项目结构
```
├── frontend/          # 前端代码
├── backend/           # 后端代码
├── database/          # 数据库相关
├── docker-compose.yml # Docker编排文件
└── README.md          # 项目说明
```

## 快速开始

1. 启动数据库：
```bash
docker-compose up -d mysql
```

2. 启动后端服务：
```bash
cd backend
go mod tidy
go run main.go
```

3. 启动前端服务：
```bash
cd frontend
# 使用任何HTTP服务器，如Python的http.server
python3 -m http.server 8080
```

4. 访问系统：
- 前端地址：http://localhost:8080
- 后端API：http://localhost:8081

## 默认账户
- 管理员：admin / admin123
- 测试员工：employee / employee123
