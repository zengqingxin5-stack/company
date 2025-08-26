package handlers

import (
	"net/http"
	"strconv"

	"employee-management/config"
	"employee-management/models"

	"github.com/gin-gonic/gin"
)

// GetSalary 获取工资列表（管理员）
func GetSalary(c *gin.Context) {
	var salary []models.Salary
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
	query.Model(&models.Salary{}).Count(&total)

	if err := query.Offset(offset).Limit(pageSize).Find(&salary).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{
			Code:    500,
			Message: "获取工资列表失败",
		})
		return
	}

	c.JSON(http.StatusOK, models.PaginatedResponse{
		Code:    200,
		Message: "获取成功",
		Data:    salary,
		Pagination: models.Pagination{
			Page:     page,
			PageSize: pageSize,
			Total:    total,
		},
	})
}

// GetMySalary 获取我的工资记录
func GetMySalary(c *gin.Context) {
	employeeID, _ := c.Get("employee_id")
	var salary []models.Salary

	query := config.DB.Where("employee_id = ?", employeeID)

	// 搜索参数
	if year := c.Query("year"); year != "" {
		query = query.Where("year = ?", year)
	}
	if month := c.Query("month"); month != "" {
		query = query.Where("month = ?", month)
	}

	if err := query.Find(&salary).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{
			Code:    500,
			Message: "获取工资记录失败",
		})
		return
	}

	c.JSON(http.StatusOK, models.Response{
		Code:    200,
		Message: "获取成功",
		Data:    salary,
	})
}

// CreateSalary 创建工资记录
func CreateSalary(c *gin.Context) {
	var salary models.Salary
	if err := c.ShouldBindJSON(&salary); err != nil {
		c.JSON(http.StatusBadRequest, models.Response{
			Code:    400,
			Message: "请求参数错误",
		})
		return
	}

	// 检查是否已存在该员工该月的工资记录
	var existingSalary models.Salary
	if err := config.DB.Where("employee_id = ? AND year = ? AND month = ?", 
		salary.EmployeeID, salary.Year, salary.Month).First(&existingSalary).Error; err == nil {
		c.JSON(http.StatusBadRequest, models.Response{
			Code:    400,
			Message: "该员工该月已有工资记录",
		})
		return
	}

	if err := config.DB.Create(&salary).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{
			Code:    500,
			Message: "创建工资记录失败",
		})
		return
	}

	c.JSON(http.StatusCreated, models.Response{
		Code:    201,
		Message: "创建成功",
		Data:    salary,
	})
}

// UpdateSalary 更新工资记录
func UpdateSalary(c *gin.Context) {
	id := c.Param("id")
	var salary models.Salary

	if err := config.DB.First(&salary, id).Error; err != nil {
		c.JSON(http.StatusNotFound, models.Response{
			Code:    404,
			Message: "工资记录不存在",
		})
		return
	}

	var updateData models.Salary
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, models.Response{
			Code:    400,
			Message: "请求参数错误",
		})
		return
	}

	if err := config.DB.Model(&salary).Updates(updateData).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{
			Code:    500,
			Message: "更新工资记录失败",
		})
		return
	}

	c.JSON(http.StatusOK, models.Response{
		Code:    200,
		Message: "更新成功",
		Data:    salary,
	})
}

// DeleteSalary 删除工资记录
func DeleteSalary(c *gin.Context) {
	id := c.Param("id")
	var salary models.Salary

	if err := config.DB.First(&salary, id).Error; err != nil {
		c.JSON(http.StatusNotFound, models.Response{
			Code:    404,
			Message: "工资记录不存在",
		})
		return
	}

	if err := config.DB.Delete(&salary).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{
			Code:    500,
			Message: "删除工资记录失败",
		})
		return
	}

	c.JSON(http.StatusOK, models.Response{
		Code:    200,
		Message: "删除成功",
	})
}
