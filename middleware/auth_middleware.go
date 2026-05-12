package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/zhulomo/go-blog/dto"
	"github.com/zhulomo/go-blog/utils"
)

// AuthMiddleware 校验 Bearer Token，并把用户信息写入 gin.Context。
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 受保护接口必须携带 Authorization: Bearer <token>。
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.Error(dto.AppError{Code: 401, Msg: "authorization header required"})
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader || tokenString == "" {
			c.Error(dto.AppError{Code: 401, Msg: "invalid authorization header"})
			c.Abort()
			return
		}

		// 解析 JWT，失败时直接中断请求。
		claims, err := utils.ParseToken(tokenString)
		if err != nil {
			c.Error(dto.AppError{Code: 401, Msg: "invalid token", Err: err})
			c.Abort()
			return
		}

		// 后续 handler 通过这些值识别当前登录用户。
		c.Set("userID", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("role", claims.Role)
		c.Next()
	}
}
