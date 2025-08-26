# 企业职工信息管理系统 - 项目总结

## 项目概述

这是一个完整的企业职工信息管理系统，采用前后端分离架构，提供员工管理、部门管理、出勤管理、工资管理和请假管理等功能。

## 技术架构

### 前端技术栈
- **HTML5** - 页面结构
- **CSS3** - 样式设计，包含响应式布局
- **JavaScript (ES6+)** - 交互逻辑和API调用
- **Font Awesome** - 图标库
- **Nginx** - 静态文件服务器和反向代理

### 后端技术栈
- **Golang 1.21+** - 主要编程语言
- **Gin框架** - Web框架，提供路由和中间件
- **GORM** - ORM框架，数据库操作
- **JWT** - 用户认证和授权
- **MySQL 8.0** - 关系型数据库

### 部署技术
- **Docker** - 容器化部署
- **Docker Compose** - 多容器编排
- **Nginx** - 反向代理和静态文件服务

## 功能特性

### 管理员功能
1. **员工管理**
   - 添加、编辑、删除员工信息
   - 员工信息包括：姓名、性别、年龄、职位、部门、是否领导
   - 支持按姓名和部门筛选

2. **部门管理**
   - 创建、编辑、删除部门
   - 支持层级部门结构（父子部门）
   - 删除前检查是否有子部门或员工

3. **出勤管理**
   - 记录员工每月出勤天数
   - 支持按年份、月份、员工筛选
   - 防止重复记录

4. **工资管理**
   - 管理员工每月工资金额
   - 支持按年份、月份、员工筛选
   - 防止重复记录

5. **请假审核**
   - 查看所有请假申请
   - 批准或拒绝请假申请
   - 添加审核回复信息

### 员工功能
1. **个人信息**
   - 查看个人信息
   - 修改登录密码

2. **出勤查看**
   - 查看个人出勤记录
   - 按年份、月份筛选

3. **工资查看**
   - 查看个人工资记录
   - 按年份、月份筛选

4. **请假管理**
   - 提交请假申请
   - 查看请假状态和回复
   - 删除待审核的请假申请

## 数据库设计

### 核心表结构
1. **departments** - 部门表
   - id, name, parent_id, description, created_at, updated_at

2. **employees** - 员工表
   - id, username, password, name, gender, age, position, department_id, is_leader, is_admin, created_at, updated_at

3. **attendance** - 出勤表
   - id, employee_id, year, month, days, created_at, updated_at

4. **salary** - 工资表
   - id, employee_id, year, month, amount, created_at, updated_at

5. **leave_requests** - 请假表
   - id, employee_id, start_date, end_date, reason, status, reply, created_at, updated_at

## 安全特性

1. **用户认证**
   - JWT令牌认证
   - 密码MD5加密存储
   - 令牌过期处理

2. **权限控制**
   - 管理员和普通员工权限分离
   - 员工只能操作自己的数据
   - API接口权限验证

3. **数据验证**
   - 输入数据格式验证
   - SQL注入防护
   - XSS攻击防护

## 项目结构

```
company/
├── backend/                 # 后端代码
│   ├── config/             # 配置文件
│   ├── handlers/           # 请求处理器
│   ├── middleware/         # 中间件
│   ├── models/             # 数据模型
│   ├── main.go             # 主程序
│   ├── go.mod              # Go模块文件
│   └── Dockerfile          # 后端Dockerfile
├── frontend/               # 前端代码
│   ├── css/                # 样式文件
│   ├── js/                 # JavaScript文件
│   ├── index.html          # 主页面
│   ├── Dockerfile          # 前端Dockerfile
│   └── nginx.conf          # Nginx配置
├── database/               # 数据库相关
│   └── init.sql            # 数据库初始化脚本
├── docker-compose.yml      # Docker编排文件
├── start.sh                # 启动脚本
├── install_go.sh           # Go安装脚本
├── README.md               # 项目说明
├── DEPLOYMENT.md           # 部署指南
├── LOCAL_DEV.md            # 本地开发指南
└── PROJECT_SUMMARY.md      # 项目总结
```

## API接口设计

### 认证接口
- `POST /api/auth/login` - 用户登录
- `POST /api/auth/logout` - 用户登出

### 员工管理接口
- `GET /api/employees` - 获取员工列表
- `GET /api/employees/:id` - 获取员工详情
- `POST /api/employees` - 创建员工
- `PUT /api/employees/:id` - 更新员工信息
- `DELETE /api/employees/:id` - 删除员工
- `PUT /api/employees/:id/password` - 修改密码

### 部门管理接口
- `GET /api/departments` - 获取部门列表
- `GET /api/departments/:id` - 获取部门详情
- `POST /api/departments` - 创建部门
- `PUT /api/departments/:id` - 更新部门信息
- `DELETE /api/departments/:id` - 删除部门

### 出勤管理接口
- `GET /api/attendance` - 获取出勤列表（管理员）
- `GET /api/attendance/my` - 获取个人出勤记录
- `POST /api/attendance` - 创建出勤记录
- `PUT /api/attendance/:id` - 更新出勤记录
- `DELETE /api/attendance/:id` - 删除出勤记录

### 工资管理接口
- `GET /api/salary` - 获取工资列表（管理员）
- `GET /api/salary/my` - 获取个人工资记录
- `POST /api/salary` - 创建工资记录
- `PUT /api/salary/:id` - 更新工资记录
- `DELETE /api/salary/:id` - 删除工资记录

### 请假管理接口
- `GET /api/leave` - 获取请假列表（管理员）
- `GET /api/leave/my` - 获取个人请假记录
- `POST /api/leave` - 创建请假申请
- `PUT /api/leave/:id` - 更新请假申请（审核）
- `DELETE /api/leave/:id` - 删除请假申请

## 部署方式

### Docker部署（推荐）
```bash
# 一键启动
./start.sh

# 或手动启动
docker-compose up --build -d
```

### 本地开发模式
```bash
# 1. 安装Go
./install_go.sh

# 2. 启动MySQL
sudo docker run -d --name mysql -e MYSQL_ROOT_PASSWORD=root123 -e MYSQL_DATABASE=employee_management -e MYSQL_USER=employee -e MYSQL_PASSWORD=employee123 -p 3306:3306 mysql:8.0

# 3. 初始化数据库
sudo docker exec -i mysql mysql -u employee -pemployee123 employee_management < database/init.sql

# 4. 启动后端
cd backend && go run main.go

# 5. 启动前端
cd frontend && python3 -m http.server 8080
```

## 性能优化

1. **数据库优化**
   - 合理的索引设计
   - 分页查询
   - 连接池配置

2. **前端优化**
   - 静态资源缓存
   - 懒加载
   - 响应式设计

3. **后端优化**
   - 中间件缓存
   - 数据库连接池
   - 错误处理

## 扩展性

1. **模块化设计**
   - 清晰的代码结构
   - 可复用的组件
   - 插件化架构

2. **配置化**
   - 环境变量配置
   - 数据库配置
   - 日志配置

3. **API设计**
   - RESTful API
   - 统一的响应格式
   - 版本控制支持

## 测试数据

系统预置了以下测试数据：
- 7个部门（技术部、人事部、财务部、市场部等）
- 7个员工（包括管理员和普通员工）
- 示例出勤记录
- 示例工资记录
- 示例请假记录

## 默认账户

- **管理员**：admin / 123456
- **员工**：zhangsan / 123456

## 项目亮点

1. **完整的功能实现** - 涵盖企业人事管理的核心功能
2. **现代化的技术栈** - 使用最新的Web技术
3. **良好的用户体验** - 响应式设计，操作简单
4. **安全的权限控制** - 完善的认证和授权机制
5. **容器化部署** - 支持Docker一键部署
6. **详细的文档** - 包含部署、开发、使用说明

## 未来改进

1. **功能扩展**
   - 考勤打卡功能
   - 绩效管理
   - 培训管理
   - 报表统计

2. **技术改进**
   - 微服务架构
   - 消息队列
   - 缓存优化
   - 监控告警

3. **用户体验**
   - 移动端适配
   - 实时通知
   - 数据可视化
   - 批量操作

## 总结

本项目是一个功能完整、技术先进的企业职工信息管理系统，具有良好的可扩展性和维护性。通过现代化的技术栈和合理的架构设计，为企业的员工管理提供了高效、安全的解决方案。
