package handlers

import (
	"net/http"
	"strconv"

	"employee-management/config"
	"employee-management/middleware"
	"employee-management/models"

	"github.com/gin-gonic/gin"
)

// Login 用户登录
func Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.Response{
			Code:    400,
			Message: "请求参数错误",
		})
		return
	}

	var employee models.Employee
	if err := config.DB.Where("username = ?", req.Username).First(&employee).Error; err != nil {
		c.JSON(http.StatusUnauthorized, models.Response{
			Code:    401,
			Message: "用户名或密码错误",
		})
		return
	}

	if !middleware.VerifyPassword(req.Password, employee.Password) {
		c.JSON(http.StatusUnauthorized, models.Response{
			Code:    401,
			Message: "用户名或密码错误",
		})
		return
	}

	token, err := middleware.GenerateToken(employee)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{
			Code:    500,
			Message: "生成令牌失败",
		})
		return
	}

	c.JSON(http.StatusOK, models.Response{
		Code:    200,
		Message: "登录成功",
		Data: models.LoginResponse{
			Token:    token,
			Employee: employee,
		},
	})
}

// Logout 用户登出
func Logout(c *gin.Context) {
	c.JSON(http.StatusOK, models.Response{
		Code:    200,
		Message: "登出成功",
	})
}

// ChangePassword 修改密码
func ChangePassword(c *gin.Context) {
	employeeID, _ := c.Get("employee_id")
	id := c.Param("id")
	
	// 检查权限：只能修改自己的密码
	if strconv.FormatUint(uint64(employeeID.(uint)), 10) != id {
		c.JSON(http.StatusForbidden, models.Response{
			Code:    403,
			Message: "只能修改自己的密码",
		})
		return
	}

	var req models.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.Response{
			Code:    400,
			Message: "请求参数错误",
		})
		return
	}

	var employee models.Employee
	if err := config.DB.First(&employee, id).Error; err != nil {
		c.JSON(http.StatusNotFound, models.Response{
			Code:    404,
			Message: "员工不存在",
		})
		return
	}

	if !middleware.VerifyPassword(req.OldPassword, employee.Password) {
		c.JSON(http.StatusBadRequest, models.Response{
			Code:    400,
			Message: "原密码错误",
		})
		return
	}

	employee.Password = middleware.HashPassword(req.NewPassword)
	if err := config.DB.Save(&employee).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{
			Code:    500,
			Message: "密码修改失败",
		})
		return
	}

	c.JSON(http.StatusOK, models.Response{
		Code:    200,
		Message: "密码修改成功",
	})
}
