-- 创建数据库
CREATE DATABASE IF NOT EXISTS employee_management CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE employee_management;

-- 设置连接字符集
SET NAMES utf8mb4;
SET CHARACTER SET utf8mb4;
SET character_set_connection=utf8mb4;

-- 部门表
CREATE TABLE IF NOT EXISTS departments (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL COMMENT '部门名称',
    parent_id INT DEFAULT NULL COMMENT '父部门ID，NULL表示顶级部门',
    description TEXT COMMENT '部门描述',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_parent_id (parent_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='部门表';

-- 员工表
CREATE TABLE IF NOT EXISTS employees (
    id INT AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL COMMENT '用户名',
    password VARCHAR(255) NOT NULL COMMENT '密码',
    name VARCHAR(100) NOT NULL COMMENT '姓名',
    gender ENUM('男', '女') NOT NULL COMMENT '性别',
    age INT NOT NULL COMMENT '年龄',
    position VARCHAR(100) NOT NULL COMMENT '职位',
    department_id INT NOT NULL COMMENT '部门ID',
    is_leader BOOLEAN DEFAULT FALSE COMMENT '是否领导',
    is_admin BOOLEAN DEFAULT FALSE COMMENT '是否管理员',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_username (username),
    INDEX idx_department_id (department_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='员工表';

-- 出勤表
CREATE TABLE IF NOT EXISTS attendance (
    id INT AUTO_INCREMENT PRIMARY KEY,
    employee_id INT NOT NULL COMMENT '员工ID',
    year INT NOT NULL COMMENT '年份',
    month INT NOT NULL COMMENT '月份',
    days INT NOT NULL COMMENT '出勤天数',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY unique_employee_month (employee_id, year, month),
    INDEX idx_employee_id (employee_id),
    INDEX idx_year_month (year, month)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='出勤表';

-- 工资表
CREATE TABLE IF NOT EXISTS salary (
    id INT AUTO_INCREMENT PRIMARY KEY,
    employee_id INT NOT NULL COMMENT '员工ID',
    year INT NOT NULL COMMENT '年份',
    month INT NOT NULL COMMENT '月份',
    amount DECIMAL(10,2) NOT NULL COMMENT '工资金额',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY unique_employee_month (employee_id, year, month),
    INDEX idx_employee_id (employee_id),
    INDEX idx_year_month (year, month)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='工资表';

-- 请假表
CREATE TABLE IF NOT EXISTS leave_requests (
    id INT AUTO_INCREMENT PRIMARY KEY,
    employee_id INT NOT NULL COMMENT '员工ID',
    start_date DATE NOT NULL COMMENT '开始日期',
    end_date DATE NOT NULL COMMENT '结束日期',
    reason TEXT NOT NULL COMMENT '请假事由',
    status ENUM('待审核', '已批准', '已拒绝') DEFAULT '待审核' COMMENT '审核状态',
    reply TEXT COMMENT '回复信息',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_employee_id (employee_id),
    INDEX idx_status (status),
    INDEX idx_start_date (start_date)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='请假表';

-- 插入初始数据

-- 插入部门数据
INSERT INTO departments (name, parent_id, description) VALUES
('技术部', NULL, '负责公司技术研发'),
('人事部', NULL, '负责人力资源管理'),
('财务部', NULL, '负责财务管理'),
('市场部', NULL, '负责市场营销'),
('前端组', 1, '负责前端开发'),
('后端组', 1, '负责后端开发'),
('测试组', 1, '负责软件测试');

-- 插入员工数据（密码为123456的MD5值）
INSERT INTO employees (username, password, name, gender, age, position, department_id, is_leader, is_admin) VALUES
('admin', 'e10adc3949ba59abbe56e057f20f883e', '系统管理员', '男', 30, '系统管理员', 2, TRUE, TRUE),
('zhangsan', 'e10adc3949ba59abbe56e057f20f883e', '张三', '男', 28, '前端工程师', 5, FALSE, FALSE),
('lisi', 'e10adc3949ba59abbe56e057f20f883e', '李四', '女', 26, '后端工程师', 6, FALSE, FALSE),
('wangwu', 'e10adc3949ba59abbe56e057f20f883e', '王五', '男', 29, '测试工程师', 7, TRUE, FALSE),
('zhaoliu', 'e10adc3949ba59abbe56e057f20f883e', '赵六', '女', 27, '人事专员', 2, FALSE, FALSE),
('qianqi', 'e10adc3949ba59abbe56e057f20f883e', '钱七', '男', 31, '财务经理', 3, TRUE, FALSE),
('sunba', 'e10adc3949ba59abbe56e057f20f883e', '孙八', '女', 25, '市场专员', 4, FALSE, FALSE);

-- 插入出勤数据
INSERT INTO attendance (employee_id, year, month, days) VALUES
(2, 2024, 1, 22),
(2, 2024, 2, 20),
(3, 2024, 1, 21),
(3, 2024, 2, 19),
(4, 2024, 1, 23),
(4, 2024, 2, 21),
(5, 2024, 1, 22),
(5, 2024, 2, 20),
(6, 2024, 1, 22),
(6, 2024, 2, 20),
(7, 2024, 1, 21),
(7, 2024, 2, 19);

-- 插入工资数据
INSERT INTO salary (employee_id, year, month, amount) VALUES
(2, 2024, 1, 8000.00),
(2, 2024, 2, 8000.00),
(3, 2024, 1, 9000.00),
(3, 2024, 2, 9000.00),
(4, 2024, 1, 7500.00),
(4, 2024, 2, 7500.00),
(5, 2024, 1, 6000.00),
(5, 2024, 2, 6000.00),
(6, 2024, 1, 12000.00),
(6, 2024, 2, 12000.00),
(7, 2024, 1, 6500.00),
(7, 2024, 2, 6500.00);

-- 插入请假数据
INSERT INTO leave_requests (employee_id, start_date, end_date, reason, status, reply) VALUES
(2, '2024-01-15', '2024-01-16', '家中有事，需要请假两天', '已批准', '同意请假，请及时处理工作交接'),
(3, '2024-02-20', '2024-02-22', '身体不适，需要休息', '已批准', '同意请假，注意身体'),
(4, '2024-03-01', '2024-03-03', '参加朋友婚礼', '待审核', NULL),
(5, '2024-01-10', '2024-01-10', '去医院检查', '已拒绝', '工作繁忙，请另择时间');
