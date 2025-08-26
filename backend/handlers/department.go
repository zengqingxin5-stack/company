package handlers

import (
	"net/http"
	"strconv"

	"employee-management/config"
	"employee-management/models"

	"github.com/gin-gonic/gin"
)

// GetDepartments 获取部门列表
func GetDepartments(c *gin.Context) {
	var departments []models.Department
	query := config.DB

	// 分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	offset := (page - 1) * pageSize

	// 搜索参数
	if name := c.Query("name"); name != "" {
		query = query.Where("name LIKE ?", "%"+name+"%")
	}

	var total int64
	query.Model(&models.Department{}).Count(&total)

	if err := query.Offset(offset).Limit(pageSize).Find(&departments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{
			Code:    500,
			Message: "获取部门列表失败",
		})
		return
	}

	c.JSON(http.StatusOK, models.PaginatedResponse{
		Code:    200,
		Message: "获取成功",
		Data:    departments,
		Pagination: models.Pagination{
			Page:     page,
			PageSize: pageSize,
			Total:    total,
		},
	})
}

// GetDepartment 获取单个部门信息
func GetDepartment(c *gin.Context) {
	id := c.Param("id")
	var department models.Department

	if err := config.DB.Preload("Children").Preload("Employees").First(&department, id).Error; err != nil {
		c.JSON(http.StatusNotFound, models.Response{
			Code:    404,
			Message: "部门不存在",
		})
		return
	}

	c.JSON(http.StatusOK, models.Response{
		Code:    200,
		Message: "获取成功",
		Data:    department,
	})
}

// CreateDepartment 创建部门
func CreateDepartment(c *gin.Context) {
	var department models.Department
	if err := c.ShouldBindJSON(&department); err != nil {
		c.JSON(http.StatusBadRequest, models.Response{
			Code:    400,
			Message: "请求参数错误",
		})
		return
	}

	if err := config.DB.Create(&department).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{
			Code:    500,
			Message: "创建部门失败",
		})
		return
	}

	c.JSON(http.StatusCreated, models.Response{
		Code:    201,
		Message: "创建成功",
		Data:    department,
	})
}

// UpdateDepartment 更新部门信息
func UpdateDepartment(c *gin.Context) {
	id := c.Param("id")
	var department models.Department

	if err := config.DB.First(&department, id).Error; err != nil {
		c.JSON(http.StatusNotFound, models.Response{
			Code:    404,
			Message: "部门不存在",
		})
		return
	}

	var updateData models.Department
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, models.Response{
			Code:    400,
			Message: "请求参数错误",
		})
		return
	}

	if err := config.DB.Model(&department).Updates(updateData).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{
			Code:    500,
			Message: "更新部门失败",
		})
		return
	}

	c.JSON(http.StatusOK, models.Response{
		Code:    200,
		Message: "更新成功",
		Data:    department,
	})
}

// DeleteDepartment 删除部门
func DeleteDepartment(c *gin.Context) {
	id := c.Param("id")
	var department models.Department

	if err := config.DB.First(&department, id).Error; err != nil {
		c.JSON(http.StatusNotFound, models.Response{
			Code:    404,
			Message: "部门不存在",
		})
		return
	}

	// 检查是否有子部门
	var childCount int64
	config.DB.Model(&models.Department{}).Where("parent_id = ?", id).Count(&childCount)
	if childCount > 0 {
		c.JSON(http.StatusBadRequest, models.Response{
			Code:    400,
			Message: "该部门下有子部门，无法删除",
		})
		return
	}

	// 检查是否有员工
	var employeeCount int64
	config.DB.Model(&models.Employee{}).Where("department_id = ?", id).Count(&employeeCount)
	if employeeCount > 0 {
		c.JSON(http.StatusBadRequest, models.Response{
			Code:    400,
			Message: "该部门下有员工，无法删除",
		})
		return
	}

	if err := config.DB.Delete(&department).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{
			Code:    500,
			Message: "删除部门失败",
		})
		return
	}

	c.JSON(http.StatusOK, models.Response{
		Code:    200,
		Message: "删除成功",
	})
}
