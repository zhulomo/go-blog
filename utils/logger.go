package utils

import (
	"io"
	"log"
	"os"

	"github.com/gin-gonic/gin"
)

// InitLogger 初始化项目日志，返回日志文件用于程序退出时关闭。
func InitLogger() *os.File {
	if err := os.MkdirAll("logs", 0755); err != nil {
		log.Fatal("创建日志目录失败", err)
	}

	file, err := os.OpenFile("logs/app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Fatal("打开日志文件失败", err)
	}

	// 同时写入终端和文件，方便开发调试与后续排查问题。
	writer := io.MultiWriter(os.Stdout, file)
	log.SetOutput(writer)
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
	gin.DefaultWriter = writer
	gin.DefaultErrorWriter = writer

	return file
}
