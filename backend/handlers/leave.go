package handlers

import (
	"net/http"
	"strconv"

	"employee-management/config"
	"employee-management/models"

	"github.com/gin-gonic/gin"
)

// GetLeaveRequests 获取请假列表（管理员）
func GetLeaveRequests(c *gin.Context) {
	var leaveRequests []models.LeaveRequest
	query := config.DB.Preload("Employee")

	// 分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	offset := (page - 1) * pageSize

	// 搜索参数
	if employeeID := c.Query("employee_id"); employeeID != "" {
		query = query.Where("employee_id = ?", employeeID)
	}
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	var total int64
	query.Model(&models.LeaveRequest{}).Count(&total)

	if err := query.Offset(offset).Limit(pageSize).Find(&leaveRequests).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{
			Code:    500,
			Message: "获取请假列表失败",
		})
		return
	}

	c.JSON(http.StatusOK, models.PaginatedResponse{
		Code:    200,
		Message: "获取成功",
		Data:    leaveRequests,
		Pagination: models.Pagination{
			Page:     page,
			PageSize: pageSize,
			Total:    total,
		},
	})
}

// GetMyLeaveRequests 获取我的请假记录
func GetMyLeaveRequests(c *gin.Context) {
	employeeID, _ := c.Get("employee_id")
	var leaveRequests []models.LeaveRequest

	query := config.DB.Where("employee_id = ?", employeeID)

	// 搜索参数
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Find(&leaveRequests).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{
			Code:    500,
			Message: "获取请假记录失败",
		})
		return
	}

	c.JSON(http.StatusOK, models.Response{
		Code:    200,
		Message: "获取成功",
		Data:    leaveRequests,
	})
}

// CreateLeaveRequest 创建请假申请
func CreateLeaveRequest(c *gin.Context) {
	var leaveRequest models.LeaveRequest
	if err := c.ShouldBindJSON(&leaveRequest); err != nil {
		c.JSON(http.StatusBadRequest, models.Response{
			Code:    400,
			Message: "请求参数错误",
		})
		return
	}

	// 设置员工ID
	employeeID, _ := c.Get("employee_id")
	leaveRequest.EmployeeID = employeeID.(uint)

	// 设置初始状态
	leaveRequest.Status = "待审核"

	if err := config.DB.Create(&leaveRequest).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{
			Code:    500,
			Message: "创建请假申请失败",
		})
		return
	}

	c.JSON(http.StatusCreated, models.Response{
		Code:    201,
		Message: "创建成功",
		Data:    leaveRequest,
	})
}

// UpdateLeaveRequest 更新请假申请（管理员审核）
func UpdateLeaveRequest(c *gin.Context) {
	id := c.Param("id")
	var leaveRequest models.LeaveRequest

	if err := config.DB.First(&leaveRequest, id).Error; err != nil {
		c.JSON(http.StatusNotFound, models.Response{
			Code:    404,
			Message: "请假申请不存在",
		})
		return
	}

	var updateData models.LeaveRequest
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, models.Response{
			Code:    400,
			Message: "请求参数错误",
		})
		return
	}

	// 只允许更新状态和回复信息
	leaveRequest.Status = updateData.Status
	leaveRequest.Reply = updateData.Reply

	if err := config.DB.Save(&leaveRequest).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{
			Code:    500,
			Message: "更新请假申请失败",
		})
		return
	}

	c.JSON(http.StatusOK, models.Response{
		Code:    200,
		Message: "更新成功",
		Data:    leaveRequest,
	})
}

// DeleteLeaveRequest 删除请假申请
func DeleteLeaveRequest(c *gin.Context) {
	id := c.Param("id")
	employeeID, _ := c.Get("employee_id")
	var leaveRequest models.LeaveRequest

	if err := config.DB.First(&leaveRequest, id).Error; err != nil {
		c.JSON(http.StatusNotFound, models.Response{
			Code:    404,
			Message: "请假申请不存在",
		})
		return
	}

	// 只能删除自己的请假申请
	if leaveRequest.EmployeeID != employeeID.(uint) {
		c.JSON(http.StatusForbidden, models.Response{
			Code:    403,
			Message: "只能删除自己的请假申请",
		})
		return
	}

	// 只能删除待审核的请假申请
	if leaveRequest.Status != "待审核" {
		c.JSON(http.StatusBadRequest, models.Response{
			Code:    400,
			Message: "只能删除待审核的请假申请",
		})
		return
	}

	if err := config.DB.Delete(&leaveRequest).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{
			Code:    500,
			Message: "删除请假申请失败",
		})
		return
	}

	c.JSON(http.StatusOK, models.Response{
		Code:    200,
		Message: "删除成功",
	})
}
