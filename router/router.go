package router

import (
	"github.com/gin-gonic/gin"
	"github.com/zhulomo/go-blog/handler"
	"github.com/zhulomo/go-blog/middleware"
)

func SetRouter() *gin.Engine {
	r := gin.Default()
	r.Use(middleware.ErrorMiddleware())
	public := r.Group("/")
	{
		public.POST("/login", handler.Login)
		public.POST("/register", handler.Register)
	}
	return r
}
