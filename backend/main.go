package main

import (
	"employee-management/config"
	"employee-management/handlers"
	"employee-management/middleware"
	"employee-management/models"
	"log"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化数据库
	db, err := config.InitDB()
	if err != nil {
		log.Fatal("数据库连接失败:", err)
	}

	// 自动迁移数据库表
	err = db.AutoMigrate(
		&models.Department{},
		&models.Employee{},
		&models.Attendance{},
		&models.Salary{},
		&models.LeaveRequest{},
	)
	if err != nil {
		log.Fatal("数据库迁移失败:", err)
	}

	// 设置Gin模式
	gin.SetMode(gin.ReleaseMode)

	// 创建Gin路由
	r := gin.Default()

	// 配置JSON编码器，确保UTF-8支持
	r.Use(func(c *gin.Context) {
		c.Header("Content-Type", "application/json; charset=utf-8")
		c.Next()
	})

	// 配置CORS
	r.Use(middleware.CORS())

	// 静态文件服务
	r.Static("/static", "./static")

	// API路由组
	api := r.Group("/api")
	{
		// 认证相关
		auth := api.Group("/auth")
		{
			auth.POST("/login", handlers.Login)
			auth.POST("/logout", middleware.AuthMiddleware(), handlers.Logout)
		}

		// 员工相关
		employees := api.Group("/employees")
		employees.Use(middleware.AuthMiddleware())
		{
			employees.GET("", handlers.GetEmployees)
			employees.GET("/:id", handlers.GetEmployee)
			employees.POST("", middleware.AdminMiddleware(), handlers.CreateEmployee)
			employees.PUT("/:id", middleware.AdminMiddleware(), handlers.UpdateEmployee)
			employees.DELETE("/:id", middleware.AdminMiddleware(), handlers.DeleteEmployee)
			employees.PUT("/:id/password", handlers.ChangePassword)
		}

		// 部门相关
		departments := api.Group("/departments")
		departments.Use(middleware.AuthMiddleware())
		{
			departments.GET("", handlers.GetDepartments)
			departments.GET("/:id", handlers.GetDepartment)
			departments.POST("", middleware.AdminMiddleware(), handlers.CreateDepartment)
			departments.PUT("/:id", middleware.AdminMiddleware(), handlers.UpdateDepartment)
			departments.DELETE("/:id", middleware.AdminMiddleware(), handlers.DeleteDepartment)
		}

		// 出勤相关
		attendance := api.Group("/attendance")
		attendance.Use(middleware.AuthMiddleware())
		{
			attendance.GET("", handlers.GetAttendance)
			attendance.GET("/my", handlers.GetMyAttendance)
			attendance.POST("", middleware.AdminMiddleware(), handlers.CreateAttendance)
			attendance.PUT("/:id", middleware.AdminMiddleware(), handlers.UpdateAttendance)
			attendance.DELETE("/:id", middleware.AdminMiddleware(), handlers.DeleteAttendance)
		}

		// 工资相关
		salary := api.Group("/salary")
		salary.Use(middleware.AuthMiddleware())
		{
			salary.GET("", handlers.GetSalary)
			salary.GET("/my", handlers.GetMySalary)
			salary.POST("", middleware.AdminMiddleware(), handlers.CreateSalary)
			salary.PUT("/:id", middleware.AdminMiddleware(), handlers.UpdateSalary)
			salary.DELETE("/:id", middleware.AdminMiddleware(), handlers.DeleteSalary)
		}

		// 请假相关
		leave := api.Group("/leave")
		leave.Use(middleware.AuthMiddleware())
		{
			leave.GET("", handlers.GetLeaveRequests)
			leave.GET("/my", handlers.GetMyLeaveRequests)
			leave.POST("", handlers.CreateLeaveRequest)
			leave.PUT("/:id", middleware.AdminMiddleware(), handlers.UpdateLeaveRequest)
			leave.DELETE("/:id", handlers.DeleteLeaveRequest)
		}
	}

	// 获取端口
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	// 启动服务器
	log.Printf("服务器启动在端口 %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("服务器启动失败:", err)
	}
}
