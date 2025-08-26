package middleware

import (
	"crypto/md5"
	"encoding/hex"
	"net/http"
	"strings"

	"employee-management/config"
	"employee-management/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const JWTSecret = "employee_management_secret_key"

// CORS 跨域中间件
func CORS() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")
		c.Header("Content-Type", "application/json; charset=utf-8")
		
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		
		c.Next()
	})
}

// AuthMiddleware 认证中间件
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, models.Response{
				Code:    401,
				Message: "未提供认证令牌",
			})
			c.Abort()
			return
		}

		tokenString := strings.Replace(authHeader, "Bearer ", "", 1)
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte(JWTSecret), nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, models.Response{
				Code:    401,
				Message: "无效的认证令牌",
			})
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, models.Response{
				Code:    401,
				Message: "无效的令牌声明",
			})
			c.Abort()
			return
		}

		employeeID, ok := claims["employee_id"].(float64)
		if !ok {
			c.JSON(http.StatusUnauthorized, models.Response{
				Code:    401,
				Message: "无效的员工ID",
			})
			c.Abort()
			return
		}

		// 将员工ID存储到上下文中
		c.Set("employee_id", uint(employeeID))
		c.Next()
	}
}

// AdminMiddleware 管理员中间件
func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		employeeID, exists := c.Get("employee_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, models.Response{
				Code:    401,
				Message: "未认证",
			})
			c.Abort()
			return
		}

		var employee models.Employee
		if err := config.DB.First(&employee, employeeID).Error; err != nil {
			c.JSON(http.StatusUnauthorized, models.Response{
				Code:    401,
				Message: "员工不存在",
			})
			c.Abort()
			return
		}

		if !employee.IsAdmin {
			c.JSON(http.StatusForbidden, models.Response{
				Code:    403,
				Message: "权限不足",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// GenerateToken 生成JWT令牌
func GenerateToken(employee models.Employee) (string, error) {
	claims := jwt.MapClaims{
		"employee_id": employee.ID,
		"username":    employee.Username,
		"is_admin":    employee.IsAdmin,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(JWTSecret))
}

// HashPassword 密码加密
func HashPassword(password string) string {
	hash := md5.Sum([]byte(password))
	return hex.EncodeToString(hash[:])
}

// VerifyPassword 验证密码
func VerifyPassword(password, hash string) bool {
	return HashPassword(password) == hash
}
