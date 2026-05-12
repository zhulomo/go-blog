package router

import (
	"github.com/gin-gonic/gin"
	"github.com/zhulomo/go-blog/handler"
	"github.com/zhulomo/go-blog/middleware"
)

// SetRouter 注册项目全部 HTTP 路由。
func SetRouter() *gin.Engine {
	r := gin.Default()
	r.Use(middleware.ErrorMiddleware())

	// 托管 Vite 构建后的前端静态文件。
	r.Static("/assets", "./web/dist/assets")
	r.Static("/uploads", "./web/uploads")
	r.StaticFile("/", "./web/dist/index.html")

	// 公开接口：不需要登录即可访问。
	public := r.Group("/")
	{
		public.POST("/login", handler.Login)
		public.POST("/register", handler.Register)
		public.GET("/articles", handler.ListArticles)
		public.GET("/articles/:id", handler.GetArticle)
		public.GET("/articles/:id/comments", handler.ListComments)
	}

	// 登录接口：通过 JWT 鉴权后才能访问。
	auth := r.Group("/")
	auth.Use(middleware.AuthMiddleware())
	{
		auth.POST("/articles", handler.CreateArticle)
		auth.PUT("/articles/:id", handler.UpdateArticle)
		auth.DELETE("/articles/:id", handler.DeleteArticle)
		auth.POST("/articles/:id/comments", handler.CreateComment)
		auth.DELETE("/comments/:id", handler.DeleteComment)
		auth.POST("/upload", handler.UploadImage)
	}
	return r
}
