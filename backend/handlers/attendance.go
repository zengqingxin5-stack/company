package handlers

import (
	"net/http"
	"strconv"

	"employee-management/config"
	"employee-management/models"

	"github.com/gin-gonic/gin"
)

// GetAttendance 获取出勤列表（管理员）
func GetAttendance(c *gin.Context) {
	var attendance []models.Attendance
	query := config.DB.Preload("Employee")

	// 分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	offset := (page - 1) * pageSize

	// 搜索参数
	if employeeID := c.Query("employee_id"); employeeID != "" {
		query = query.Where("employee_id = ?", employeeID)
	}
	if year := c.Query("year"); year != "" {
		query = query.Where("year = ?", year)
	}
	if month := c.Query("month"); month != "" {
		query = query.Where("month = ?", month)
	}

	var total int64
	query.Model(&models.Attendance{}).Count(&total)

	if err := query.Offset(offset).Limit(pageSize).Find(&attendance).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{
			Code:    500,
			Message: "获取出勤列表失败",
		})
		return
	}

	c.JSON(http.StatusOK, models.PaginatedResponse{
		Code:    200,
		Message: "获取成功",
		Data:    attendance,
		Pagination: models.Pagination{
			Page:     page,
			PageSize: pageSize,
			Total:    total,
		},
	})
}

// GetMyAttendance 获取我的出勤记录
func GetMyAttendance(c *gin.Context) {
	employeeID, _ := c.Get("employee_id")
	var attendance []models.Attendance

	query := config.DB.Where("employee_id = ?", employeeID)

	// 搜索参数
	if year := c.Query("year"); year != "" {
		query = query.Where("year = ?", year)
	}
	if month := c.Query("month"); month != "" {
		query = query.Where("month = ?", month)
	}

	if err := query.Find(&attendance).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{
			Code:    500,
			Message: "获取出勤记录失败",
		})
		return
	}

	c.JSON(http.StatusOK, models.Response{
		Code:    200,
		Message: "获取成功",
		Data:    attendance,
	})
}

// CreateAttendance 创建出勤记录
func CreateAttendance(c *gin.Context) {
	var attendance models.Attendance
	if err := c.ShouldBindJSON(&attendance); err != nil {
		c.JSON(http.StatusBadRequest, models.Response{
			Code:    400,
			Message: "请求参数错误",
		})
		return
	}

	// 检查是否已存在该员工该月的出勤记录
	var existingAttendance models.Attendance
	if err := config.DB.Where("employee_id = ? AND year = ? AND month = ?", 
		attendance.EmployeeID, attendance.Year, attendance.Month).First(&existingAttendance).Error; err == nil {
		c.JSON(http.StatusBadRequest, models.Response{
			Code:    400,
			Message: "该员工该月已有出勤记录",
		})
		return
	}

	if err := config.DB.Create(&attendance).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{
			Code:    500,
			Message: "创建出勤记录失败",
		})
		return
	}

	c.JSON(http.StatusCreated, models.Response{
		Code:    201,
		Message: "创建成功",
		Data:    attendance,
	})
}

// UpdateAttendance 更新出勤记录
func UpdateAttendance(c *gin.Context) {
	id := c.Param("id")
	var attendance models.Attendance

	if err := config.DB.First(&attendance, id).Error; err != nil {
		c.JSON(http.StatusNotFound, models.Response{
			Code:    404,
			Message: "出勤记录不存在",
		})
		return
	}

	var updateData models.Attendance
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, models.Response{
			Code:    400,
			Message: "请求参数错误",
		})
		return
	}

	if err := config.DB.Model(&attendance).Updates(updateData).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{
			Code:    500,
			Message: "更新出勤记录失败",
		})
		return
	}

	c.JSON(http.StatusOK, models.Response{
		Code:    200,
		Message: "更新成功",
		Data:    attendance,
	})
}

// DeleteAttendance 删除出勤记录
func DeleteAttendance(c *gin.Context) {
	id := c.Param("id")
	var attendance models.Attendance

	if err := config.DB.First(&attendance, id).Error; err != nil {
		c.JSON(http.StatusNotFound, models.Response{
			Code:    404,
			Message: "出勤记录不存在",
		})
		return
	}

	if err := config.DB.Delete(&attendance).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{
			Code:    500,
			Message: "删除出勤记录失败",
		})
		return
	}

	c.JSON(http.StatusOK, models.Response{
		Code:    200,
		Message: "删除成功",
	})
}
