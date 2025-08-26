package models

import (
	"time"
)

// Department 部门模型
type Department struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name" gorm:"not null;size:100"`
	ParentID    *uint     `json:"parent_id" gorm:"default:null"`
	Description string    `json:"description" gorm:"type:text"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Children    []Department `json:"children,omitempty" gorm:"foreignKey:ParentID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL"`
	Employees   []Employee `json:"employees,omitempty"`
}

// Employee 员工模型
type Employee struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	Username     string    `json:"username" gorm:"unique;not null;size:50"`
	Password     string    `json:"-" gorm:"not null;size:255"`
	Name         string    `json:"name" gorm:"not null;size:100"`
	Gender       string    `json:"gender" gorm:"not null;size:10"`
	Age          int       `json:"age" gorm:"not null"`
	Position     string    `json:"position" gorm:"not null;size:100"`
	DepartmentID uint      `json:"department_id" gorm:"not null"`
	IsLeader     bool      `json:"is_leader" gorm:"default:false"`
	IsAdmin      bool      `json:"is_admin" gorm:"default:false"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Department   Department `json:"department,omitempty"`
	Attendance   []Attendance `json:"attendance,omitempty"`
	Salary       []Salary `json:"salary,omitempty"`
	LeaveRequests []LeaveRequest `json:"leave_requests,omitempty"`
}

// Attendance 出勤模型
type Attendance struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	EmployeeID uint      `json:"employee_id" gorm:"not null"`
	Year       int       `json:"year" gorm:"not null"`
	Month      int       `json:"month" gorm:"not null"`
	Days       int       `json:"days" gorm:"not null"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	Employee   Employee  `json:"employee,omitempty"`
}

// Salary 工资模型
type Salary struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	EmployeeID uint      `json:"employee_id" gorm:"not null"`
	Year       int       `json:"year" gorm:"not null"`
	Month      int       `json:"month" gorm:"not null"`
	Amount     float64   `json:"amount" gorm:"not null;type:decimal(10,2)"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	Employee   Employee  `json:"employee,omitempty"`
}

// LeaveRequest 请假模型
type LeaveRequest struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	EmployeeID uint      `json:"employee_id" gorm:"not null"`
	StartDate  time.Time `json:"start_date" gorm:"not null;type:date"`
	EndDate    time.Time `json:"end_date" gorm:"not null;type:date"`
	Reason     string    `json:"reason" gorm:"not null;type:text"`
	Status     string    `json:"status" gorm:"not null;default:'待审核';size:20"`
	Reply      string    `json:"reply" gorm:"type:text"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	Employee   Employee  `json:"employee,omitempty"`
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	Token    string   `json:"token"`
	Employee Employee `json:"employee"`
}

// ChangePasswordRequest 修改密码请求
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required"`
}

// Response 通用响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// Pagination 分页结构
type Pagination struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
	Total    int64 `json:"total"`
}

// PaginatedResponse 分页响应
type PaginatedResponse struct {
	Code       int         `json:"code"`
	Message    string      `json:"message"`
	Data       interface{} `json:"data"`
	Pagination Pagination  `json:"pagination"`
}
