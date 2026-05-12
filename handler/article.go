package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/zhulomo/go-blog/dto"
	"github.com/zhulomo/go-blog/response"
	"github.com/zhulomo/go-blog/service"
)

// getIDParam 从路由参数中读取数字 id。
func getIDParam(c *gin.Context) (uint, error) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}

// getQueryInt 读取整数查询参数，格式错误时使用默认值。
func getQueryInt(c *gin.Context, key string, defaultValue int) int {
	value := c.Query(key)
	if value == "" {
		return defaultValue
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}
	return parsed
}

// getUserID 读取鉴权中间件写入的当前用户 ID。
func getUserID(c *gin.Context) (uint, error) {
	val, exists := c.Get("userID")
	if !exists {
		return 0, dto.AppError{Code: 401, Msg: "user not login"}
	}

	userID, ok := val.(uint)
	if !ok {
		return 0, dto.AppError{Code: 500, Msg: "userID type error"}
	}

	return userID, nil
}

// getRole 读取当前用户角色，权限判断时使用。
func getRole(c *gin.Context) string {
	val, exists := c.Get("role")
	if !exists {
		return ""
	}

	role, ok := val.(string)
	if !ok {
		return ""
	}
	return role
}

// ListArticles 返回文章列表，支持分页、关键词和状态筛选。
func ListArticles(c *gin.Context) {
	page := getQueryInt(c, "page", 1)
	pageSize := getQueryInt(c, "page_size", 10)

	result, err := service.ListArticles(page, pageSize, c.Query("keyword"), c.Query("status"))
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	response.Success(c, result)
}

// GetArticle 返回单篇文章详情。
func GetArticle(c *gin.Context) {
	id, err := getIDParam(c)
	if err != nil {
		c.Error(dto.AppError{Code: 400, Msg: "invalid article id", Err: err})
		c.Abort()
		return
	}

	result, err := service.GetArticle(id)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	response.Success(c, result)
}

// CreateArticle 创建文章，作者来自当前登录用户。
func CreateArticle(c *gin.Context) {
	var req dto.CreateArticle

	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(dto.AppError{
			Code: 400,
			Msg:  "invalid request",
			Err:  err,
		})
		c.Abort()
		return
	}

	// userID 由鉴权中间件解析 token 后写入。
	userID, err := getUserID(c)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	result, err := service.CreateArticle(userID, req)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}
	response.Success(c, result)
}

// UpdateArticle 更新文章，service 层会校验作者或 admin 权限。
func UpdateArticle(c *gin.Context) {
	var req dto.UpdateArticle
	id, err := getIDParam(c)
	if err != nil {
		c.Error(dto.AppError{Code: 400, Msg: "invalid article id", Err: err})
		c.Abort()
		return
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(dto.AppError{
			Code: 400,
			Msg:  "invalid request",
			Err:  err,
		})
		c.Abort()
		return
	}
	userID, err := getUserID(c)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}
	result, err := service.UpdateArticle(id, userID, getRole(c), req)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}
	response.Success(c, result)
}

// DeleteArticle 删除文章，service 层会校验作者或 admin 权限。
func DeleteArticle(c *gin.Context) {
	id, err := getIDParam(c)
	if err != nil {
		c.Error(dto.AppError{Code: 400, Msg: "invalid article id", Err: err})
		c.Abort()
		return
	}
	userID, err := getUserID(c)
	if err != nil {
		c.Error(err)
		c.Abort()
		return
	}
	if err := service.DeleteArticle(id, userID, getRole(c)); err != nil {
		c.Error(err)
		c.Abort()
		return
	}

	response.Success(c, nil)
}
