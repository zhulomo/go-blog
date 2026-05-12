package handler

import (
	"crypto/rand"
	"encoding/hex"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/zhulomo/go-blog/dto"
	"github.com/zhulomo/go-blog/response"
)

const maxUploadSize = 5 << 20

var allowImageExt = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".gif":  true,
	".webp": true,
}

// UploadImage 上传文章封面图片，并返回可访问的图片 URL。
func UploadImage(c *gin.Context) {
	file, err := c.FormFile("image")
	if err != nil {
		c.Error(dto.AppError{Code: 400, Msg: "image file required", Err: err})
		c.Abort()
		return
	}

	if file.Size > maxUploadSize {
		c.Error(dto.AppError{Code: 400, Msg: "image size must be less than 5MB"})
		c.Abort()
		return
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !allowImageExt[ext] {
		c.Error(dto.AppError{Code: 400, Msg: "unsupported image type"})
		c.Abort()
		return
	}

	filename := time.Now().Format("20060102150405") + "-" + randomString(8) + ext
	dst := filepath.Join("web", "uploads", filename)
	if err := c.SaveUploadedFile(file, dst); err != nil {
		c.Error(dto.AppError{Code: 500, Msg: "save image failed", Err: err})
		c.Abort()
		return
	}

	response.Success(c, gin.H{
		"url": "/uploads/" + filename,
	})
}

// randomString 生成短随机串，避免上传文件重名。
func randomString(size int) string {
	bytes := make([]byte, size)
	if _, err := rand.Read(bytes); err != nil {
		return time.Now().Format("150405000")
	}
	return hex.EncodeToString(bytes)
}
