package main

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/zhulomo/go-blog/config"
	"github.com/zhulomo/go-blog/repository"
	"github.com/zhulomo/go-blog/router"
	"github.com/zhulomo/go-blog/utils"
)

func main() {
	// 先加载环境变量，后续数据库和 JWT 初始化会用到。
	godotenv.Load()
	logFile := utils.InitLogger()
	defer logFile.Close()

	config.InitDB()
	if err := config.DB.AutoMigrate(&repository.User{}, &repository.Article{}, &repository.Comment{}); err != nil {
		log.Fatal("数据库迁移失败", err)
	}

	utils.InitJwt()

	// 初始化路由并启动 HTTP 服务。
	r := router.SetRouter()
	if err := r.Run(":8080"); err != nil {
		log.Fatal("服务启动失败", err)
	}
}
