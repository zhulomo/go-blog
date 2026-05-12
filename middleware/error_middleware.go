package middleware

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/zhulomo/go-blog/dto"
	"github.com/zhulomo/go-blog/response"
)

func ErrorMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// 捕获panic
				log.Printf("[PANIC] method=%s path=%s err=%v", c.Request.Method, c.Request.URL.Path, err)
				response.Error(c, 500, "服务器内部错误")

			}
		}()

		c.Next()

		// 处理 gin 收集的错误
		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err

			if appErr, ok := err.(dto.AppError); ok {
				log.Printf(
					"[APP_ERROR] method=%s path=%s code=%d msg=%s err=%v",
					c.Request.Method,
					c.Request.URL.Path,
					appErr.Code,
					appErr.Msg,
					appErr.Err,
				)
				response.Error(c, appErr.Code, appErr.Msg)
				return
			}

			// 默认错误
			log.Printf("[ERROR] method=%s path=%s err=%v", c.Request.Method, c.Request.URL.Path, err)
			response.Error(c, 500, err.Error())
		}
	}
}
